package model

import "time"

type DataSourceType string

const (
	DataSourceTypeDemo       DataSourceType = "demo"
	DataSourceTypeAuthorized DataSourceType = "authorized"
)

type DataVersion struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Label       string         `gorm:"size:64;not null;uniqueIndex" json:"label"`
	DisplayName string         `gorm:"size:128;not null" json:"display_name"`
	Source      string         `gorm:"size:255;not null" json:"source"`
	SourceType  DataSourceType `gorm:"size:32;not null;default:demo" json:"source_type"`
	IsDemo      bool           `gorm:"not null;default:false" json:"is_demo"`
	IsCurrent   bool           `gorm:"not null;default:false;index" json:"is_current"`
	ImportedAt  time.Time      `gorm:"not null" json:"imported_at"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Restaurant struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	DataVersionID   uint            `gorm:"not null;index;uniqueIndex:idx_version_name,priority:1" json:"data_version_id"`
	Name            string          `gorm:"size:160;not null;uniqueIndex:idx_version_name,priority:2" json:"name"`
	Aliases         string          `gorm:"type:text" json:"aliases"`
	Cuisine         string          `gorm:"size:80;not null;index" json:"cuisine"`
	Address         string          `gorm:"size:255;not null" json:"address"`
	Latitude        float64         `gorm:"not null" json:"latitude"`
	Longitude       float64         `gorm:"not null" json:"longitude"`
	PricePerPerson  int             `gorm:"not null" json:"price_per_person"`
	Rating          float64         `gorm:"not null" json:"rating"`
	ReviewCount     int             `gorm:"not null" json:"review_count"`
	Description     string          `gorm:"size:500;not null;default:''" json:"description"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	ReviewSummaries []ReviewSummary `json:"review_summaries,omitempty"`
}

type ReviewSummary struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RestaurantID uint      `gorm:"not null;index;uniqueIndex:idx_restaurant_topic,priority:1" json:"restaurant_id"`
	Sentiment    string    `gorm:"size:16;not null;index" json:"sentiment"`
	Topic        string    `gorm:"size:80;not null;uniqueIndex:idx_restaurant_topic,priority:2" json:"topic"`
	Count        int       `gorm:"not null" json:"count"`
	Summary      string    `gorm:"size:500;not null" json:"summary"`
	CreatedAt    time.Time `json:"created_at"`
}

type ImportJob struct {
	ID                        string       `gorm:"primaryKey;size:36" json:"id"`
	DataVersionID             *uint        `gorm:"index" json:"data_version_id,omitempty"`
	Type                      string       `gorm:"size:32;not null" json:"type"`
	Filename                  string       `gorm:"size:255;not null" json:"filename"`
	Status                    string       `gorm:"size:32;not null;index" json:"status"`
	TotalRows                 int          `gorm:"not null" json:"total_rows"`
	SuccessRows               int          `gorm:"not null" json:"success_rows"`
	FailedRows                int          `gorm:"not null" json:"failed_rows"`
	RestaurantRowsTotal       int          `gorm:"not null;default:0" json:"restaurant_rows_total"`
	RestaurantRowsImported    int          `gorm:"not null;default:0" json:"restaurant_rows_imported"`
	ReviewSummaryRowsTotal    int          `gorm:"not null;default:0" json:"review_summary_rows_total"`
	ReviewSummaryRowsImported int          `gorm:"not null;default:0" json:"review_summary_rows_imported"`
	ErrorReport               string       `gorm:"type:longtext" json:"-"`
	CreatedByID               uint         `gorm:"not null;index" json:"created_by_id"`
	CreatedAt                 time.Time    `json:"created_at"`
	CompletedAt               *time.Time   `json:"completed_at,omitempty"`
	DataVersion               *DataVersion `json:"data_version,omitempty"`
}

type Admin struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:80;not null;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         string    `gorm:"size:32;not null" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AdminAuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AdminID   uint      `gorm:"not null;index" json:"admin_id"`
	Action    string    `gorm:"size:80;not null;index" json:"action"`
	Target    string    `gorm:"size:255;not null" json:"target"`
	Detail    string    `gorm:"type:text" json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
