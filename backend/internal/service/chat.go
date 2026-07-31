package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"shanghai-food-agent/backend/internal/repository"
)

type RestaurantLookup interface {
	CurrentVersion(context.Context) (VersionView, error)
	List(context.Context, SearchInput) ([]RestaurantView, VersionView, error)
	FindForQuestion(context.Context, string) ([]RestaurantView, VersionView, error)
	EvidenceByIDs(context.Context, []uint) ([]EvidenceView, error)
}

type ChatService struct {
	restaurants                        RestaurantLookup
	apiKey, model, thinking, reasoning string
	client                             *http.Client
	completionsURL                     string
}

const (
	maxToolCallsPerTurn = 5
	maxToolCallsTotal   = 10
)

func NewChatService(restaurants RestaurantLookup, key, model, baseURL, thinking, reasoning string, timeout time.Duration) *ChatService {
	if thinking == "" {
		thinking = "disabled"
	}
	return &ChatService{
		restaurants:    restaurants,
		apiKey:         key,
		model:          model,
		thinking:       thinking,
		reasoning:      reasoning,
		client:         &http.Client{Timeout: timeout},
		completionsURL: strings.TrimRight(baseURL, "/") + "/chat/completions",
	}
}

type ChatHistory struct {
	Role    string `json:"role" validate:"required,oneof=user assistant"`
	Content string `json:"content" validate:"required,max=1000"`
}
type LocationHint struct {
	Latitude  float64 `json:"latitude" validate:"omitempty,gte=30,lte=32"`
	Longitude float64 `json:"longitude" validate:"omitempty,gte=120,lte=122"`
	Label     string  `json:"label" validate:"omitempty,max=80"`
}
type ChatInput struct {
	Message      string        `json:"message" validate:"required,min=1,max=1000"`
	History      []ChatHistory `json:"history" validate:"max=12,dive"`
	LocationHint *LocationHint `json:"location_hint,omitempty"`
}
type ChatResult struct {
	Answer          string           `json:"answer"`
	Recommendations []RestaurantView `json:"recommendations"`
	Evidence        []EvidenceView   `json:"evidence"`
	DataVersion     VersionView      `json:"data_version"`
	Notices         []string         `json:"notices"`
	UsedFallback    bool             `json:"used_fallback"`
}

func (s *ChatService) Ask(ctx context.Context, input ChatInput) (ChatResult, error) {
	lat, lon := JingAnTempleLatitude, JingAnTempleLongitude
	if input.LocationHint != nil && input.LocationHint.Latitude != 0 && input.LocationHint.Longitude != 0 {
		lat, lon = input.LocationHint.Latitude, input.LocationHint.Longitude
	}
	base, err := s.localAnswer(ctx, input.Message, lat, lon)
	if err != nil {
		return ChatResult{}, err
	}
	// A named restaurant opinion is constrained by local name/alias resolution.
	// Never let a provider turn an unknown or ambiguous restaurant into a broad
	// recommendation, and keep the unique-match answer tied to its local ID.
	if asksRestaurantOpinion(input.Message) {
		return base, nil
	}
	if s.apiKey == "" {
		base.UsedFallback = true
		base.Notices = append(base.Notices, "当前未配置 AI 密钥，已使用基于门店与评论主题摘要的本地回答。")
		return base, nil
	}
	answer, recommendations, evidence, usedTools, err := s.askDeepSeek(ctx, input, lat, lon)
	if err != nil {
		base.UsedFallback = true
		base.Notices = append(base.Notices, "AI 服务暂不可用，已使用基于门店与评论主题摘要的本地回答。")
		return base, nil
	}
	if !usedTools || strings.TrimSpace(answer) == "" || !recommendationsHaveEvidence(recommendations, evidence) {
		base.UsedFallback = true
		base.Notices = append(base.Notices, "AI 未返回可验证证据，已使用本地回答。")
		return base, nil
	}
	// A successful AI turn may legitimately have no search matches. Always use
	// its tool-derived sets so local fallback cards cannot leak into this path.
	base.Recommendations = recommendations
	base.Evidence = evidence
	base.Answer = answer
	base.UsedFallback = false
	base.Notices = append(base.Notices, "回答由 AI 基于受限的只读门店工具生成；请以门店卡片中的演示数据为准。")
	return base, nil
}

