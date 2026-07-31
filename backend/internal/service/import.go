package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"shanghai-food-agent/backend/internal/model"
	"shanghai-food-agent/backend/internal/repository"
)

type ImportService struct{ repo *repository.Repository }

func NewImportService(repo *repository.Repository) *ImportService { return &ImportService{repo: repo} }

type BundleImportInput struct {
	VersionCode, DisplayName               string
	RestaurantsFilename, SummariesFilename string
	RestaurantsReader, SummariesReader     io.Reader
	AdminID                                uint
	// SourceType is reserved for trusted internal importers. The administrator CSV
	// endpoint deliberately leaves it empty, which defaults to demo data.
	SourceType model.DataSourceType
}
type ImportJobView struct {
	ID                        string     `json:"id"`
	Status                    string     `json:"status"`
	VersionID                 *uint      `json:"version_id"`
	RestaurantRowsTotal       int        `json:"restaurant_rows_total"`
	RestaurantRowsImported    int        `json:"restaurant_rows_imported"`
	ReviewSummaryRowsTotal    int        `json:"review_summary_rows_total"`
	ReviewSummaryRowsImported int        `json:"review_summary_rows_imported"`
	ErrorCount                int        `json:"error_count"`
	CompletedAt               *time.Time `json:"completed_at"`
}
type importFailure struct {
	File    string
	Line    int
	Message string
}

func (s *ImportService) ImportBundle(ctx context.Context, input BundleImportInput) (*model.ImportJob, VersionView, error) {
	job := &model.ImportJob{ID: uuid.NewString(), Type: "bundle", Filename: input.RestaurantsFilename + "," + input.SummariesFilename, Status: "processing", CreatedByID: input.AdminID}
	if err := s.repo.CreateImportJob(ctx, job); err != nil {
		return nil, VersionView{}, err
	}
	defer func() {
		now := time.Now()
		job.CompletedAt = &now
		_ = s.repo.UpdateImportJob(context.Background(), job)
		_ = s.repo.CreateAudit(context.Background(), &model.AdminAuditLog{AdminID: input.AdminID, Action: "import_csv_bundle", Target: job.ID, Detail: fmt.Sprintf("version_code=%s,status=%s", input.VersionCode, job.Status)})
	}()
	if strings.TrimSpace(input.VersionCode) == "" || strings.TrimSpace(input.DisplayName) == "" {
		job.Status = "failed"
		job.ErrorReport = errorCSV([]importFailure{{File: "form", Line: 1, Message: "version_code 与 display_name 不能为空"}})
		return job, VersionView{}, fmt.Errorf("导入参数不合法")
	}
	restaurants, restaurantFailures := parseRestaurants(input.RestaurantsReader)
	summaries, summaryFailures := parseSummaries(input.SummariesReader)
	job.RestaurantRowsTotal = len(restaurants) + len(restaurantFailures)
	job.ReviewSummaryRowsTotal = len(summaries) + len(summaryFailures)
	job.TotalRows = job.RestaurantRowsTotal + job.ReviewSummaryRowsTotal
	failures := append(restaurantFailures, summaryFailures...)
	if len(failures) > 0 {
		job.Status = "failed"
		job.FailedRows = len(failures)
		job.ErrorReport = errorCSV(failures)
		return job, VersionView{}, fmt.Errorf("CSV 校验失败")
	}
	version, err := newImportedDataVersion(input)
	if err != nil {
		job.Status = "failed"
		job.ErrorReport = errorCSV([]importFailure{{File: "form", Line: 1, Message: err.Error()}})
		return job, VersionView{}, err
	}
	err = s.repo.Transaction(func(tx *repository.Repository) error {
		if _, err := tx.VersionByLabel(ctx, version.Label); err == nil {
			return fmt.Errorf("version_code 已存在")
		}
		if err := tx.CreateVersion(ctx, version); err != nil {
			return err
		}
		for index := range restaurants {
			restaurants[index].DataVersionID = version.ID
		}
		if err := tx.CreateRestaurants(ctx, restaurants); err != nil {
			return err
		}
		byName := make(map[string]uint, len(restaurants))
		for _, restaurant := range restaurants {
			byName[restaurant.Name] = restaurant.ID
		}
		topics := make([]model.ReviewSummary, 0, len(summaries))
		seen := make(map[string]struct{}, len(summaries))
		for _, summary := range summaries {
			restaurantID, ok := byName[summary.RestaurantName]
			if !ok {
				return fmt.Errorf("评论主题引用了不存在的门店：%s", summary.RestaurantName)
			}
			key := fmt.Sprintf("%d:%s", restaurantID, summary.Topic)
			if _, duplicated := seen[key]; duplicated {
				return fmt.Errorf("门店 %s 的主题 %s 重复", summary.RestaurantName, summary.Topic)
			}
			seen[key] = struct{}{}
			topics = append(topics, model.ReviewSummary{RestaurantID: restaurantID, Sentiment: summary.Sentiment, Topic: summary.Topic, Count: summary.Count, Summary: summary.Summary})
		}
		if err := tx.CreateSummaries(ctx, topics); err != nil {
			return err
		}
		return tx.ActivateVersion(ctx, version.ID)
	})
	if err != nil {
		job.Status = "failed"
		job.FailedRows = job.TotalRows
		job.ErrorReport = errorCSV([]importFailure{{File: "bundle", Line: 1, Message: err.Error()}})
		return job, VersionView{}, err
	}
	job.DataVersionID = &version.ID
	job.Status = "completed"
	job.SuccessRows = job.TotalRows
	job.RestaurantRowsImported = len(restaurants)
	job.ReviewSummaryRowsImported = len(summaries)
	return job, VersionView{ID: version.ID, VersionCode: version.Label, DisplayName: version.DisplayName, UpdatedAt: version.ImportedAt, IsDemo: version.IsDemo, Status: "active", RestaurantCount: int64(len(restaurants)), ReviewSummaryCount: int64(len(summaries))}, nil
}

