package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"shanghai-food-agent/backend/internal/middleware"
	"shanghai-food-agent/backend/internal/model"
	"shanghai-food-agent/backend/internal/repository"
	"shanghai-food-agent/backend/internal/response"
	"shanghai-food-agent/backend/internal/service"
)

type ChatAsker interface {
	Ask(context.Context, service.ChatInput) (service.ChatResult, error)
}
type RestaurantCatalog interface {
	List(context.Context, service.SearchInput) ([]service.RestaurantView, service.VersionView, error)
	Get(context.Context, uint) (service.RestaurantDetailView, service.VersionView, error)
	ListVersions(context.Context, string, int) ([]service.VersionView, int, error)
	ListVersionRestaurants(context.Context, uint, string, int, int) ([]service.RestaurantDetailView, int64, service.VersionView, error)
}
type Authenticator interface {
	Login(context.Context, string, string) (string, time.Time, error)
}
type ImportManager interface {
	ImportBundle(context.Context, service.BundleImportInput) (*model.ImportJob, service.VersionView, error)
	Get(context.Context, string) (*model.ImportJob, error)
}

type API struct {
	chat        ChatAsker
	restaurants RestaurantCatalog
	auth        Authenticator
	imports     ImportManager
	validate    *validator.Validate
	jwtSecret   string
}

func New(chat ChatAsker, restaurants RestaurantCatalog, auth Authenticator, imports ImportManager) *API {
	return &API{chat: chat, restaurants: restaurants, auth: auth, imports: imports, validate: validator.New()}
}

func (a *API) Register(router *gin.Engine, jwtSecret string) {
	a.jwtSecret = jwtSecret
	router.GET("/healthz", func(c *gin.Context) { response.OK(c, gin.H{"status": "ok"}) })
	v1 := router.Group("/api/v1")
	v1.POST("/chat/messages", a.chatMessage)
	v1.GET("/restaurants", a.listRestaurants)
	v1.GET("/restaurants/:id", a.getRestaurant)
	admin := v1.Group("/admin")
	admin.POST("/auth/login", a.login)
	admin.Use(middleware.JWT(jwtSecret))
	admin.GET("/data-versions", a.listVersions)
	admin.GET("/data-versions/:id/restaurants", a.listVersionRestaurants)
	admin.POST("/imports", a.importCSVBundle)
	admin.GET("/imports/:id", a.getImport)
	admin.GET("/imports/:id/errors", a.errorReport)
}

func (a *API) chatMessage(c *gin.Context) {
	var input service.ChatInput
	if !bindJSON(c, &input, a.validate) {
		return
	}
	result, err := a.chat.Ask(c.Request.Context(), input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.OK(c, result)
}

func (a *API) listRestaurants(c *gin.Context) {
	if len([]rune(c.Query("q"))) > 100 || len([]rune(c.Query("cuisine"))) > 40 {
		response.Error(c, http.StatusBadRequest, "validation_error", "q 或 cuisine 参数过长")
		return
	}
	limit, err := optionalInt(c, "limit", 5, 1, 50)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	radius, err := optionalFloatEither(c, "radius_m", "radius_meters", service.DefaultRadiusMeters, 1, service.DefaultRadiusMeters)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	lat, err := optionalFloatEither(c, "lat", "latitude", service.JingAnTempleLatitude, 30, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	lng, err := optionalFloatEither(c, "lng", "longitude", service.JingAnTempleLongitude, 120, 122)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	items, version, err := a.restaurants.List(c.Request.Context(), service.SearchInput{Query: c.Query("q"), Cuisine: c.Query("cuisine"), Latitude: lat, Longitude: lng, RadiusMeters: radius, Limit: limit})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.OK(c, gin.H{"items": items, "total": len(items), "data_version": version, "notices": []string{"数据为虚构/脱敏演示数据，非实时大众点评信息。"}})
}

type restaurantDetailResponse struct {
	service.RestaurantDetailView
	DataVersion service.VersionView `json:"data_version"`
	Notices     []string            `json:"notices"`
}

func (a *API) getRestaurant(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "门店 ID 必须为正整数")
		return
	}
	item, version, err := a.restaurants.Get(c.Request.Context(), id)
	if err != nil {
		if repository.IsNotFound(err) {
			response.Error(c, http.StatusNotFound, "not_found", "未找到当前数据版本中的门店")
			return
		}
		writeServiceError(c, err)
		return
	}
	response.OK(c, restaurantDetailResponse{RestaurantDetailView: item, DataVersion: version, Notices: []string{"数据为虚构/脱敏演示数据，非实时大众点评信息。"}})
}

