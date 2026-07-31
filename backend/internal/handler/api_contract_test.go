package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"shanghai-food-agent/backend/internal/middleware"
	"shanghai-food-agent/backend/internal/model"
	"shanghai-food-agent/backend/internal/service"
)

type contractChat struct{}

func (contractChat) Ask(_ context.Context, input service.ChatInput) (service.ChatResult, error) {
	if len(input.History) > 12 || input.LocationHint == nil {
		return service.ChatResult{}, errors.New("input contract was not bound")
	}
	return service.ChatResult{Answer: "契约回答", Recommendations: []service.RestaurantView{{ID: 1, Name: "樱町寿司", Cuisine: "日料", Address: "静安区", DistanceM: 300, AvgPrice: 200, Rating: 4.6, ReviewCount: 20, Highlights: []string{"食材新鲜"}, Cautions: []string{}}}, Evidence: []service.EvidenceView{{RestaurantID: 1, RestaurantName: "樱町寿司", PositiveTopics: []service.TopicView{{Topic: "食材新鲜", MentionCount: 8, Summary: "测试摘要"}}, NegativeTopics: []service.TopicView{}, NeutralTopics: []service.TopicView{}}}, DataVersion: service.VersionView{ID: 1, VersionCode: "contract", DisplayName: "契约测试", Status: "active"}, Notices: []string{}, UsedFallback: true}, nil
}

type contractRestaurants struct{}

func (contractRestaurants) List(context.Context, service.SearchInput) ([]service.RestaurantView, service.VersionView, error) {
	return []service.RestaurantView{}, service.VersionView{}, nil
}
func (contractRestaurants) Get(context.Context, uint) (service.RestaurantDetailView, service.VersionView, error) {
	return service.RestaurantDetailView{}, service.VersionView{}, nil
}
func (contractRestaurants) ListVersions(context.Context, string, int) ([]service.VersionView, int, error) {
	return []service.VersionView{{ID: 7, VersionCode: "contract-v1", DisplayName: "契约导入", Status: "active"}}, 1, nil
}
func (contractRestaurants) ListVersionRestaurants(_ context.Context, id uint, _ string, _, _ int) ([]service.RestaurantDetailView, int64, service.VersionView, error) {
	return []service.RestaurantDetailView{{RestaurantView: service.RestaurantView{ID: 1, Name: "契约寿司", Highlights: []string{}, Cautions: []string{}}, PositiveTopics: []service.TopicView{}, NegativeTopics: []service.TopicView{}, NeutralTopics: []service.TopicView{}}}, 1, service.VersionView{ID: id, VersionCode: "contract-v1", DisplayName: "契约导入", Status: "active"}, nil
}

type contractAuth struct{ secret string }

func (a contractAuth) Login(_ context.Context, username, password string) (string, time.Time, error) {
	if username != "admin" || password != "contract-password" {
		return "", time.Time{}, errors.New("invalid")
	}
	token, err := middleware.SignToken(1, username, "admin", a.secret)
	return token, time.Now().Add(time.Hour), err
}

type contractImports struct{ jobs map[string]*model.ImportJob }

func (i *contractImports) ImportBundle(_ context.Context, input service.BundleImportInput) (*model.ImportJob, service.VersionView, error) {
	if input.VersionCode == "" || input.RestaurantsReader == nil || input.SummariesReader == nil {
		return nil, service.VersionView{}, errors.New("missing files")
	}
	if input.VersionCode == "invalid-csv" {
		job := &model.ImportJob{ID: "invalid-csv-job", Status: "failed", FailedRows: 2, ErrorReport: "file,line,error\nrestaurants_file,2,CSV 业务校验失败\n"}
		i.jobs[job.ID] = job
		return job, service.VersionView{}, errors.New("csv validation failed")
	}
	job := &model.ImportJob{ID: uuid.NewString(), Status: "completed", RestaurantRowsTotal: 1, RestaurantRowsImported: 1, ReviewSummaryRowsTotal: 1, ReviewSummaryRowsImported: 1}
	versionID := uint(7)
	job.DataVersionID = &versionID
	i.jobs[job.ID] = job
	return job, service.VersionView{ID: versionID, VersionCode: input.VersionCode, DisplayName: input.DisplayName, Status: "active"}, nil
}
func (i *contractImports) Get(_ context.Context, id string) (*model.ImportJob, error) {
	job, ok := i.jobs[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return job, nil
}

type contractTestApp struct {
	router  *gin.Engine
	token   string
	imports *contractImports
}

func newContractTestApp(t *testing.T) contractTestApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
	secret := "contract-secret"
	imports := &contractImports{jobs: map[string]*model.ImportJob{}}
	router := gin.New()
	New(contractChat{}, contractRestaurants{}, contractAuth{secret}, imports).Register(router, secret)
	token, _, err := contractAuth{secret}.Login(context.Background(), "admin", "contract-password")
	if err != nil {
		t.Fatal(err)
	}
	return contractTestApp{router, token, imports}
}
func decodeData(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	return envelope.Data
}
func authorized(req *http.Request, token string) { req.Header.Set("Authorization", "Bearer "+token) }

