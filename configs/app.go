package configs

import "strings"

type AppConfig struct {
	Environment string
	Port        int
	CORSOrigins []string
	// TrustedProxies are the proxy IPs/CIDRs whose X-Forwarded-For is believed.
	TrustedProxies []string
	// MockPayment lets users mark their own booking as paid. Never on in production.
	MockPayment bool
}

func LoadAppConfig() AppConfig {
	origins := GetString("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001")
	return AppConfig{
		Environment: GetString("APP_ENV", "development"),
		Port:        GetInt("APP_PORT", 8080),
		CORSOrigins: strings.Split(origins, ","),
		TrustedProxies: strings.FieldsFunc(GetString("TRUSTED_PROXIES", ""), func(r rune) bool {
			return r == ',' || r == ' '
		}),
		MockPayment: GetBool("PAYMENT_MOCK", false),
	}
}