func newImportedDataVersion(input BundleImportInput) (*model.DataVersion, error) {
	sourceType := input.SourceType
	if sourceType == "" {
		sourceType = model.DataSourceTypeDemo
	}
	if sourceType != model.DataSourceTypeDemo && sourceType != model.DataSourceTypeAuthorized {
		return nil, fmt.Errorf("unsupported data source type: %q", sourceType)
	}
	return &model.DataVersion{
		Label:       strings.TrimSpace(input.VersionCode),
		DisplayName: strings.TrimSpace(input.DisplayName),
		Source:      "管理员双 CSV 导入",
		SourceType:  sourceType,
		IsDemo:      sourceType == model.DataSourceTypeDemo,
		ImportedAt:  time.Now(),
	}, nil
}

type summaryCSV struct {
	RestaurantName, Sentiment, Topic, Summary string
	Count                                     int
}

func parseRestaurants(reader io.Reader) ([]model.Restaurant, []importFailure) {
	records, failures := readCSV(reader, "restaurants_file", []string{"name", "aliases", "cuisine", "address", "latitude", "longitude", "avg_price", "rating", "review_count"})
	if len(failures) > 0 {
		return nil, failures
	}
	rows, seen := make([]model.Restaurant, 0, len(records)), map[string]struct{}{}
	for index, row := range records {
		line := index + 2
		lat, e1 := strconv.ParseFloat(row[4], 64)
		lon, e2 := strconv.ParseFloat(row[5], 64)
		price, e3 := strconv.Atoi(row[6])
		rating, e4 := strconv.ParseFloat(row[7], 64)
		reviewCount, e5 := strconv.Atoi(row[8])
		name, cuisine, address := strings.TrimSpace(row[0]), strings.TrimSpace(row[2]), strings.TrimSpace(row[3])
		if name == "" || cuisine == "" || address == "" {
			failures = append(failures, importFailure{"restaurants_file", line, "门店名称、菜系和地址不能为空"})
			continue
		}
		if _, ok := seen[name]; ok {
			failures = append(failures, importFailure{"restaurants_file", line, "同一 CSV 中门店名称重复"})
			continue
		}
		seen[name] = struct{}{}
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || lat < 30 || lat > 32 || lon < 120 || lon > 122 || price < 0 || rating < 0 || rating > 5 || reviewCount < 0 {
			failures = append(failures, importFailure{"restaurants_file", line, "坐标、评分、人均或评论数不合法"})
			continue
		}
		rows = append(rows, model.Restaurant{Name: name, Aliases: strings.TrimSpace(row[1]), Cuisine: cuisine, Address: address, Latitude: lat, Longitude: lon, PricePerPerson: price, Rating: rating, ReviewCount: reviewCount})
	}
	return rows, failures
}

