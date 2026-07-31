package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"shanghai-food-agent/backend/internal/model"
	"shanghai-food-agent/backend/internal/repository"
)

const (
	JingAnTempleLatitude  = 31.224361
	JingAnTempleLongitude = 121.445344
	DefaultRadiusMeters   = 2000.0
)

type RestaurantService struct{ repo *repository.Repository }

func NewRestaurantService(repo *repository.Repository) *RestaurantService {
	return &RestaurantService{repo: repo}
}

type SearchInput struct {
	Query, Cuisine                    string
	Latitude, Longitude, RadiusMeters float64
	Limit                             int
}

type RestaurantView struct {
	ID          uint     `json:"id"`
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases"`
	Cuisine     string   `json:"cuisine"`
	Address     string   `json:"address"`
	DistanceM   int      `json:"distance_m"`
	AvgPrice    int      `json:"avg_price"`
	Rating      float64  `json:"rating"`
	ReviewCount int      `json:"review_count"`
	Highlights  []string `json:"highlights"`
	Cautions    []string `json:"cautions"`
}

type TopicView struct {
	Topic        string `json:"topic"`
	MentionCount int    `json:"mention_count"`
	Summary      string `json:"summary"`
}

type EvidenceView struct {
	RestaurantID   uint        `json:"restaurant_id"`
	RestaurantName string      `json:"restaurant_name"`
	PositiveTopics []TopicView `json:"positive_topics"`
	NegativeTopics []TopicView `json:"negative_topics"`
	NeutralTopics  []TopicView `json:"neutral_topics"`
}

type RestaurantDetailView struct {
	RestaurantView
	Description    string      `json:"description"`
	PositiveTopics []TopicView `json:"positive_topics"`
	NegativeTopics []TopicView `json:"negative_topics"`
	NeutralTopics  []TopicView `json:"neutral_topics"`
}

type VersionView struct {
	ID                 uint      `json:"id"`
	VersionCode        string    `json:"version_code"`
	DisplayName        string    `json:"display_name"`
	UpdatedAt          time.Time `json:"updated_at"`
	IsDemo             bool      `json:"is_demo"`
	Status             string    `json:"status"`
	RestaurantCount    int64     `json:"restaurant_count,omitempty"`
	ReviewSummaryCount int64     `json:"review_summary_count,omitempty"`
}

func (s *RestaurantService) CurrentVersion(ctx context.Context) (VersionView, error) {
	v, err := s.repo.CurrentVersion(ctx)
	if err != nil {
		return VersionView{}, err
	}
	return s.versionView(ctx, *v)
}

func (s *RestaurantService) ListVersions(ctx context.Context, status string, limit int) ([]VersionView, int, error) {
	versions, err := s.repo.ListVersions(ctx)
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]model.DataVersion, 0, len(versions))
	for _, version := range versions {
		derived := "archived"
		if version.IsCurrent {
			derived = "active"
		}
		if status == "" || status == "all" || status == derived {
			filtered = append(filtered, version)
		}
	}
	total := len(filtered)
	if limit > 0 && len(filtered) > limit {
		filtered = filtered[:limit]
	}
	result := make([]VersionView, 0, len(filtered))
	for _, version := range filtered {
		view, err := s.versionView(ctx, version)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, view)
	}
	return result, total, nil
}

func (s *RestaurantService) List(ctx context.Context, input SearchInput) ([]RestaurantView, VersionView, error) {
	version, err := s.CurrentVersion(ctx)
	if err != nil {
		return nil, VersionView{}, err
	}
	rows, err := s.repo.ListCurrentRestaurants(ctx)
	if err != nil {
		return nil, VersionView{}, err
	}
	return rankRestaurants(rows, input), version, nil
}

func (s *RestaurantService) Get(ctx context.Context, id uint) (RestaurantDetailView, VersionView, error) {
	row, err := s.repo.FindRestaurant(ctx, id)
	if err != nil {
		return RestaurantDetailView{}, VersionView{}, err
	}
	version, err := s.CurrentVersion(ctx)
	if err != nil {
		return RestaurantDetailView{}, VersionView{}, err
	}
	return detailView(*row, 0), version, nil
}

