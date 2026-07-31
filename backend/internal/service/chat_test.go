package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeRestaurantLookup struct{}

func (fakeRestaurantLookup) CurrentVersion(context.Context) (VersionView, error) {
	return VersionView{ID: 1, VersionCode: "demo", DisplayName: "演示数据"}, nil
}
func (fakeRestaurantLookup) List(context.Context, SearchInput) ([]RestaurantView, VersionView, error) {
	row := RestaurantView{ID: 1, Name: "樱町寿司", Cuisine: "日料", Rating: 4.6, DistanceM: 300, ReviewCount: 30, Highlights: []string{"食材新鲜"}}
	return []RestaurantView{row}, VersionView{ID: 1, VersionCode: "demo"}, nil
}
func (fakeRestaurantLookup) FindForQuestion(context.Context, string) ([]RestaurantView, VersionView, error) {
	return []RestaurantView{}, VersionView{ID: 1, VersionCode: "demo"}, nil
}
func (fakeRestaurantLookup) EvidenceByIDs(context.Context, []uint) ([]EvidenceView, error) {
	return []EvidenceView{{RestaurantID: 1, RestaurantName: "樱町寿司", PositiveTopics: []TopicView{}, NegativeTopics: []TopicView{}, NeutralTopics: []TopicView{}}}, nil
}

type multiRestaurantLookup struct{ fakeRestaurantLookup }

func (multiRestaurantLookup) List(context.Context, SearchInput) ([]RestaurantView, VersionView, error) {
	return []RestaurantView{
		{ID: 1, Name: "one", Cuisine: "test", Rating: 4.6, DistanceM: 300, ReviewCount: 30},
		{ID: 2, Name: "two", Cuisine: "test", Rating: 4.5, DistanceM: 400, ReviewCount: 20},
	}, VersionView{ID: 1, VersionCode: "demo"}, nil
}

func (multiRestaurantLookup) EvidenceByIDs(_ context.Context, ids []uint) ([]EvidenceView, error) {
	evidence := make([]EvidenceView, 0, len(ids))
	for _, id := range ids {
		evidence = append(evidence, EvidenceView{RestaurantID: id, RestaurantName: fmt.Sprintf("restaurant-%d", id), PositiveTopics: []TopicView{}, NegativeTopics: []TopicView{}, NeutralTopics: []TopicView{}})
	}
	return evidence, nil
}

type ambiguousRestaurantLookup struct {
	fakeRestaurantLookup
	missingEvidence bool
}

func (ambiguousRestaurantLookup) FindForQuestion(context.Context, string) ([]RestaurantView, VersionView, error) {
	return []RestaurantView{
		{ID: 1, Name: "same-name-one", Cuisine: "test", Rating: 4.6},
		{ID: 2, Name: "same-name-two", Cuisine: "test", Rating: 4.5},
	}, VersionView{ID: 1, VersionCode: "demo"}, nil
}

func (l ambiguousRestaurantLookup) EvidenceByIDs(_ context.Context, ids []uint) ([]EvidenceView, error) {
	if l.missingEvidence {
		ids = ids[:1]
	}
	evidence := make([]EvidenceView, 0, len(ids))
	for _, id := range ids {
		evidence = append(evidence, EvidenceView{RestaurantID: id, RestaurantName: fmt.Sprintf("restaurant-%d", id), PositiveTopics: []TopicView{}, NegativeTopics: []TopicView{}, NeutralTopics: []TopicView{}})
	}
	return evidence, nil
}

type emptyAIResultLookup struct {
	fakeRestaurantLookup
	listCalls int
}

func (l *emptyAIResultLookup) List(ctx context.Context, input SearchInput) ([]RestaurantView, VersionView, error) {
	l.listCalls++
	if l.listCalls == 1 {
		return l.fakeRestaurantLookup.List(ctx, input)
	}
	return []RestaurantView{}, VersionView{ID: 1, VersionCode: "demo"}, nil
}

type routingRestaurantLookup struct {
	listInputs  []SearchInput
	findQueries []string
}

func (r *routingRestaurantLookup) CurrentVersion(context.Context) (VersionView, error) {
	return VersionView{ID: 1, VersionCode: "demo", DisplayName: "演示数据"}, nil
}

