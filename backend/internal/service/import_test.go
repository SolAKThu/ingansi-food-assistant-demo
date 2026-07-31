package service

import (
	"os"
	"strings"
	"testing"

	"shanghai-food-agent/backend/internal/model"
)

func TestCSVImportDefaultsToDemoData(t *testing.T) {
	version, err := newImportedDataVersion(BundleImportInput{VersionCode: "csv-v1", DisplayName: "CSV 导入"})
	if err != nil {
		t.Fatal(err)
	}
	if version.SourceType != model.DataSourceTypeDemo || !version.IsDemo {
		t.Fatalf("source_type=%q is_demo=%t, want demo/true", version.SourceType, version.IsDemo)
	}
}

func TestAuthorizedImportCanBeExplicitlyMarked(t *testing.T) {
	version, err := newImportedDataVersion(BundleImportInput{VersionCode: "authorized-v1", DisplayName: "授权导入", SourceType: model.DataSourceTypeAuthorized})
	if err != nil {
		t.Fatal(err)
	}
	if version.SourceType != model.DataSourceTypeAuthorized || version.IsDemo {
		t.Fatalf("source_type=%q is_demo=%t, want authorized/false", version.SourceType, version.IsDemo)
	}
}

func TestVersionViewDemoMappingDefaultsLegacyRowsToDemo(t *testing.T) {
	if !isDemoDataVersion(model.DataVersion{}) {
		t.Fatal("legacy version without source_type must be treated as demo data")
	}
	if isDemoDataVersion(model.DataVersion{SourceType: model.DataSourceTypeAuthorized}) {
		t.Fatal("explicitly authorized version must not be treated as demo data")
	}
}

func TestParseRestaurantsRejectsInvalidCoordinates(t *testing.T) {
	csv := "name,aliases,cuisine,address,latitude,longitude,avg_price,rating,review_count\n测试店,,日料,静安区,10,121.44,100,4.5,30\n"
	rows, failures := parseRestaurants(strings.NewReader(csv))
	if len(rows) != 0 || len(failures) != 1 {
		t.Fatalf("rows=%d failures=%d", len(rows), len(failures))
	}
}

func TestParseSummariesValidatesSentiment(t *testing.T) {
	csv := "restaurant_name,sentiment,topic,mention_count,summary\n测试店,unknown,环境,12,环境好\n"
	rows, failures := parseSummaries(strings.NewReader(csv))
	if len(rows) != 0 || len(failures) != 1 {
		t.Fatalf("rows=%d failures=%d", len(rows), len(failures))
	}
}

func TestParseSummariesAcceptsTopicOnlyData(t *testing.T) {
	csv := "restaurant_name,sentiment,topic,mention_count,summary\n测试店,positive,环境,12,环境好\n"
	rows, failures := parseSummaries(strings.NewReader(csv))
	if len(failures) != 0 || len(rows) != 1 || rows[0].Count != 12 {
		t.Fatalf("unexpected result: %#v %#v", rows, failures)
	}
}

func TestDemoCSVsMatchTheImportContract(t *testing.T) {
	restaurants, err := os.Open("../../data/restaurants.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer restaurants.Close()
	restaurantRows, restaurantFailures := parseRestaurants(restaurants)
	if len(restaurantFailures) != 0 || len(restaurantRows) != 30 {
		t.Fatalf("restaurants rows=%d failures=%#v", len(restaurantRows), restaurantFailures)
	}
	summaries, err := os.Open("../../data/review_summaries.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer summaries.Close()
	summaryRows, summaryFailures := parseSummaries(summaries)
	if len(summaryFailures) != 0 || len(summaryRows) != 300 {
		t.Fatalf("summaries rows=%d failures=%#v", len(summaryRows), summaryFailures)
	}
}