func parseSummaries(reader io.Reader) ([]summaryCSV, []importFailure) {
	records, failures := readCSV(reader, "review_summaries_file", []string{"restaurant_name", "sentiment", "topic", "mention_count", "summary"})
	if len(failures) > 0 {
		return nil, failures
	}
	rows := make([]summaryCSV, 0, len(records))
	for index, row := range records {
		line := index + 2
		count, err := strconv.Atoi(row[3])
		restaurantName, sentiment, topic, summary := strings.TrimSpace(row[0]), strings.TrimSpace(row[1]), strings.TrimSpace(row[2]), strings.TrimSpace(row[4])
		if restaurantName == "" || topic == "" || summary == "" || err != nil || count < 1 {
			failures = append(failures, importFailure{"review_summaries_file", line, "门店、主题、摘要不能为空且提及数必须为正数"})
			continue
		}
		if err := repository.ValidateSentiment(sentiment); err != nil {
			failures = append(failures, importFailure{"review_summaries_file", line, err.Error()})
			continue
		}
		rows = append(rows, summaryCSV{RestaurantName: restaurantName, Sentiment: sentiment, Topic: topic, Count: count, Summary: summary})
	}
	return rows, failures
}

func readCSV(reader io.Reader, file string, header []string) ([][]string, []importFailure) {
	if reader == nil {
		return nil, []importFailure{{File: file, Line: 1, Message: "缺少文件"}}
	}
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1
	actual, err := csvReader.Read()
	if err != nil {
		return nil, []importFailure{{File: file, Line: 1, Message: "无法读取 CSV 标题行"}}
	}
	if strings.Join(actual, "|") != strings.Join(header, "|") {
		return nil, []importFailure{{File: file, Line: 1, Message: "CSV 标题行不符合契约"}}
	}
	rows := [][]string{}
	for line := 2; ; line++ {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return rows, []importFailure{{File: file, Line: line, Message: "CSV 行格式错误"}}
		}
		if len(row) != len(header) {
			return rows, []importFailure{{File: file, Line: line, Message: "CSV 列数不正确"}}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func errorCSV(failures []importFailure) string {
	var b strings.Builder
	writer := csv.NewWriter(&b)
	_ = writer.Write([]string{"file", "line", "error"})
	for _, failure := range failures {
		_ = writer.Write([]string{failure.File, strconv.Itoa(failure.Line), failure.Message})
	}
	writer.Flush()
	return b.String()
}
func (s *ImportService) Get(ctx context.Context, id string) (*model.ImportJob, error) {
	return s.repo.GetImportJob(ctx, id)
}
func ImportJobViewFrom(job *model.ImportJob) ImportJobView {
	return ImportJobView{ID: job.ID, Status: job.Status, VersionID: job.DataVersionID, RestaurantRowsTotal: job.RestaurantRowsTotal, RestaurantRowsImported: job.RestaurantRowsImported, ReviewSummaryRowsTotal: job.ReviewSummaryRowsTotal, ReviewSummaryRowsImported: job.ReviewSummaryRowsImported, ErrorCount: job.FailedRows, CompletedAt: job.CompletedAt}
}
func (s *ImportService) SeedDemo(ctx context.Context, dir string, adminID uint) error {
	if _, err := s.repo.VersionByLabel(ctx, "jingan-demo-v1"); err == nil {
		return nil
	}
	restaurants, err := os.Open(filepath.Join(dir, "restaurants.csv"))
	if err != nil {
		return err
	}
	defer restaurants.Close()
	summaries, err := os.Open(filepath.Join(dir, "review_summaries.csv"))
	if err != nil {
		return err
	}
	defer summaries.Close()
	_, _, err = s.ImportBundle(ctx, BundleImportInput{VersionCode: "jingan-demo-v1", DisplayName: "静安寺演示数据 V1", RestaurantsFilename: "restaurants.csv", SummariesFilename: "review_summaries.csv", RestaurantsReader: restaurants, SummariesReader: summaries, AdminID: adminID})
	return err
}
