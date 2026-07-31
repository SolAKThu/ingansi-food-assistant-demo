package config

import (
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestNormalizeMySQLDSNUsesFixedChinaOffsetForMySQL(t *testing.T) {
	dsn, err := normalizeMySQLDSN("food_agent:password@tcp(db:3306)/app?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai&time_zone=%27Asia%2FShanghai%27")
	if err != nil {
		t.Fatalf("normalizeMySQLDSN() error = %v", err)
	}

	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("mysql.ParseDSN() error = %v", err)
	}
	if got, want := cfg.Loc.String(), chinaLocationName; got != want {
		t.Errorf("DSN location = %q, want %q", got, want)
	}
	if got, want := cfg.Params["time_zone"], mysqlChinaTimeZoneName; got != want {
		t.Errorf("MySQL session time_zone = %q, want %q", got, want)
	}
	if !strings.Contains(dsn, "time_zone=%27%2B08%3A00%27") {
		t.Errorf("DSN %q does not encode the fixed UTC+08:00 MySQL time zone", dsn)
	}
}

func TestNormalizeMySQLDSNRetainsChinaStandardTimeSemantics(t *testing.T) {
	dsn, err := normalizeMySQLDSN("food_agent:password@tcp(db:3306)/app?parseTime=true")
	if err != nil {
		t.Fatalf("normalizeMySQLDSN() error = %v", err)
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("mysql.ParseDSN() error = %v", err)
	}
	_, offset := time.Date(2026, time.July, 31, 12, 0, 0, 0, cfg.Loc).Zone()
	if offset != 8*60*60 {
		t.Errorf("China Standard Time offset = %d, want %d", offset, 8*60*60)
	}
}

func TestNormalizeDeepSeekBaseURLOnlyAllowsOfficialBetaEndpoint(t *testing.T) {
	for _, value := range []string{
		"http://api.deepseek.com/beta",
		"https://deepseek.com/beta",
		"https://api.deepseek.com:443/beta",
		"https://api.deepseek.com/beta/extra",
		"https://api.deepseek.com/beta?trace=true",
		"https://api.deepseek.com/beta#fragment",
		"https://key@api.deepseek.com/beta",
		"https://api.deepseek.com/beta%2F",
		" https://api.deepseek.com/beta",
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := normalizeDeepSeekBaseURL(value); err == nil {
				t.Fatalf("normalizeDeepSeekBaseURL(%q) succeeded", value)
			}
		})
	}

	for _, value := range []string{"https://api.deepseek.com/beta", "https://api.deepseek.com/beta/"} {
		t.Run(value, func(t *testing.T) {
			got, err := normalizeDeepSeekBaseURL(value)
			if err != nil {
				t.Fatalf("normalizeDeepSeekBaseURL(%q) error = %v", value, err)
			}
			if want := "https://api.deepseek.com/beta"; got != want {
				t.Errorf("normalized URL = %q, want %q", got, want)
			}
		})
	}
}

func TestDeepSeekThinkingModeOnlyAllowsEnabledOrDisabled(t *testing.T) {
	for _, value := range []string{"enabled", "disabled", " ENABLED "} {
		got, err := deepSeekThinkingMode(value)
		if err != nil {
			t.Fatalf("deepSeekThinkingMode(%q) error = %v", value, err)
		}
		if got != strings.ToLower(strings.TrimSpace(value)) {
			t.Errorf("deepSeekThinkingMode(%q) = %q", value, got)
		}
	}
	for _, value := range []string{"", "true", "auto", "high"} {
		if _, err := deepSeekThinkingMode(value); err == nil {
			t.Fatalf("deepSeekThinkingMode(%q) succeeded", value)
		}
	}
}

func TestLoadUsesDeepSeekConfiguration(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "test-key")
	t.Setenv("DEEPSEEK_MODEL", "deepseek-v4-pro")
	t.Setenv("DEEPSEEK_BASE_URL", "https://api.deepseek.com/beta")
	t.Setenv("DEEPSEEK_THINKING_MODE", "enabled")
	t.Setenv("DEEPSEEK_REASONING_EFFORT", "high")
	t.Setenv("DEEPSEEK_TIMEOUT_SECONDS", "15")
	t.Setenv("DATABASE_URL", "food_agent:password@tcp(db:3306)/app?parseTime=true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.DeepSeekKey, "test-key"; got != want {
		t.Errorf("DeepSeekKey = %q, want %q", got, want)
	}
	if got, want := cfg.DeepSeekModel, "deepseek-v4-pro"; got != want {
		t.Errorf("DeepSeekModel = %q, want %q", got, want)
	}
	if got, want := cfg.DeepSeekBaseURL, "https://api.deepseek.com/beta"; got != want {
		t.Errorf("DeepSeekBaseURL = %q, want %q", got, want)
	}
	if got, want := cfg.DeepSeekThinkingMode, "enabled"; got != want {
		t.Errorf("DeepSeekThinkingMode = %q, want %q", got, want)
	}
	if got, want := cfg.DeepSeekReasoningEffort, "high"; got != want {
		t.Errorf("DeepSeekReasoningEffort = %q, want %q", got, want)
	}
	if got, want := cfg.DeepSeekTimeout, 15*time.Second; got != want {
		t.Errorf("DeepSeekTimeout = %s, want %s", got, want)
	}
}

func TestLoadDefaultsDeepSeekThinkingModeToDisabled(t *testing.T) {
	t.Setenv("DEEPSEEK_THINKING_MODE", "")
	t.Setenv("DATABASE_URL", "food_agent:password@tcp(db:3306)/app?parseTime=true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.DeepSeekThinkingMode, "disabled"; got != want {
		t.Errorf("DeepSeekThinkingMode = %q, want %q", got, want)
	}
}