func recommendationsHaveEvidence(recommendations []RestaurantView, evidence []EvidenceView) bool {
	if len(recommendations) == 0 {
		return true
	}
	evidenceByRestaurantID := make(map[uint]struct{}, len(evidence))
	for _, item := range evidence {
		evidenceByRestaurantID[item.RestaurantID] = struct{}{}
	}
	for _, restaurant := range recommendations {
		if _, ok := evidenceByRestaurantID[restaurant.ID]; !ok {
			return false
		}
	}
	return true
}

func (s *ChatService) localAnswer(ctx context.Context, question string, lat, lon float64) (ChatResult, error) {
	version, err := s.restaurants.CurrentVersion(ctx)
	if err != nil {
		return ChatResult{}, err
	}
	notices := []string{"数据为虚构/脱敏演示数据，非实时大众点评信息；仅包含评论主题摘要，不含评论原文。"}
	if asksRestaurantOpinion(question) {
		matches, _, err := s.restaurants.FindForQuestion(ctx, question)
		if err != nil {
			return ChatResult{}, err
		}
		if len(matches) > 1 {
			candidates := matches[:min(5, len(matches))]
			ids := make([]uint, 0, len(candidates))
			for _, candidate := range candidates {
				ids = append(ids, candidate.ID)
			}
			evidence, err := s.restaurants.EvidenceByIDs(ctx, ids)
			if err != nil || !recommendationsHaveEvidence(candidates, evidence) {
				return ChatResult{Answer: "我找到多家名称相近的门店，请补充完整店名后再判断。", Recommendations: []RestaurantView{}, Evidence: []EvidenceView{}, DataVersion: version, Notices: notices, UsedFallback: true}, nil
			}
			return ChatResult{Answer: "我找到多家名称相近的门店，请补充完整店名后再判断。", Recommendations: candidates, Evidence: evidenceForRecommendations(candidates, evidence), DataVersion: version, Notices: notices, UsedFallback: true}, nil
		}
		if len(matches) == 1 {
			evidence, err := s.restaurants.EvidenceByIDs(ctx, []uint{matches[0].ID})
			if err != nil {
				return ChatResult{}, err
			}
			return ChatResult{Answer: opinionAnswer(matches[0], evidence), Recommendations: []RestaurantView{matches[0]}, Evidence: evidence, DataVersion: version, Notices: notices, UsedFallback: true}, nil
		}
		return ChatResult{Answer: "当前演示数据中没有找到这家门店，因此无法判断是否好吃。请核对店名，或换一个名称再试。", Recommendations: []RestaurantView{}, Evidence: []EvidenceView{}, DataVersion: version, Notices: notices, UsedFallback: true}, nil
	}
	cuisine := canonicalCuisine(question)
	// 自然语言问题不能作为门店文本检索条件传入：它包含“推荐几家”“附近”等意图词，
	// 在底层按 q 过滤时会错误排空结果。推荐分流仅传递已识别的标准菜系。
	rows, _, err := s.restaurants.List(ctx, SearchInput{Cuisine: cuisine, Latitude: lat, Longitude: lon, RadiusMeters: DefaultRadiusMeters, Limit: 5})
	if err != nil {
		return ChatResult{}, err
	}
	if len(rows) == 0 {
		return ChatResult{Answer: "在当前演示数据中，没有找到符合条件的静安寺附近门店。可以试试换一个菜系、店名或关键词。", Recommendations: []RestaurantView{}, Evidence: []EvidenceView{}, DataVersion: version, Notices: notices, UsedFallback: true}, nil
	}
	ids := make([]uint, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	evidence, err := s.restaurants.EvidenceByIDs(ctx, ids)
	if err != nil {
		return ChatResult{}, err
	}
	return ChatResult{Answer: recommendationAnswer(rows, cuisine), Recommendations: rows, Evidence: evidence, DataVersion: version, Notices: notices, UsedFallback: true}, nil
}
func asksRestaurantOpinion(question string) bool {
	q := strings.ToLower(question)
	// Recommendation requests must never enter the single-restaurant branch,
	// even when they also contain an opinion word such as “好吃”. That branch
	// only searches for a named restaurant and returns an early “not found”
	// response when no name matches.
	if asksRestaurantRecommendations(q) {
		return false
	}
	return strings.Contains(q, "好吃") || strings.Contains(q, "怎么样") || strings.Contains(q, "值得") || strings.Contains(q, "推荐吗")
}

func asksRestaurantRecommendations(question string) bool {
	for _, phrase := range []string{"推荐几", "推荐一些", "推荐哪", "来几家", "给我推荐", "有什么推荐", "有哪些推荐"} {
		if strings.Contains(question, phrase) {
			return true
		}
	}
	return false
}
func opinionAnswer(row RestaurantView, evidence []EvidenceView) string {
	positive, negative := "", ""
	if len(evidence) > 0 {
		positive = describeTopics(evidence[0].PositiveTopics[:min(2, len(evidence[0].PositiveTopics))])
		negative = describeTopics(evidence[0].NegativeTopics[:min(2, len(evidence[0].NegativeTopics))])
	}
	answer := fmt.Sprintf("从当前演示数据看，%s 的评分为 %.1f，约有 %d 条汇总样本。", row.Name, row.Rating, row.ReviewCount)
	if positive != "" {
		answer += "较常见的正向主题是：" + positive + "。"
	}
	if negative != "" {
		answer += "需要留意：" + negative + "。"
	}
	return answer
}
func recommendationAnswer(rows []RestaurantView, cuisine string) string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, fmt.Sprintf("%s（%.1f 分，约 %dm）", row.Name, row.Rating, row.DistanceM))
	}
	prefix := "静安寺 2 公里内"
	if cuisine != "" {
		prefix += cuisine
	}
	return prefix + "的演示推荐有：" + strings.Join(names, "、") + "。可结合人均、距离和评论主题选择。"
}