func (r *routingRestaurantLookup) List(_ context.Context, input SearchInput) ([]RestaurantView, VersionView, error) {
	r.listInputs = append(r.listInputs, input)
	if input.Query != "" || input.Cuisine != "日料" {
		return []RestaurantView{}, VersionView{ID: 1, VersionCode: "demo"}, nil
	}
	rows := make([]RestaurantView, 0, 5)
	for id := uint(1); id <= 5; id++ {
		rows = append(rows, RestaurantView{ID: id, Name: "日料门店", Cuisine: "日料", Rating: 4.5, ReviewCount: 20})
	}
	return rows, VersionView{ID: 1, VersionCode: "demo"}, nil
}

func (r *routingRestaurantLookup) FindForQuestion(_ context.Context, question string) ([]RestaurantView, VersionView, error) {
	r.findQueries = append(r.findQueries, question)
	if strings.Contains(question, "樱町寿司") {
		return []RestaurantView{{ID: 1, Name: "樱町寿司", Cuisine: "日料", Rating: 4.7, ReviewCount: 328}}, VersionView{ID: 1, VersionCode: "demo"}, nil
	}
	return []RestaurantView{}, VersionView{ID: 1, VersionCode: "demo"}, nil
}

func (r *routingRestaurantLookup) EvidenceByIDs(_ context.Context, ids []uint) ([]EvidenceView, error) {
	evidence := make([]EvidenceView, 0, len(ids))
	for _, id := range ids {
		evidence = append(evidence, EvidenceView{RestaurantID: id, RestaurantName: "樱町寿司", PositiveTopics: []TopicView{{Topic: "食材新鲜", MentionCount: 8}}, NegativeTopics: []TopicView{}, NeutralTopics: []TopicView{}})
	}
	return evidence, nil
}

func TestDeepSeekToolsAreStrictAndReadOnly(t *testing.T) {
	tools := deepSeekTools()
	if len(tools) != 2 {
		t.Fatalf("tool count = %d", len(tools))
	}
	for _, tool := range tools {
		if !tool.Function.Strict || tool.Type != "function" {
			t.Fatalf("tool is not strict function: %#v", tool)
		}
		if tool.Function.Parameters["additionalProperties"] != false {
			t.Fatalf("tool permits unknown properties: %#v", tool.Function.Parameters)
		}
	}
}

func TestDeepSeekToolsMarshalWithChatCompletionsFunctionSchemaKeys(t *testing.T) {
	encoded, err := json.Marshal(deepSeekRequest{Tools: deepSeekTools()})
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Tools []map[string]json.RawMessage `json:"tools"`
	}
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Tools) != 2 {
		t.Fatalf("marshaled tool count = %d", len(payload.Tools))
	}
	for _, tool := range payload.Tools {
		for _, key := range []string{"type", "function"} {
			if _, ok := tool[key]; !ok {
				t.Fatalf("chat completions tool schema is missing %q: %s", key, encoded)
			}
		}
		var function map[string]json.RawMessage
		if err := json.Unmarshal(tool["function"], &function); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"name", "description", "strict", "parameters"} {
			if _, ok := function[key]; !ok {
				t.Fatalf("function schema is missing %q: %s", key, encoded)
			}
		}
		for _, key := range []string{"Type", "Function", "Name", "Description", "Strict", "Parameters"} {
			if _, ok := tool[key]; ok {
				t.Fatalf("chat completions tool schema must not contain Go field %q: %s", key, encoded)
			}
		}
	}
}

func TestAskDeepSeekDefaultsToDisabledThinkingWithoutReasoningEffort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if _, ok := payload["reasoning_effort"]; ok {
			t.Fatalf("disabled thinking request must not include reasoning_effort: %v", payload)
		}
		var thinking deepSeekThinking
		if err := json.Unmarshal(payload["thinking"], &thinking); err != nil {
			t.Fatal(err)
		}
		if thinking.Type != "disabled" {
			t.Fatalf("thinking.type = %q, want disabled", thinking.Type)
		}
		_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
			Role:    "assistant",
			Content: stringPointer("answer"),
		}}}})
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "test-model", server.URL, "", "high", time.Second)
	if _, _, _, _, err := svc.askDeepSeek(t.Context(), ChatInput{Message: "test"}, JingAnTempleLatitude, JingAnTempleLongitude); err != nil {
		t.Fatal(err)
	}
}

