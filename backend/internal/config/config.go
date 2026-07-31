package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Bundle IANA data for the minimal production container.

	"github.com/go-sql-driver/mysql"
)

const (
	chinaLocationName      = "Asia/Shanghai"
	mysqlChinaTimeZoneName = "'+08:00'"
)

type Config struct {
	Port                    string
	DatabaseDSN             string
	CORSOrigins             []string
	JWTSecret               string
	AdminUsername           string
	AdminPassword           string
	DeepSeekKey             string
	DeepSeekModel           string
	DeepSeekBaseURL         string
	DeepSeekThinkingMode    string
	DeepSeekReasoningEffort string
	DeepSeekTimeout         time.Duration
	SeedDemoData            bool
	DemoDataDir             string
}

func Load() (Config, error) {
	c := Config{
		Port:            env("PORT", "8080"),
		CORSOrigins:     split(env("CORS_ORIGINS", "http://localhost:5173")),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		AdminUsername:   env("ADMIN_USERNAME", "admin"),
		AdminPassword:   os.Getenv("ADMIN_PASSWORD"),
		DeepSeekKey:     os.Getenv("DEEPSEEK_API_KEY"),
		DeepSeekModel:   env("DEEPSEEK_MODEL", "deepseek-v4-pro"),
		DeepSeekBaseURL: env("DEEPSEEK_BASE_URL", "https://api.deepseek.com/beta"),
		SeedDemoData:    boolEnv("SEED_DEMO_DATA", false),
		DemoDataDir:     env("DEMO_DATA_DIR", "data"),
	}
	if !isTestProcess() && strings.TrimSpace(c.JWTSecret) == "" {
		return Config{}, fmt.Errorf("JWT_SECRET 不能为空")
	}
	if !isTestProcess() && strings.TrimSpace(c.AdminPassword) == "" {
		return Config{}, fmt.Errorf("ADMIN_PASSWORD 不能为空")
	}
	baseURL, err := normalizeDeepSeekBaseURL(c.DeepSeekBaseURL)
	if err != nil {
		return Config{}, err
	}
	c.DeepSeekBaseURL = baseURL
	effort, err := reasoningEffort(env("DEEPSEEK_REASONING_EFFORT", "high"))
	if err != nil {
		return Config{}, err
	}
	c.DeepSeekReasoningEffort = effort
	thinkingMode, err := deepSeekThinkingMode(env("DEEPSEEK_THINKING_MODE", "disabled"))
	if err != nil {
		return Config{}, err
	}
	c.DeepSeekThinkingMode = thinkingMode
	timeout, err := strconv.Atoi(env("DEEPSEEK_TIMEOUT_SECONDS", "15"))
	if err != nil || timeout < 1 || timeout > 120 {
		return Config{}, fmt.Errorf("DEEPSEEK_TIMEOUT_SECONDS 必须介于 1 到 120")
	}
	c.DeepSeekTimeout = time.Duration(timeout) * time.Second

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True", env("MYSQL_USER", "food_agent"), env("MYSQL_PASSWORD", "food_agent_password"), env("MYSQL_HOST", "localhost"), env("MYSQL_PORT", "3306"), env("MYSQL_DATABASE", "shanghai_food_agent"))
	}
	c.DatabaseDSN, err = normalizeMySQLDSN(dsn)
	if err != nil {
		return Config{}, err
	}
	return c, nil
}

func normalizeDeepSeekBaseURL(value string) (string, error) {
	const officialBaseURL = "https://api.deepseek.com/beta"
	if value != strings.TrimSpace(value) {
		return "", fmt.Errorf("DEEPSEEK_BASE_URL must be the official beta URL")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host != "api.deepseek.com" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawPath != "" {
		return "", fmt.Errorf("DEEPSEEK_BASE_URL must be the official beta URL")
	}
	if parsed.Path != "/beta" && parsed.Path != "/beta/" {
		return "", fmt.Errorf("DEEPSEEK_BASE_URL must be the official beta URL")
	}
	return officialBaseURL, nil
}

// normalizeMySQLDSN keeps Go's DATETIME parsing on China Standard Time while
// configuring MySQL with a fixed UTC+08:00 offset. MySQL official images do
// not preload named time-zone tables, so SET time_zone='Asia/Shanghai' fails.
func normalizeMySQLDSN(dsn string) (string, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return "", fmt.Errorf("DATABASE_URL 格式无效: %w", err)
	}

	location, err := time.LoadLocation(chinaLocationName)
	if err != nil {
		return "", fmt.Errorf("加载中国时区失败: %w", err)
	}
	cfg.Loc = location
	if cfg.Params == nil {
		cfg.Params = make(map[string]string)
	}
	// Values in Params are emitted as SQL literals by go-sql-driver/mysql.
	cfg.Params["time_zone"] = mysqlChinaTimeZoneName

	return cfg.FormatDSN(), nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func reasoningEffort(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "low", "medium", "high":
		return value, nil
	}
	return "", fmt.Errorf("DEEPSEEK_REASONING_EFFORT 不受支持")
}

func deepSeekThinkingMode(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "enabled", "disabled":
		return value, nil
	}
	return "", fmt.Errorf("DEEPSEEK_THINKING_MODE must be enabled or disabled")
}

func isTestProcess() bool {
	return strings.HasSuffix(os.Args[0], ".test") || strings.HasSuffix(os.Args[0], ".test.exe")
}

func split(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