type toolExecution struct {
	Recommendations []RestaurantView
	Evidence        []EvidenceView
}

// deepSeekMessage follows the Chat Completions protocol used by DeepSeek's
// beta endpoint. Content is a pointer so assistant tool
// call messages are sent back as content: null, as required by the protocol.
type deepSeekMessage struct {
	Role             string             `json:"role"`
	Content          *string            `json:"content"`
	ReasoningContent *string            `json:"reasoning_content,omitempty"`
	ToolCalls        []deepSeekToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string             `json:"tool_call_id,omitempty"`
}

type deepSeekRequest struct {
	Model           string            `json:"model"`
	Messages        []deepSeekMessage `json:"messages"`
	Tools           []deepSeekTool    `json:"tools"`
	ToolChoice      string            `json:"tool_choice"`
	Thinking        deepSeekThinking  `json:"thinking"`
	ReasoningEffort string            `json:"reasoning_effort,omitempty"`
}

type deepSeekThinking struct {
	Type string `json:"type"`
}

type deepSeekTool struct {
	Type     string                 `json:"type"`
	Function deepSeekFunctionSchema `json:"function"`
}

type deepSeekFunctionSchema struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Strict      bool           `json:"strict"`
	Parameters  map[string]any `json:"parameters"`
}

type deepSeekToolCall struct {
	ID       string                   `json:"id"`
	Type     string                   `json:"type"`
	Function deepSeekFunctionCallData `json:"function"`
}

type deepSeekFunctionCallData struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type deepSeekPayload struct {
	Choices []deepSeekChoice `json:"choices"`
}

type deepSeekChoice struct {
	Message deepSeekMessage `json:"message"`
}

