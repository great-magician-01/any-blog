package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/joho/godotenv"
)

var schemaPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Config 是进程级配置，全部来自环境变量（开发时可用仓库根目录的 .env）。
type Config struct {
	Port          string
	StaticDir     string
	UploadDir     string
	UploadAllowed []string // 可选：从内置白名单中收窄允许的附件扩展名
	CookieSecure  bool
	SessionDays   int
	// TrustedProxies 是可信反向代理的 IP/CIDR 列表；为空时不信任 X-Forwarded-For。
	TrustedProxies []string
	// AllowedOrigins 是额外的允许请求来源（如 https://blog.example.com），用于写操作的 Origin 校验。
	AllowedOrigins []string
	DB             DB
}

// DB 是 PostgreSQL 连接配置。数据库为外部实例，应用不管理其生命周期。
type DB struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	Schema   string
	SSLMode  string
}

// Load 读取 .env（存在时）与环境变量，并做必要校验。
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:           env("APP_PORT", "16890"),
		StaticDir:      env("STATIC_DIR", "web/dist"),
		UploadDir:      env("UPLOAD_DIR", "data/uploads"),
		UploadAllowed:  envList("UPLOAD_ALLOWED_EXTS"),
		CookieSecure:   envBool("COOKIE_SECURE", true),
		SessionDays:    envInt("SESSION_DAYS", 7),
		TrustedProxies: envList("TRUSTED_PROXIES"),
		AllowedOrigins: envList("ALLOWED_ORIGINS"),
		DB: DB{
			Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
			Port:     env("DB_PORT", "5432"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     os.Getenv("DB_NAME"),
			Schema:   env("DB_SCHEMA", "public"),
			SSLMode:  env("DB_SSLMODE", "require"),
		},
	}

	if cfg.DB.Host == "" || cfg.DB.User == "" || cfg.DB.Name == "" {
		return nil, fmt.Errorf("缺少数据库配置：需要 DB_HOST / DB_USER / DB_NAME")
	}
	if !schemaPattern.MatchString(cfg.DB.Schema) {
		return nil, fmt.Errorf("DB_SCHEMA 不合法：%q", cfg.DB.Schema)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// envList 把逗号/分号/空白分隔的环境变量解析成列表。
func envList(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || unicode.IsSpace(r)
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envBool(key string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func (d DB) baseURL() *url.URL {
	return &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, d.Port),
		Path:   "/" + d.Name,
	}
}

// DSN 是应用连接串，search_path 指向业务 schema。
func (d DB) DSN() string {
	u := d.baseURL()
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	q.Set("search_path", d.Schema)
	u.RawQuery = q.Encode()
	return u.String()
}

// MigrationDSN 使用简单查询协议，允许一次执行迁移文件里的多条语句。
func (d DB) MigrationDSN() string {
	u := d.baseURL()
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	q.Set("search_path", d.Schema)
	q.Set("default_query_exec_mode", "simple_protocol")
	u.RawQuery = q.Encode()
	return u.String()
}

// AdminDSN 不带 search_path，用于启动时创建 schema。
func (d DB) AdminDSN() string {
	u := d.baseURL()
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}