func TestChatResponseContract(t *testing.T) {
	app := newContractTestApp(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/chat/messages", strings.NewReader(`{"message":"推荐几家静安寺附近日料","history":[],"location_hint":{"latitude":31.224361,"longitude":121.445344,"label":"静安寺"}}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	data := decodeData(t, recorder)
	evidence := data["evidence"].([]any)
	item := evidence[0].(map[string]any)
	if _, ok := item["restaurant_id"]; !ok {
		t.Fatalf("wrong evidence shape: %#v", item)
	}
	recommendation := data["recommendations"].([]any)[0].(map[string]any)
	for _, key := range []string{"distance_m", "avg_price", "highlights", "cautions"} {
		if _, ok := recommendation[key]; !ok {
			t.Fatalf("missing %s: %#v", key, recommendation)
		}
	}
}

func TestLoginContract(t *testing.T) {
	app := newContractTestApp(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/login", strings.NewReader(`{"username":"admin","password":"contract-password"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	data := decodeData(t, recorder)
	for _, key := range []string{"access_token", "token_type", "expires_in", "admin"} {
		if _, ok := data[key]; !ok {
			t.Fatalf("missing %s: %#v", key, data)
		}
	}
}

func TestDoubleCSVImportValidationAndVersionRestaurantRoute(t *testing.T) {
	app := newContractTestApp(t)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("version_code", "contract-v1")
	_ = writer.WriteField("display_name", "契约导入")
	restaurants, _ := writer.CreateFormFile("restaurants_file", "restaurants.csv")
	_, _ = restaurants.Write([]byte("name,aliases,cuisine,address,latitude,longitude,avg_price,rating,review_count\n契约寿司,,日料,静安区,31.2245,121.4455,200,4.6,20\n"))
	summaries, _ := writer.CreateFormFile("review_summaries_file", "summaries.csv")
	_, _ = summaries.Write([]byte("restaurant_name,sentiment,topic,mention_count,summary\n契约寿司,positive,食材,12,食材新鲜\n"))
	_ = writer.Close()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/imports", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	authorized(request, app.token)
	recorder := httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	data := decodeData(t, recorder)
	version := data["data_version"].(map[string]any)
	route := "/api/v1/admin/data-versions/" + strconv.Itoa(int(version["id"].(float64))) + "/restaurants?limit=20&offset=0"
	request = httptest.NewRequest(http.MethodGet, route, nil)
	authorized(request, app.token)
	recorder = httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("history status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	history := decodeData(t, recorder)
	if _, ok := history["items"]; !ok {
		t.Fatalf("missing history items: %#v", history)
	}
	if _, ok := history["data_version"]; !ok {
		t.Fatalf("missing data version: %#v", history)
	}
	failed := &model.ImportJob{ID: "failed-contract", Status: "failed", ErrorReport: "file,line,error\nrestaurants_file,1,CSV 标题行不符合契约\n"}
	app.imports.jobs[failed.ID] = failed
	request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/imports/"+failed.ID+"/errors", nil)
	authorized(request, app.token)
	recorder = httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "CSV") {
		t.Fatalf("error report status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var incomplete bytes.Buffer
	incompleteWriter := multipart.NewWriter(&incomplete)
	_ = incompleteWriter.WriteField("version_code", "invalid-v1")
	_ = incompleteWriter.WriteField("display_name", "缺少文件")
	_ = incompleteWriter.Close()
	request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/imports", &incomplete)
	request.Header.Set("Content-Type", incompleteWriter.FormDataContentType())
	authorized(request, app.token)
	recorder = httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected double CSV validation status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var invalid bytes.Buffer
	invalidWriter := multipart.NewWriter(&invalid)
	_ = invalidWriter.WriteField("version_code", "invalid-csv")
	_ = invalidWriter.WriteField("display_name", "业务校验失败")
	invalidRestaurants, _ := invalidWriter.CreateFormFile("restaurants_file", "restaurants.csv")
	_, _ = invalidRestaurants.Write([]byte("name,aliases,cuisine,address,latitude,longitude,avg_price,rating,review_count\n"))
	invalidSummaries, _ := invalidWriter.CreateFormFile("review_summaries_file", "summaries.csv")
	_, _ = invalidSummaries.Write([]byte("restaurant_name,sentiment,topic,mention_count,summary\n"))
	_ = invalidWriter.Close()
	request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/imports", &invalid)
	request.Header.Set("Content-Type", invalidWriter.FormDataContentType())
	authorized(request, app.token)
	recorder = httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected failed import status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var failure struct {
		Error struct {
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &failure); err != nil {
		t.Fatal(err)
	}
	importID, ok := failure.Error.Details["import_id"].(string)
	if !ok || importID != "invalid-csv-job" {
		t.Fatalf("missing import_id in failure: %#v", failure)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/imports/"+importID+"/errors", nil)
	authorized(request, app.token)
	recorder = httptest.NewRecorder()
	app.router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "CSV") {
		t.Fatalf("failed import error report status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