func (s *ChatService) askDeepSeek(ctx context.Context, input ChatInput, lat, lon float64) (string, []RestaurantView, []EvidenceView, bool, error) {
	messages := deepSeekConversation(input)
	used := false
	totalToolCalls := 0
	results := toolExecution{}
	// Only IDs returned by search_restaurants in this conversation can be used
	// for evidence. This prevents the model from attaching unrelated evidence.
	searchHits := make(map[uint]RestaurantView)

	for turn := 0; turn < 3; turn++ {
		request := deepSeekRequest{
			Model:      s.model,
			Messages:   messages,
			Tools:      deepSeekTools(),
			ToolChoice: "auto",
			Thinking:   deepSeekThinking{Type: s.thinking},
		}
		if s.thinking == "enabled" {
			request.ReasoningEffort = s.reasoning
		}
		payload, err := s.callDeepSeek(ctx, request)
		if err != nil {
			return "", nil, nil, used, err
		}
		if len(payload.Choices) == 0 {
			return "", nil, nil, used, fmt.Errorf("DeepSeek returned no choices")
		}

		assistant := payload.Choices[0].Message
		calls := assistant.ToolCalls
		if len(calls) == 0 {
			answer := ""
			if assistant.Content != nil {
				answer = strings.TrimSpace(*assistant.Content)
			}
			return answer, results.Recommendations, evidenceForRecommendations(results.Recommendations, results.Evidence), used, nil
		}
		if err := validateToolCallLimits(len(calls), totalToolCalls); err != nil {
			return "", nil, nil, used, err
		}
		totalToolCalls += len(calls)

		assistant.Role = "assistant"
		messages = append(messages, assistant)
		for _, call := range calls {
			if call.ID == "" || call.Type != "function" || call.Function.Name == "" {
				return "", nil, nil, used, fmt.Errorf("invalid DeepSeek tool call")
			}
			if call.Function.Name == "get_restaurant_evidence" {
				restaurantID, err := evidenceRestaurantID(call.Function.Arguments)
				if err != nil {
					return "", nil, nil, used, err
				}
				if _, ok := searchHits[restaurantID]; !ok {
					return "", nil, nil, used, fmt.Errorf("evidence requested for a restaurant outside the conversation search hits")
				}
			}

			toolResult, err := s.executeTool(ctx, call.Function.Name, call.Function.Arguments, lat, lon)
			if err != nil {
				return "", nil, nil, used, err
			}
			used = true
			if len(toolResult.Recommendations) > 0 {
				results.Recommendations = mergeRestaurants(results.Recommendations, toolResult.Recommendations)
				for _, restaurant := range toolResult.Recommendations {
					searchHits[restaurant.ID] = restaurant
				}
			}
			if len(toolResult.Evidence) > 0 {
				results.Evidence = mergeEvidence(results.Evidence, toolResult.Evidence)
			}
			serialized, err := json.Marshal(map[string]any{"recommendations": toolResult.Recommendations, "evidence": toolResult.Evidence})
			if err != nil {
				return "", nil, nil, used, err
			}
			content := string(serialized)
			messages = append(messages, deepSeekMessage{Role: "tool", ToolCallID: call.ID, Content: &content})
		}
	}

	return "", results.Recommendations, results.Evidence, used, fmt.Errorf("DeepSeek tool-call turn limit exceeded")
}

func validateToolCallLimits(callsThisTurn, previousCalls int) error {
	if callsThisTurn > maxToolCallsPerTurn {
		return fmt.Errorf("DeepSeek returned too many tool calls in one turn")
	}
	if previousCalls+callsThisTurn > maxToolCallsTotal {
		return fmt.Errorf("DeepSeek returned too many tool calls")
	}
	return nil
}

func (s *ChatService) callDeepSeek(ctx context.Context, body deepSeekRequest) (deepSeekPayload, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return deepSeekPayload{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.completionsURL, bytes.NewReader(encoded))
	if err != nil {
		return deepSeekPayload{}, fmt.Errorf("could not create DeepSeek request")
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return deepSeekPayload{}, fmt.Errorf("DeepSeek request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return deepSeekPayload{}, fmt.Errorf("DeepSeek returned HTTP %d", resp.StatusCode)
	}
	var payload deepSeekPayload
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return deepSeekPayload{}, fmt.Errorf("invalid DeepSeek response")
	}
	return payload, nil
}