type loginInput struct {
	Username string `json:"username" validate:"required,min=2,max=80"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

func (a *API) login(c *gin.Context) {
	var input loginInput
	if !bindJSON(c, &input, a.validate) {
		return
	}
	token, expires, err := a.auth.Login(c.Request.Context(), input.Username, input.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		return
	}
	claims, err := middleware.ParseToken(token, a.jwtSecret)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.OK(c, gin.H{"access_token": token, "token_type": "Bearer", "expires_in": int(time.Until(expires).Seconds()), "admin": gin.H{"id": claims.AdminID, "username": claims.Username, "role": claims.Role}})
}

func (a *API) listVersions(c *gin.Context) {
	limit, err := optionalInt(c, "limit", 20, 1, 100)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	status := c.Query("status")
	if status != "" && status != "all" && status != "active" && status != "archived" {
		response.Error(c, http.StatusBadRequest, "validation_error", "status 参数不合法")
		return
	}
	items, total, err := a.restaurants.ListVersions(c.Request.Context(), status, limit)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.OK(c, gin.H{"items": items, "total": total})
}

func (a *API) listVersionRestaurants(c *gin.Context) {
	versionID, err := parseID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "数据版本 ID 必须为正整数")
		return
	}
	if len([]rune(c.Query("q"))) > 100 {
		response.Error(c, http.StatusBadRequest, "validation_error", "q 参数过长")
		return
	}
	limit, err := optionalInt(c, "limit", 20, 1, 100)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	offset, err := optionalInt(c, "offset", 0, 0, 100000)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	items, total, version, err := a.restaurants.ListVersionRestaurants(c.Request.Context(), versionID, c.Query("q"), limit, offset)
	if err != nil {
		if repository.IsNotFound(err) {
			response.Error(c, http.StatusNotFound, "not_found", "未找到数据版本")
			return
		}
		writeServiceError(c, err)
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "data_version": version})
}

func (a *API) importCSVBundle(c *gin.Context) {
	const maxUpload = 10 << 20
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
	if err := c.Request.ParseMultipartForm(maxUpload); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "CSV 文件总大小不得超过 10MB")
		return
	}
	versionCode, displayName := strings.TrimSpace(c.PostForm("version_code")), strings.TrimSpace(c.PostForm("display_name"))
	if versionCode == "" || len([]rune(versionCode)) > 64 || displayName == "" || len([]rune(displayName)) > 128 {
		response.Error(c, http.StatusBadRequest, "validation_error", "version_code 或 display_name 不合法")
		return
	}
	restaurants, restaurantHeader, err := c.Request.FormFile("restaurants_file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "请上传 restaurants_file")
		return
	}
	defer restaurants.Close()
	summaries, summariesHeader, err := c.Request.FormFile("review_summaries_file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "请上传 review_summaries_file")
		return
	}
	defer summaries.Close()
	if !isCSV(restaurantHeader.Filename) || !isCSV(summariesHeader.Filename) {
		response.Error(c, http.StatusBadRequest, "validation_error", "仅支持 UTF-8 CSV 文件")
		return
	}
	adminID, ok := c.Get("admin_id")
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "管理员访问凭据无效")
		return
	}
	job, version, err := a.imports.ImportBundle(c.Request.Context(), service.BundleImportInput{VersionCode: versionCode, DisplayName: displayName, RestaurantsFilename: restaurantHeader.Filename, SummariesFilename: summariesHeader.Filename, RestaurantsReader: restaurants, SummariesReader: summaries, AdminID: adminID.(uint)})
	if err != nil {
		if job != nil && job.ID != "" {
			response.ErrorDetails(c, http.StatusUnprocessableEntity, "import_failed", fmt.Sprintf("导入失败；可通过任务 %s 下载错误报告", job.ID), gin.H{"import_id": job.ID, "error_count": job.FailedRows})
			return
		}
		response.Error(c, http.StatusInternalServerError, "import_failed", "导入任务创建失败")
		return
	}
	response.Created(c, gin.H{"job": service.ImportJobViewFrom(job), "data_version": version})
}

func (a *API) getImport(c *gin.Context) {
	job, err := a.imports.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		if repository.IsNotFound(err) {
			response.Error(c, http.StatusNotFound, "not_found", "未找到导入任务")
			return
		}
		writeServiceError(c, err)
		return
	}
	response.OK(c, service.ImportJobViewFrom(job))
}
func (a *API) errorReport(c *gin.Context) {
	job, err := a.imports.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		if repository.IsNotFound(err) {
			response.Error(c, http.StatusNotFound, "not_found", "未找到导入任务")
			return
		}
		writeServiceError(c, err)
		return
	}
	if job.ErrorReport == "" {
		response.Error(c, http.StatusNotFound, "not_found", "该导入任务没有错误报告")
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="import-errors.csv"`)
	c.Header("X-Request-ID", response.RequestID(c))
	c.String(http.StatusOK, job.ErrorReport)
}

func bindJSON(c *gin.Context, target any, validate *validator.Validate) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "请求体格式或字段不合法")
		return false
	}
	if err := validate.Struct(target); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "请求字段校验失败")
		return false
	}
	return true
}
func parseID(raw string) (uint, error) {
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value == 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return uint(value), nil
}
func optionalInt(c *gin.Context, key string, fallback, minimum, maximum int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s 参数不合法", key)
	}
	return value, nil
}
func optionalFloatEither(c *gin.Context, primary, legacy string, fallback, minimum, maximum float64) (float64, error) {
	raw := c.Query(primary)
	if raw == "" {
		raw = c.Query(legacy)
	}
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s 参数不合法", primary)
	}
	return value, nil
}
func isCSV(filename string) bool { return strings.HasSuffix(strings.ToLower(filename), ".csv") }
func writeServiceError(c *gin.Context, err error) {
	if errors.Is(err, repository.ErrNoCurrentVersion) {
		response.Error(c, http.StatusServiceUnavailable, "data_unavailable", "当前没有可用数据版本")
		return
	}
	response.Error(c, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
}
