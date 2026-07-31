package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"shanghai-food-agent/backend/internal/model"
)

var ErrNoCurrentVersion = errors.New("没有当前数据版本")

type Repository struct{ DB *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{DB: db} }

func (r *Repository) Migrate() error {
	return r.DB.AutoMigrate(&model.DataVersion{}, &model.Restaurant{}, &model.ReviewSummary{}, &model.ImportJob{}, &model.Admin{}, &model.AdminAuditLog{})
}
func (r *Repository) Transaction(fn func(tx *Repository) error) error {
	return r.DB.Transaction(func(db *gorm.DB) error { return fn(New(db)) })
}
func (r *Repository) CurrentVersion(ctx context.Context) (*model.DataVersion, error) {
	var v model.DataVersion
	err := r.DB.WithContext(ctx).Where("is_current = ?", true).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNoCurrentVersion
	}
	return &v, err
}
func (r *Repository) VersionByLabel(ctx context.Context, label string) (*model.DataVersion, error) {
	var v model.DataVersion
	err := r.DB.WithContext(ctx).Where("label = ?", label).First(&v).Error
	return &v, err
}
func (r *Repository) GetVersion(ctx context.Context, id uint) (*model.DataVersion, error) {
	var version model.DataVersion
	err := r.DB.WithContext(ctx).First(&version, id).Error
	return &version, err
}
func (r *Repository) CreateVersion(ctx context.Context, version *model.DataVersion) error {
	return r.DB.WithContext(ctx).Create(version).Error
}
func (r *Repository) ActivateVersion(ctx context.Context, id uint) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.DataVersion{}).Where("is_current = ?", true).Update("is_current", false).Error; err != nil {
			return err
		}
		return tx.Model(&model.DataVersion{}).Where("id = ?", id).Update("is_current", true).Error
	})
}
func (r *Repository) ListVersions(ctx context.Context) ([]model.DataVersion, error) {
	var out []model.DataVersion
	err := r.DB.WithContext(ctx).Order("imported_at DESC").Find(&out).Error
	return out, err
}
func (r *Repository) CreateRestaurants(ctx context.Context, values []model.Restaurant) error {
	if len(values) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).Create(&values).Error
}
func (r *Repository) CreateSummaries(ctx context.Context, values []model.ReviewSummary) error {
	if len(values) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).Create(&values).Error
}
func (r *Repository) ListCurrentRestaurants(ctx context.Context) ([]model.Restaurant, error) {
	v, err := r.CurrentVersion(ctx)
	if err != nil {
		return nil, err
	}
	var rows []model.Restaurant
	err = r.DB.WithContext(ctx).Where("data_version_id = ?", v.ID).Preload("ReviewSummaries").Find(&rows).Error
	return rows, err
}
func (r *Repository) ListVersionRestaurants(ctx context.Context, versionID uint, query string, limit, offset int) ([]model.Restaurant, int64, error) {
	base := r.DB.WithContext(ctx).Model(&model.Restaurant{}).Where("data_version_id = ?", versionID)
	if query = strings.TrimSpace(query); query != "" {
		pattern := "%" + query + "%"
		base = base.Where("name LIKE ? OR aliases LIKE ? OR cuisine LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.Restaurant
	err := base.Preload("ReviewSummaries").Order("rating DESC, id ASC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}
func (r *Repository) CountRestaurants(ctx context.Context, versionID uint) (int64, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&model.Restaurant{}).Where("data_version_id = ?", versionID).Count(&count).Error
	return count, err
}
func (r *Repository) CountReviewSummaries(ctx context.Context, versionID uint) (int64, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&model.ReviewSummary{}).Joins("JOIN restaurants ON restaurants.id = review_summaries.restaurant_id").Where("restaurants.data_version_id = ?", versionID).Count(&count).Error
	return count, err
}
func (r *Repository) FindRestaurant(ctx context.Context, id uint) (*model.Restaurant, error) {
	v, err := r.CurrentVersion(ctx)
	if err != nil {
		return nil, err
	}
	var row model.Restaurant
	err = r.DB.WithContext(ctx).Where("id = ? AND data_version_id = ?", id, v.ID).Preload("ReviewSummaries").First(&row).Error
	return &row, err
}
func (r *Repository) FindRestaurantsByNames(ctx context.Context, versionID uint, names []string) ([]model.Restaurant, error) {
	if len(names) == 0 {
		return []model.Restaurant{}, nil
	}
	var rows []model.Restaurant
	err := r.DB.WithContext(ctx).Where("data_version_id = ? AND name IN ?", versionID, names).Preload("ReviewSummaries").Find(&rows).Error
	return rows, err
}
func (r *Repository) FindAdmin(ctx context.Context, username string) (*model.Admin, error) {
	var row model.Admin
	err := r.DB.WithContext(ctx).Where("username = ?", username).First(&row).Error
	return &row, err
}
func (r *Repository) EnsureAdmin(ctx context.Context, a *model.Admin) error {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&model.Admin{}).Where("username = ?", a.Username).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return r.DB.WithContext(ctx).Create(a).Error
}
func (r *Repository) CreateAudit(ctx context.Context, a *model.AdminAuditLog) error {
	return r.DB.WithContext(ctx).Create(a).Error
}
func (r *Repository) CreateImportJob(ctx context.Context, job *model.ImportJob) error {
	return r.DB.WithContext(ctx).Create(job).Error
}
func (r *Repository) UpdateImportJob(ctx context.Context, job *model.ImportJob) error {
	return r.DB.WithContext(ctx).Save(job).Error
}
func (r *Repository) GetImportJob(ctx context.Context, id string) (*model.ImportJob, error) {
	var job model.ImportJob
	err := r.DB.WithContext(ctx).Preload("DataVersion").First(&job, "id = ?", id).Error
	return &job, err
}
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
func SearchStringMatches(input, name, aliases string) int {
	normalized := strings.ToLower(strings.TrimSpace(input))
	if normalized == "" {
		return 0
	}
	best := 0
	for _, candidate := range append([]string{name}, strings.Split(aliases, "|")...) {
		c := strings.ToLower(strings.TrimSpace(candidate))
		if c == "" {
			continue
		}
		if strings.Contains(normalized, c) {
			best = max(best, len([]rune(c))*10)
		}
		if c == normalized {
			best = max(best, 1000)
		}
	}
	return best
}
func ValidateSentiment(s string) error {
	if s != "positive" && s != "neutral" && s != "negative" {
		return fmt.Errorf("情绪只能是 positive、neutral 或 negative")
	}
	return nil
}