func TestDeepSeekToolMessageOmitsReasoningContent(t *testing.T) {
	content := `{"recommendations":[],"evidence":[]}`
	encoded, err := json.Marshal(deepSeekMessage{
		Role:       "tool",
		ToolCallID: "call-search",
		Content:    &content,
	})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["reasoning_content"]; ok {
		t.Fatalf("tool message must not include reasoning_content: %s", encoded)
	}
}

func TestExecuteToolRejectsUnknownAndInvalidArguments(t *testing.T) {
	svc := &ChatService{}
	if _, err := svc.executeTool(t.Context(), "unexpected", "{}", 0, 0); err == nil {
		t.Fatal("expected unknown tool rejection")
	}
	if _, err := svc.executeTool(t.Context(), "search_restaurants", `{"query":"日料","cuisine":"日料","latitude":31.22,"longitude":121.44,"radius_meters":3000,"limit":5}`, 0, 0); err == nil {
		t.Fatal("expected invalid radius rejection")
	}
	if _, err := svc.executeTool(t.Context(), "get_restaurant_evidence", `{"restaurant_id":1,"extra":true}`, 0, 0); err == nil {
		t.Fatal("expected unknown property rejection")
	}
	if _, err := svc.executeTool(t.Context(), "get_restaurant_evidence", `{"restaurant_id":1} {}`, 0, 0); err == nil {
		t.Fatal("expected trailing JSON rejection")
	}
}

func TestExecuteToolRejectsMissingRequiredArguments(t *testing.T) {
	svc := &ChatService{}
	validSearch := map[string]any{
		"query":         "日料",
		"cuisine":       "日料",
		"latitude":      31.22,
		"longitude":     121.44,
		"radius_meters": 300,
		"limit":         5,
	}
	for _, missing := range []string{"query", "cuisine", "latitude", "longitude", "radius_meters", "limit"} {
		t.Run("search missing "+missing, func(t *testing.T) {
			arguments := make(map[string]any, len(validSearch)-1)
			for key, value := range validSearch {
				if key != missing {
					arguments[key] = value
				}
			}
			raw, err := json.Marshal(arguments)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.executeTool(t.Context(), "search_restaurants", string(raw), 0, 0); err == nil {
				t.Fatalf("expected missing %q rejection", missing)
			}
		})
	}
	if _, err := svc.executeTool(t.Context(), "get_restaurant_evidence", `{}`, 0, 0); err == nil {
		t.Fatal("expected missing restaurant_id rejection")
	}
	if _, err := svc.executeTool(t.Context(), "search_restaurants", `{"query":null,"cuisine":"日料","latitude":31.22,"longitude":121.44,"radius_meters":300,"limit":5}`, 0, 0); err == nil {
		t.Fatal("expected null required search argument rejection")
	}
	if _, err := svc.executeTool(t.Context(), "get_restaurant_evidence", `{"restaurant_id":null}`, 0, 0); err == nil {
		t.Fatal("expected null required evidence argument rejection")
	}
}