func deepSeekConversation(input ChatInput) []deepSeekMessage {
	system := "你是上海本地美食问答助手。只能依据 search_restaurants 和 get_restaurant_evidence 两个工具的返回结果回答，不能声称访问网站或实时数据。回答必须简洁，明确数据为演示数据。严格执行工具工作流：任何非空门店推荐必须先调用 search_restaurants；只能展示本次搜索返回的门店；对最终准备展示的每一个 restaurant_id，必须逐个调用 get_restaurant_evidence，并且仅在每家均已取得对应证据后才输出最终文本。单店好不好吃的判断也必须先查找或搜索门店，再获取该门店证据。未调用工具、没有搜索命中或任一门店缺少证据时，不得返回门店推荐，只能说明无法提供有证据支持的推荐。"
	messages := make([]deepSeekMessage, 0, len(input.History)+2)
	messages = append(messages, deepSeekMessage{Role: "system", Content: &system})
	for _, item := range input.History {
		content := item.Content
		messages = append(messages, deepSeekMessage{Role: item.Role, Content: &content})
	}
	message := input.Message
	return append(messages, deepSeekMessage{Role: "user", Content: &message})
}

func deepSeekTools() []deepSeekTool {
	return []deepSeekTool{
		{Type: "function", Function: deepSeekFunctionSchema{Name: "search_restaurants", Description: "检索静安寺附近的演示门店。", Strict: true, Parameters: map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{"query": map[string]any{"type": "string"}, "cuisine": map[string]any{"type": "string"}, "latitude": map[string]any{"type": "number"}, "longitude": map[string]any{"type": "number"}, "radius_meters": map[string]any{"type": "number", "minimum": 1, "maximum": 2000}, "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 5}}, "required": []string{"query", "cuisine", "latitude", "longitude", "radius_meters", "limit"}}}},
		{Type: "function", Function: deepSeekFunctionSchema{Name: "get_restaurant_evidence", Description: "取得门店评分和评论主题摘要证据。", Strict: true, Parameters: map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{"restaurant_id": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"restaurant_id"}}}},
	}
}

func (s *ChatService) executeTool(ctx context.Context, name, args string, defaultLat, defaultLon float64) (toolExecution, error) {
	switch name {
	case "search_restaurants":
		var input struct {
			Query     *string  `json:"query"`
			Cuisine   *string  `json:"cuisine"`
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
			Radius    *float64 `json:"radius_meters"`
			Limit     *int     `json:"limit"`
		}
		if err := decodeStrict(args, &input, "query", "cuisine", "latitude", "longitude", "radius_meters", "limit"); err != nil {
			return toolExecution{}, fmt.Errorf("search_restaurants 参数无效：%w", err)
		}
		if input.Query == nil || input.Cuisine == nil || input.Latitude == nil || input.Longitude == nil || input.Radius == nil || input.Limit == nil {
			return toolExecution{}, fmt.Errorf("search_restaurants 参数无效：必填字段不得为 null")
		}
		if *input.Radius < 1 || *input.Radius > DefaultRadiusMeters || *input.Limit < 1 || *input.Limit > 5 || *input.Latitude < 30 || *input.Latitude > 32 || *input.Longitude < 120 || *input.Longitude > 122 {
			return toolExecution{}, fmt.Errorf("search_restaurants 参数超出允许范围")
		}
		rows, _, err := s.restaurants.List(ctx, SearchInput{*input.Query, *input.Cuisine, *input.Latitude, *input.Longitude, *input.Radius, *input.Limit})
		if err != nil {
			return toolExecution{}, err
		}
		return toolExecution{Recommendations: rows}, nil
	case "get_restaurant_evidence":
		restaurantID, err := evidenceRestaurantID(args)
		if err != nil {
			return toolExecution{}, err
		}
		evidence, err := s.restaurants.EvidenceByIDs(ctx, []uint{restaurantID})
		if err != nil {
			return toolExecution{}, err
		}
		for _, item := range evidence {
			if item.RestaurantID != restaurantID {
				return toolExecution{}, fmt.Errorf("get_restaurant_evidence 返回了与请求门店不匹配的证据：%d", item.RestaurantID)
			}
		}
		if len(evidence) == 0 {
			return toolExecution{}, fmt.Errorf("get_restaurant_evidence 未找到 restaurant_id %d 的证据", restaurantID)
		}
		return toolExecution{Evidence: evidence}, nil
	default:
		return toolExecution{}, fmt.Errorf("不允许的工具：%s", name)
	}
}
func decodeStrict(raw string, target any, requiredFields ...string) error {
	var fields map[string]json.RawMessage
	objectDecoder := json.NewDecoder(strings.NewReader(raw))
	if err := objectDecoder.Decode(&fields); err != nil {
		return err
	}
	if fields == nil {
		return fmt.Errorf("参数必须是 JSON 对象")
	}
	if objectDecoder.Decode(&struct{}{}) != io.EOF {
		return fmt.Errorf("参数必须是单个 JSON 对象")
	}
	for _, field := range requiredFields {
		if _, ok := fields[field]; !ok {
			return fmt.Errorf("缺少必填字段 %q", field)
		}
	}

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func evidenceRestaurantID(args string) (uint, error) {
	var input struct {
		RestaurantID *uint `json:"restaurant_id"`
	}
	if err := decodeStrict(args, &input, "restaurant_id"); err != nil {
		return 0, fmt.Errorf("get_restaurant_evidence 参数无效：%w", err)
	}
	if input.RestaurantID == nil || *input.RestaurantID == 0 {
		return 0, fmt.Errorf("restaurant_id 必须为正数")
	}
	return *input.RestaurantID, nil
}
func mergeRestaurants(existing, added []RestaurantView) []RestaurantView {
	seen := make(map[uint]struct{}, len(existing)+len(added))
	out := make([]RestaurantView, 0, len(existing)+len(added))
	for _, value := range existing {
		if _, ok := seen[value.ID]; ok {
			continue
		}
		seen[value.ID] = struct{}{}
		out = append(out, value)
	}
	for _, value := range added {
		if _, ok := seen[value.ID]; ok {
			continue
		}
		seen[value.ID] = struct{}{}
		out = append(out, value)
	}
	return out
}
func mergeEvidence(existing, added []EvidenceView) []EvidenceView {
	seen := make(map[uint]struct{}, len(existing)+len(added))
	out := make([]EvidenceView, 0, len(existing)+len(added))
	for _, value := range existing {
		if _, ok := seen[value.RestaurantID]; ok {
			continue
		}
		seen[value.RestaurantID] = struct{}{}
		out = append(out, value)
	}
	for _, value := range added {
		if _, ok := seen[value.RestaurantID]; ok {
			continue
		}
		seen[value.RestaurantID] = struct{}{}
		out = append(out, value)
	}
	return out
}

func evidenceForRecommendations(recommendations []RestaurantView, evidence []EvidenceView) []EvidenceView {
	byRestaurantID := make(map[uint]EvidenceView, len(evidence))
	for _, item := range evidence {
		byRestaurantID[item.RestaurantID] = item
	}
	matched := make([]EvidenceView, 0, min(len(recommendations), len(evidence)))
	for _, restaurant := range recommendations {
		if item, ok := byRestaurantID[restaurant.ID]; ok {
			matched = append(matched, item)
		}
	}
	return matched
}

var restaurantNameQuote = regexp.MustCompile("[《\"“]([^》\"”]{2,80})[》\"”]")

func ExtractRestaurantName(question string) string {
	match := restaurantNameQuote.FindStringSubmatch(question)
	if len(match) == 2 {
		return match[1]
	}
	return ""
}

var _ = repository.IsNotFound