func (s *RestaurantService) ListVersionRestaurants(ctx context.Context, versionID uint, query string, limit, offset int) ([]RestaurantDetailView, int64, VersionView, error) {
	version, err := s.repo.GetVersion(ctx, versionID)
	if err != nil {
		return nil, 0, VersionView{}, err
	}
	rows, total, err := s.repo.ListVersionRestaurants(ctx, versionID, query, limit, offset)
	if err != nil {
		return nil, 0, VersionView{}, err
	}
	items := make([]RestaurantDetailView, 0, len(rows))
	for _, row := range rows {
		items = append(items, detailView(row, 0))
	}
	view, err := s.versionView(ctx, *version)
	return items, total, view, err
}

func (s *RestaurantService) FindForQuestion(ctx context.Context, question string) ([]RestaurantView, VersionView, error) {
	// 单店问答先在当前版本的候选门店中匹配名称/别名。不要把自然语言问题
	// 作为搜索条件，否则“好吃吗”等意图词会被下游文本过滤误当成门店关键词。
	rows, version, err := s.List(ctx, SearchInput{Latitude: JingAnTempleLatitude, Longitude: JingAnTempleLongitude, RadiusMeters: DefaultRadiusMeters, Limit: 50})
	if err != nil {
		return nil, VersionView{}, err
	}
	type scored struct {
		view  RestaurantView
		score int
	}
	matches := []scored{}
	for _, row := range rows {
		if score := repository.SearchStringMatches(question, row.Name, strings.Join(row.Aliases, "|")); score > 0 {
			matches = append(matches, scored{row, score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	result := make([]RestaurantView, 0, len(matches))
	for _, match := range matches {
		result = append(result, match.view)
	}
	return result, version, nil
}

func (s *RestaurantService) EvidenceByIDs(ctx context.Context, ids []uint) ([]EvidenceView, error) {
	result := make([]EvidenceView, 0, len(ids))
	for _, id := range ids {
		detail, _, err := s.Get(ctx, id)
		if err != nil {
			if repository.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		result = append(result, EvidenceView{RestaurantID: detail.ID, RestaurantName: detail.Name, PositiveTopics: detail.PositiveTopics, NegativeTopics: detail.NegativeTopics, NeutralTopics: detail.NeutralTopics})
	}
	return result, nil
}

func (s *RestaurantService) versionView(ctx context.Context, version model.DataVersion) (VersionView, error) {
	restaurantCount, err := s.repo.CountRestaurants(ctx, version.ID)
	if err != nil {
		return VersionView{}, err
	}
	summaryCount, err := s.repo.CountReviewSummaries(ctx, version.ID)
	if err != nil {
		return VersionView{}, err
	}
	status := "archived"
	if version.IsCurrent {
		status = "active"
	}
	display := version.DisplayName
	if display == "" {
		display = version.Label
	}
	return VersionView{ID: version.ID, VersionCode: version.Label, DisplayName: display, UpdatedAt: version.ImportedAt, IsDemo: isDemoDataVersion(version), Status: status, RestaurantCount: restaurantCount, ReviewSummaryCount: summaryCount}, nil
}

// isDemoDataVersion keeps legacy rows (created before source_type existed) on
// the MVP's safe default. Authorized datasets must opt in explicitly.
func isDemoDataVersion(version model.DataVersion) bool {
	return version.SourceType != model.DataSourceTypeAuthorized
}

func rankRestaurants(rows []model.Restaurant, input SearchInput) []RestaurantView {
	if input.Limit <= 0 || input.Limit > 50 {
		input.Limit = 5
	}
	if input.RadiusMeters <= 0 || input.RadiusMeters > DefaultRadiusMeters {
		input.RadiusMeters = DefaultRadiusMeters
	}
	if input.Latitude == 0 {
		input.Latitude = JingAnTempleLatitude
	}
	if input.Longitude == 0 {
		input.Longitude = JingAnTempleLongitude
	}
	type candidate struct {
		row             model.Restaurant
		distance, score float64
	}
	candidates := make([]candidate, 0, len(rows))
	cuisine := canonicalCuisine(input.Cuisine)
	if cuisine == "" {
		cuisine = canonicalCuisine(input.Query)
	}
	for _, row := range rows {
		distance := HaversineMeters(input.Latitude, input.Longitude, row.Latitude, row.Longitude)
		if distance > input.RadiusMeters || (cuisine != "" && !strings.Contains(strings.ToLower(row.Cuisine), cuisine)) {
			continue
		}
		score := row.Rating*100 + math.Min(float64(row.ReviewCount), 1000)*0.05 - distance/100
		if cuisine != "" {
			score += 500
		}
		candidates = append(candidates, candidate{row, distance, score})
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })
	result := make([]RestaurantView, 0, min(input.Limit, len(candidates)))
	for _, candidate := range candidates[:min(input.Limit, len(candidates))] {
		result = append(result, restaurantView(candidate.row, int(math.Round(candidate.distance))))
	}
	return result
}

func HaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earth = 6371000.0
	rad := math.Pi / 180
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earth * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func canonicalCuisine(value string) string {
	v := strings.ToLower(value)
	switch {
	case strings.Contains(v, "日料") || strings.Contains(v, "日本") || strings.Contains(v, "寿司") || strings.Contains(v, "烧鸟"):
		return "日料"
	case strings.Contains(v, "火锅"):
		return "火锅"
	case strings.Contains(v, "咖啡"):
		return "咖啡"
	case strings.Contains(v, "本帮") || strings.Contains(v, "上海菜"):
		return "本帮菜"
	case strings.Contains(v, "西餐") || strings.Contains(v, "意大利"):
		return "西餐"
	}
	return strings.TrimSpace(value)
}

func restaurantView(row model.Restaurant, distance int) RestaurantView {
	positive, negative, _ := topicGroups(row.ReviewSummaries)
	return RestaurantView{ID: row.ID, Name: row.Name, Aliases: splitAliases(row.Aliases), Cuisine: row.Cuisine, Address: row.Address, DistanceM: distance, AvgPrice: row.PricePerPerson, Rating: row.Rating, ReviewCount: row.ReviewCount, Highlights: topicNames(positive, 3), Cautions: topicNames(negative, 2)}
}

func detailView(row model.Restaurant, distance int) RestaurantDetailView {
	positive, negative, neutral := topicGroups(row.ReviewSummaries)
	description := row.Description
	if description == "" {
		description = fmt.Sprintf("%s，位于%s。", row.Cuisine, row.Address)
	}
	return RestaurantDetailView{RestaurantView: restaurantView(row, distance), Description: description, PositiveTopics: positive, NegativeTopics: negative, NeutralTopics: neutral}
}

func topicGroups(rows []model.ReviewSummary) ([]TopicView, []TopicView, []TopicView) {
	positive, negative, neutral := []TopicView{}, []TopicView{}, []TopicView{}
	for _, summary := range rows {
		topic := TopicView{Topic: summary.Topic, MentionCount: summary.Count, Summary: summary.Summary}
		switch summary.Sentiment {
		case "positive":
			positive = append(positive, topic)
		case "negative":
			negative = append(negative, topic)
		default:
			neutral = append(neutral, topic)
		}
	}
	order := func(items []TopicView) {
		sort.Slice(items, func(i, j int) bool { return items[i].MentionCount > items[j].MentionCount })
	}
	order(positive)
	order(negative)
	order(neutral)
	return positive, negative, neutral
}

func topicNames(items []TopicView, limit int) []string {
	out := make([]string, 0, min(limit, len(items)))
	for _, item := range items[:min(limit, len(items))] {
		out = append(out, item.Topic)
	}
	return out
}
func splitAliases(raw string) []string {
	if raw == "" {
		return []string{}
	}
	out := []string{}
	for _, item := range strings.Split(raw, "|") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
func describeTopics(topics []TopicView) string {
	parts := make([]string, 0, len(topics))
	for _, topic := range topics {
		parts = append(parts, fmt.Sprintf("%s（%d）", topic.Topic, topic.MentionCount))
	}
	return strings.Join(parts, "、")
}