func TestAskDeepSeekRejectsEvidenceForRestaurantOutsideSearchHits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[
			{"id":"call-search","type":"function","function":{"name":"search_restaurants","arguments":"{\"query\":\"\",\"cuisine\":\"\",\"latitude\":31.224361,\"longitude\":121.445344,\"radius_meters\":2000,\"limit\":5}"}},
			{"id":"call-evidence","type":"function","function":{"name":"get_restaurant_evidence","arguments":"{\"restaurant_id\":999}"}}
		]}}]}`))
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "test-model", server.URL, "disabled", "high", time.Second)
	_, _, _, _, err := svc.askDeepSeek(t.Context(), ChatInput{Message: "测试"}, JingAnTempleLatitude, JingAnTempleLongitude)
	if err == nil || !strings.Contains(err.Error(), "outside the conversation search hits") {
		t.Fatalf("expected rejection for evidence outside search hits, got %v", err)
	}
}

func TestAskDoesNotKeepFallbackCardsWhenAIToolSearchHasNoMatches(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call-search","type":"function","function":{"name":"search_restaurants","arguments":"{\"query\":\"no-match\",\"cuisine\":\"\",\"latitude\":31.224361,\"longitude\":121.445344,\"radius_meters\":2000,\"limit\":5}"}}]}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"no matching restaurants"}}]}`))
	}))
	defer server.Close()

	lookup := &emptyAIResultLookup{}
	svc := NewChatService(lookup, "test-key", "test-model", server.URL, "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "recommend"})
	if err != nil {
		t.Fatal(err)
	}
	if result.UsedFallback || len(result.Recommendations) != 0 || len(result.Evidence) != 0 {
		t.Fatalf("AI tool result leaked fallback cards: %#v", result)
	}
}

func TestAskFallsBackWhenAIRecommendationsHaveNoEvidence(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
				Role:      "assistant",
				ToolCalls: testSearchToolCalls(1, 1),
			}}}})
			return
		}
		_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{Role: "assistant", Content: stringPointer("AI answer without evidence")}}}})
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "recommend"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedFallback || result.Answer == "AI answer without evidence" || len(result.Recommendations) != 1 || len(result.Evidence) != 1 {
		t.Fatalf("AI result without evidence did not fall back: %#v", result)
	}
}

func TestAskFallsBackWhenAIRecommendationsHavePartialEvidence(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		switch requests {
		case 1:
			_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
				Role:      "assistant",
				ToolCalls: testSearchToolCalls(1, 1),
			}}}})
		case 2:
			_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
				Role: "assistant",
				ToolCalls: []deepSeekToolCall{{
					ID:   "call-evidence-1",
					Type: "function",
					Function: deepSeekFunctionCallData{
						Name:      "get_restaurant_evidence",
						Arguments: `{"restaurant_id":1}`,
					},
				}},
			}}}})
		default:
			_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{Role: "assistant", Content: stringPointer("AI answer with partial evidence")}}}})
		}
	}))
	defer server.Close()

	svc := NewChatService(multiRestaurantLookup{}, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "recommend"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedFallback || result.Answer == "AI answer with partial evidence" || len(result.Recommendations) != 2 || len(result.Evidence) != 2 {
		t.Fatalf("AI result with partial evidence did not fall back: %#v", result)
	}
}

func TestLocalAnswerAmbiguousMatchesIncludeEvidenceForEveryCandidate(t *testing.T) {
	svc := NewChatService(ambiguousRestaurantLookup{}, "", "deepseek-v4-pro", "https://api.deepseek.com/beta", "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "好吃"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedFallback || len(result.Recommendations) != 2 || len(result.Evidence) != 2 || !recommendationsHaveEvidence(result.Recommendations, result.Evidence) {
		t.Fatalf("ambiguous candidates do not have complete evidence: %#v", result)
	}
}

func TestAskFallbackAmbiguousMatchesWithoutCompleteEvidenceReturnsNoCards(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{Role: "assistant", Content: stringPointer("unverified answer")}}}})
	}))
	defer server.Close()

	svc := NewChatService(ambiguousRestaurantLookup{missingEvidence: true}, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "好吃"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedFallback || len(result.Recommendations) != 0 || len(result.Evidence) != 0 || result.Answer == "unverified answer" {
		t.Fatalf("ambiguous fallback exposed cards without complete evidence: %#v", result)
	}
}

