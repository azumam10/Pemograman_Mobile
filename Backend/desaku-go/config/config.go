// Package config membaca pengaturan dari variabel lingkungan (.env), padanan config/*.php.
package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppEnv   string // local | production | testing
	AppDebug bool
	AppKey   string
	AppURL   string // dipakai bila permintaan tidak membawa Host
	Timezone string
	Port     string

	DBDriver   string // mysql | sqlite
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSqlite   string // path berkas bila DBDriver=sqlite

	StoragePath string // folder berisi app/public dan app/private

	FCMProjectID   string
	FCMCredentials string

	CORSOrigins       string // daftar origin dipisah koma, "*" untuk semua
	GraphQLPlayground bool
	MaxUploadMB       int64
	// Pengiriman email & WhatsApp
	EmailDriver       string // log | smtp
	SMTPHost          string
	SMTPPort          string
	SMTPUsername      string
	SMTPPassword      string
	SMTPEncryption    string // starttls | tls | none
	MailFromAddress   string
	MailFromName      string
	EmailDailyLimit   int    // batas email per hari (layanan gratis); 0 = tanpa batas
	WADriver          string // off | log | gateway
	WAGatewayURL      string
	WAGatewayToken    string
	WAGatewayHeader   string // nama header token, default Authorization
	WAGatewayTarget   string // nama field nomor tujuan, default target
	WAGatewayMessage  string // nama field isi pesan, default message
	WAGatewayExtra    string // field tetap tambahan "k=v&k2=v2", mis. countryCode=62
	WADelaySeconds    int    // jeda antar pesan WhatsApp (kurangi risiko diblokir)
	BroadcastChannels string // saluran untuk siaran kegiatan/pengumuman, mis. "email" atau "email,whatsapp"
	AutoMigrate       bool   // jalankan migrasi saat server mulai
	TrustProxy        bool   // percaya X-Forwarded-For (hanya bila di belakang reverse proxy)
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

// Load membaca .env (bila ada) lalu variabel lingkungan. Variabel lingkungan menang.
func Load() *Config {
	loadDotEnv(".env")
	env := get("APP_ENV", "local")
	return &Config{
		AppEnv:   env,
		AppDebug: getBool("APP_DEBUG", env != "production"),
		AppKey:   get("APP_KEY", ""),
		AppURL:   get("APP_URL", "http://localhost:8000"),
		Timezone: get("TZ", "Asia/Jakarta"),
		Port:     get("PORT", "8000"),

		DBDriver:   get("DB_CONNECTION", "mysql"),
		DBHost:     get("DB_HOST", "127.0.0.1"),
		DBPort:     get("DB_PORT", "3306"),
		DBName:     get("DB_DATABASE", "desaku"),
		DBUser:     get("DB_USERNAME", "desaku"),
		DBPassword: get("DB_PASSWORD", ""),
		DBSqlite:   get("DB_SQLITE_PATH", "storage/desaku.sqlite"),

		StoragePath: get("STORAGE_PATH", "storage"),

		FCMProjectID:   get("FCM_PROJECT_ID", ""),
		FCMCredentials: get("FCM_CREDENTIALS", ""),

		CORSOrigins:       get("CORS_ORIGINS", ""),
		GraphQLPlayground: getBool("GRAPHQL_PLAYGROUND", env != "production"),
		MaxUploadMB:       int64(getInt("MAX_UPLOAD_MB", 30)),
		TrustProxy:        getBool("TRUST_PROXY", false),
		AutoMigrate:       getBool("AUTO_MIGRATE", false),

		EmailDriver:       get("EMAIL_DRIVER", "log"),
		SMTPHost:          get("SMTP_HOST", ""),
		SMTPPort:          get("SMTP_PORT", "587"),
		SMTPUsername:      get("SMTP_USERNAME", ""),
		SMTPPassword:      get("SMTP_PASSWORD", ""),
		SMTPEncryption:    get("SMTP_ENCRYPTION", "starttls"),
		MailFromAddress:   get("MAIL_FROM_ADDRESS", "no-reply@desaku.local"),
		MailFromName:      get("MAIL_FROM_NAME", "DesaKu"),
		EmailDailyLimit:   getInt("EMAIL_DAILY_LIMIT", 300),
		WADriver:          get("WHATSAPP_DRIVER", "off"),
		WAGatewayURL:      get("WA_GATEWAY_URL", ""),
		WAGatewayToken:    get("WA_GATEWAY_TOKEN", ""),
		WAGatewayHeader:   get("WA_GATEWAY_AUTH_HEADER", "Authorization"),
		WAGatewayTarget:   get("WA_GATEWAY_TARGET_FIELD", "target"),
		WAGatewayMessage:  get("WA_GATEWAY_MESSAGE_FIELD", "message"),
		WAGatewayExtra:    get("WA_GATEWAY_EXTRA", "countryCode=62"),
		WADelaySeconds:    getInt("WA_DELAY_SECONDS", 6),
		BroadcastChannels: get("NOTIFY_BROADCAST_CHANNELS", "email"),
	}
}

func get(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func getBool(k string, def bool) bool {
	v, ok := os.LookupEnv(k)
	if !ok || v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func getInt(k string, def int) int {
	if n, err := strconv.Atoi(get(k, "")); err == nil {
		return n
	}
	return def
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
		}
	}
}
