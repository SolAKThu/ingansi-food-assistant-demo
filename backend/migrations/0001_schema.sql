-- GORM AutoMigrate creates the runtime schema. This SQL documents the MySQL 8+ baseline.
CREATE TABLE IF NOT EXISTS data_versions (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  label VARCHAR(64) NOT NULL UNIQUE,
  display_name VARCHAR(128) NOT NULL,
  source VARCHAR(255) NOT NULL,
  source_type VARCHAR(32) NOT NULL DEFAULT 'demo',
  is_demo BOOLEAN NOT NULL DEFAULT FALSE,
  is_current BOOLEAN NOT NULL DEFAULT FALSE,
  imported_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NULL,
  INDEX idx_data_versions_current (is_current)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS restaurants (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  data_version_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(160) NOT NULL,
  aliases TEXT NULL,
  cuisine VARCHAR(80) NOT NULL,
  address VARCHAR(255) NOT NULL,
  latitude DOUBLE NOT NULL,
  longitude DOUBLE NOT NULL,
  price_per_person INT NOT NULL,
  rating DOUBLE NOT NULL,
  review_count INT NOT NULL,
  description VARCHAR(500) NOT NULL DEFAULT '',
  created_at DATETIME(3) NULL,
  updated_at DATETIME(3) NULL,
  UNIQUE KEY idx_version_name (data_version_id, name),
  INDEX idx_restaurants_cuisine (cuisine),
  CONSTRAINT fk_restaurants_version FOREIGN KEY (data_version_id) REFERENCES data_versions(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS review_summaries (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  restaurant_id BIGINT UNSIGNED NOT NULL,
  sentiment VARCHAR(16) NOT NULL,
  topic VARCHAR(80) NOT NULL,
  count INT NOT NULL,
  summary VARCHAR(500) NOT NULL,
  created_at DATETIME(3) NULL,
  UNIQUE KEY idx_restaurant_topic (restaurant_id, topic),
  INDEX idx_review_summaries_sentiment (sentiment),
  CONSTRAINT fk_review_summaries_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS admins (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(80) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  role VARCHAR(32) NOT NULL,
  created_at DATETIME(3) NULL,
  updated_at DATETIME(3) NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS import_jobs (
  id VARCHAR(36) PRIMARY KEY,
  data_version_id BIGINT UNSIGNED NULL,
  type VARCHAR(32) NOT NULL,
  filename VARCHAR(255) NOT NULL,
  status VARCHAR(32) NOT NULL,
  total_rows INT NOT NULL,
  success_rows INT NOT NULL,
  failed_rows INT NOT NULL,
  restaurant_rows_total INT NOT NULL DEFAULT 0,
  restaurant_rows_imported INT NOT NULL DEFAULT 0,
  review_summary_rows_total INT NOT NULL DEFAULT 0,
  review_summary_rows_imported INT NOT NULL DEFAULT 0,
  error_report LONGTEXT NULL,
  created_by_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NULL,
  completed_at DATETIME(3) NULL,
  INDEX idx_import_jobs_status (status),
  INDEX idx_import_jobs_version (data_version_id),
  CONSTRAINT fk_import_jobs_version FOREIGN KEY (data_version_id) REFERENCES data_versions(id),
  CONSTRAINT fk_import_jobs_admin FOREIGN KEY (created_by_id) REFERENCES admins(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS admin_audit_logs (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  admin_id BIGINT UNSIGNED NOT NULL,
  action VARCHAR(80) NOT NULL,
  target VARCHAR(255) NOT NULL,
  detail TEXT NULL,
  created_at DATETIME(3) NULL,
  INDEX idx_admin_audit_logs_admin (admin_id),
  INDEX idx_admin_audit_logs_action (action),
  CONSTRAINT fk_admin_audit_logs_admin FOREIGN KEY (admin_id) REFERENCES admins(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