func TestNamedRestaurantOpinionsNeverCallDeepSeek(t *testing.T) {
	tests := []struct {
		name                string
		lookup              RestaurantLookup
		message             string
		wantRecommendations int
		wantEvidence        int
	}{
		{
			name:                "unknown restaurant",
			lookup:              &routingRestaurantLookup{},
			message:             "不存在的店好吃吗",
			wantRecommendations: 0,
			wantEvidence:        0,
		},
		{
			name:                "ambiguous restaurant",
			lookup:              ambiguousRestaurantLookup{},
			message:             "好吃吗",
			wantRecommendations: 2,
			wantEvidence:        2,
		},
		{
			name:                "unique restaurant",
			lookup:              &routingRestaurantLookup{},
			message:             "樱町寿司好吃吗",
			wantRecommendations: 1,
			wantEvidence:        1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				called = true
			}))
			defer server.Close()

			svc := NewChatService(tt.lookup, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
			result, err := svc.Ask(t.Context(), ChatInput{Message: tt.message})
			if err != nil {
				t.Fatal(err)
			}
			if called {
				t.Fatal("DeepSeek was called for a named restaurant opinion")
			}
			if len(result.Recommendations) != tt.wantRecommendations || len(result.Evidence) != tt.wantEvidence {
				t.Fatalf("recommendations=%d evidence=%d, want %d and %d", len(result.Recommendations), len(result.Evidence), tt.wantRecommendations, tt.wantEvidence)
			}
			if !recommendationsHaveEvidence(result.Recommendations, result.Evidence) {
				t.Fatalf("local named-restaurant result lacks evidence: %#v", result)
			}
			if tt.name == "unique restaurant" && result.Recommendations[0].ID != 1 {
				t.Fatalf("unique restaurant answer selected another restaurant: %#v", result.Recommendations)
			}
		})
	}
}

func stringPointer(value string) *string { return &value }

func TestAskDeepSeekPreservesAssistantToolCallsAndReasoningContent(t *testing.T) {
	const reasoningContent = "internal reasoning must only be returned to DeepSeek"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got, want := r.URL.Path, "/chat/completions"; got != want {
			t.Errorf("request path = %q, want %q", got, want)
		}
		var payload deepSeekRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if requests == 1 {
			if payload.Model != "deepseek-v4-pro" || payload.Thinking.Type != "enabled" || payload.ReasoningEffort != "high" || len(payload.Tools) != 2 {
				t.Fatalf("unexpected first request: %#v", payload)
			}
			if len(payload.Messages) < 2 || payload.Messages[0].Role != "system" || payload.Messages[0].Content == nil {
				t.Fatalf("missing DeepSeek system instruction: %#v", payload.Messages)
			}
			for _, required := range []string{"任何非空门店推荐必须先调用 search_restaurants", "逐个调用 get_restaurant_evidence", "每家均已取得对应证据后才输出最终文本", "不得返回门店推荐"} {
				if !strings.Contains(*payload.Messages[0].Content, required) {
					t.Fatalf("system instruction is missing %q: %s", required, *payload.Messages[0].Content)
				}
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"reasoning_content":"internal reasoning must only be returned to DeepSeek","tool_calls":[{"id":"call-search","type":"function","function":{"name":"search_restaurants","arguments":"{\"query\":\"\",\"cuisine\":\"\",\"latitude\":31.224361,\"longitude\":121.445344,\"radius_meters\":2000,\"limit\":5}"}}]}}]}`))
			return
		}
		if requests == 2 {
			if len(payload.Messages) < 2 {
				t.Fatalf("second request lacks tool conversation: %#v", payload.Messages)
			}
			assistant := payload.Messages[len(payload.Messages)-2]
			tool := payload.Messages[len(payload.Messages)-1]
			if assistant.Role != "assistant" || len(assistant.ToolCalls) != 1 || assistant.ToolCalls[0].ID != "call-search" {
				t.Fatalf("assistant tool calls were not preserved: %#v", assistant)
			}
			if assistant.ReasoningContent == nil || *assistant.ReasoningContent != reasoningContent {
				t.Fatalf("assistant reasoning content was not preserved: %#v", assistant)
			}
			if tool.Role != "tool" || tool.ToolCallID != "call-search" || tool.Content == nil || tool.ReasoningContent != nil {
				t.Fatalf("tool result was not appended: %#v", tool)
			}
			_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
				Role: "assistant",
				ToolCalls: []deepSeekToolCall{{
					ID:   "call-evidence",
					Type: "function",
					Function: deepSeekFunctionCallData{
						Name:      "get_restaurant_evidence",
						Arguments: `{"restaurant_id":1}`,
					},
				}},
			}}}})
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"根据演示数据推荐门店。","reasoning_content":"final reasoning must not reach the client"}}]}`))
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "deepseek-v4-pro", server.URL, "enabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "推荐门店"})
	if err != nil {
		t.Fatal(err)
	}
	if result.UsedFallback || requests != 3 {
		t.Fatalf("unexpected chat result: %#v, requests=%d", result, requests)
	}
	response, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(response), reasoningContent) || strings.Contains(string(response), "final reasoning must not reach the client") {
		t.Fatalf("chat response leaked reasoning content: %s", response)
	}
}

func TestAskDeepSeekRejectsMoreThanFiveToolCallsInOneTurn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
			Role:      "assistant",
			ToolCalls: testSearchToolCalls(6, 1),
		}}}})
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	_, _, _, _, err := svc.askDeepSeek(t.Context(), ChatInput{Message: "推荐门店"}, JingAnTempleLatitude, JingAnTempleLongitude)
	if err == nil || !strings.Contains(err.Error(), "too many tool calls in one turn") {
		t.Fatalf("expected per-turn tool call limit error, got %v", err)
	}
}

func TestAskDeepSeekRejectsMoreThanTenToolCallsInConversation(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		counts := []int{5, 5, 1}
		_ = json.NewEncoder(w).Encode(deepSeekPayload{Choices: []deepSeekChoice{{Message: deepSeekMessage{
			Role:      "assistant",
			ToolCalls: testSearchToolCalls(counts[requests-1], requests),
		}}}})
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	_, _, _, _, err := svc.askDeepSeek(t.Context(), ChatInput{Message: "推荐门店"}, JingAnTempleLatitude, JingAnTempleLongitude)
	if err == nil || !strings.Contains(err.Error(), "too many tool calls") {
		t.Fatalf("expected total tool call limit error, got %v", err)
	}
	if requests != 3 {
		t.Fatalf("provider requests = %d, want 3", requests)
	}
}

func TestAskWithoutDeepSeekKeyNeverCallsProvider(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	defer server.Close()

	svc := NewChatService(fakeRestaurantLookup{}, "", "deepseek-v4-pro", server.URL, "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "推荐门店"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedFallback || called {
		t.Fatalf("used_fallback=%t provider_called=%t, want true false", result.UsedFallback, called)
	}
}

func testSearchToolCalls(count, turn int) []deepSeekToolCall {
	calls := make([]deepSeekToolCall, 0, count)
	for i := 0; i < count; i++ {
		calls = append(calls, deepSeekToolCall{
			ID:   fmt.Sprintf("call-%d-%d", turn, i),
			Type: "function",
			Function: deepSeekFunctionCallData{
				Name:      "search_restaurants",
				Arguments: `{"query":"","cuisine":"","latitude":31.224361,"longitude":121.445344,"radius_meters":2000,"limit":5}`,
			},
		})
	}
	return calls
}

func TestExecuteToolRejectsMismatchedEvidence(t *testing.T) {
	svc := &ChatService{restaurants: fakeRestaurantLookup{}}
	_, err := svc.executeTool(t.Context(), "get_restaurant_evidence", `{"restaurant_id":2}`, 0, 0)
	if err == nil || !strings.Contains(err.Error(), "不匹配") {
		t.Fatalf("expected mismatched evidence rejection, got %v", err)
	}
}

func TestMergeRestaurantsPreservesRepositoryRankOrder(t *testing.T) {
	existing := []RestaurantView{
		{ID: 2, Name: "综合排名第一", Rating: 4.2},
		{ID: 1, Name: "综合排名第二", Rating: 4.9},
	}
	added := []RestaurantView{
		{ID: 3, Name: "另一检索第一", Rating: 4.0},
		{ID: 1, Name: "重复门店", Rating: 5.0},
	}
	merged := mergeRestaurants(existing, added)
	wantIDs := []uint{2, 1, 3}
	if len(merged) != len(wantIDs) {
		t.Fatalf("merged count=%d, want=%d", len(merged), len(wantIDs))
	}
	for i, wantID := range wantIDs {
		if merged[i].ID != wantID {
			t.Fatalf("merged IDs=%v, want=%v", []uint{merged[0].ID, merged[1].ID, merged[2].ID}, wantIDs)
		}
	}
}

func TestAskFallsBackWhenDeepSeekExceedsTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(100 * time.Millisecond) }))
	defer server.Close()
	svc := NewChatService(fakeRestaurantLookup{}, "test-key", "test-model", server.URL, "disabled", "high", 10*time.Millisecond)
	result, err := svc.Ask(t.Context(), ChatInput{Message: "推荐静安寺附近日料"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Answer, "樱町寿司") {
		t.Fatalf("expected deterministic local answer, got %q", result.Answer)
	}
	if len(result.Notices) < 2 || !strings.Contains(strings.Join(result.Notices, " "), "AI 服务暂不可用") {
		t.Fatalf("missing timeout fallback notice: %#v", result.Notices)
	}
}

func TestAskFallbackRoutesChineseRecommendationToCuisineSearch(t *testing.T) {
	lookup := &routingRestaurantLookup{}
	svc := NewChatService(lookup, "", "test-model", "https://api.deepseek.com/beta", "disabled", "high", time.Second)

	result, err := svc.Ask(t.Context(), ChatInput{Message: "推荐几家静安寺附近日料"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Recommendations) != 5 || len(result.Evidence) != 5 {
		t.Fatalf("recommendations=%d evidence=%d, want 5 each", len(result.Recommendations), len(result.Evidence))
	}
	if len(lookup.listInputs) != 1 || lookup.listInputs[0].Query != "" || lookup.listInputs[0].Cuisine != "日料" {
		t.Fatalf("unexpected recommendation search input: %#v", lookup.listInputs)
	}
	if len(lookup.findQueries) != 0 {
		t.Fatalf("recommendation should not use restaurant-name matching: %#v", lookup.findQueries)
	}
}

func TestPluralRecommendationIsNeverClassifiedAsSingleRestaurantOpinion(t *testing.T) {
	question := "推荐几家静安寺附近好吃的日料"
	if asksRestaurantOpinion(question) {
		t.Fatalf("plural recommendation was routed to single-restaurant matching: %q", question)
	}

	lookup := &routingRestaurantLookup{}
	svc := NewChatService(lookup, "", "test-model", "https://api.deepseek.com/beta", "disabled", "high", time.Second)
	result, err := svc.Ask(t.Context(), ChatInput{Message: question})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Recommendations) != 5 || len(result.Evidence) != 5 {
		t.Fatalf("recommendations=%d evidence=%d, want 5 each", len(result.Recommendations), len(result.Evidence))
	}
	if len(lookup.findQueries) != 0 {
		t.Fatalf("plural recommendation must not call FindForQuestion: %#v", lookup.findQueries)
	}
	if len(lookup.listInputs) != 1 || lookup.listInputs[0].Query != "" || lookup.listInputs[0].Cuisine != "日料" {
		t.Fatalf("unexpected recommendation search input: %#v", lookup.listInputs)
	}
}

func TestAskFallbackReturnsEvidenceForKnownRestaurantAndNoneForUnknownRestaurant(t *testing.T) {
	tests := []struct {
		name                string
		message             string
		wantRecommendations int
		wantEvidence        int
	}{
		{name: "known restaurant", message: "樱町寿司好吃吗", wantRecommendations: 1, wantEvidence: 1},
		{name: "unknown restaurant", message: "不存在的店好吃吗", wantRecommendations: 0, wantEvidence: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookup := &routingRestaurantLookup{}
			svc := NewChatService(lookup, "", "test-model", "https://api.deepseek.com/beta", "disabled", "high", time.Second)

			result, err := svc.Ask(t.Context(), ChatInput{Message: tt.message})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Recommendations) != tt.wantRecommendations || len(result.Evidence) != tt.wantEvidence {
				t.Fatalf("recommendations=%d evidence=%d, want %d and %d", len(result.Recommendations), len(result.Evidence), tt.wantRecommendations, tt.wantEvidence)
			}
			if len(lookup.findQueries) != 1 {
				t.Fatalf("opinion question should use exactly one restaurant-name match: %#v", lookup.findQueries)
			}
			if len(lookup.listInputs) != 0 {
				t.Fatalf("opinion question should not use recommendation search: %#v", lookup.listInputs)
			}
		})
	}
}
