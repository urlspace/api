package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const EmailVerificationTokenExpiryDuration = 24 * time.Hour
const PasswordResetTokenExpiryDuration = 1 * time.Hour
const EmailChangeCodeExpiryDuration = 15 * time.Minute

// Unverified users are deleted this long after their verification token
// expires, leaving a window for the resend-verification flow.
const UnverifiedUserRetention = 7 * 24 * time.Hour

const SessionExpiryDuration = 30 * 24 * time.Hour
const SessionRenewalThreshold = 15 * 24 * time.Hour

const FreeLinksLimit = 1000
const FreeCollectionsLimit = 100
const FreeTagsLimit = 100

const TokensLimit = 20

type contextKey string

const UserIDContextKey contextKey = "userID"
const SessionIDContextKey contextKey = "sessionID"
const IsUnlimitedContextKey contextKey = "isUnlimited"
const IsAdminContextKey contextKey = "isAdmin"

// Decision (future me): __Host- prefix dropped because SSR on url.space can't
// read a cookie host-scoped to api.url.space. Domain set in setSessionCookie.
const SessionCookieName = "session"

type Config struct {
	Port         string
	DatabaseURL  string
	ResendAPIKey string
	SiteURL      string
	DashboardURL string
	AdminEmail   string

	PolarAPIURL        string
	PolarAccessToken   string
	PolarProductIDs    []string
	PolarWebhookSecret string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		Port:         os.Getenv("PORT"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		SiteURL:      strings.TrimSuffix(os.Getenv("SITE_URL"), "/"),
		DashboardURL: strings.TrimSuffix(os.Getenv("DASHBOARD_URL"), "/"),
		AdminEmail:   os.Getenv("ADMIN_EMAIL"),

		PolarAPIURL:        strings.TrimSuffix(os.Getenv("POLAR_API_URL"), "/"),
		PolarAccessToken:   os.Getenv("POLAR_ACCESS_TOKEN"),
		PolarProductIDs:    splitList(os.Getenv("POLAR_PRODUCT_IDS")),
		PolarWebhookSecret: os.Getenv("POLAR_WEBHOOK_SECRET"),
	}

	var missing []string

	if cfg.Port == "" {
		missing = append(missing, "PORT")
	}
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.ResendAPIKey == "" {
		missing = append(missing, "RESEND_API_KEY")
	}
	if cfg.SiteURL == "" {
		missing = append(missing, "SITE_URL")
	}
	if cfg.DashboardURL == "" {
		missing = append(missing, "DASHBOARD_URL")
	}
	if cfg.AdminEmail == "" {
		missing = append(missing, "ADMIN_EMAIL")
	}
	if cfg.PolarAPIURL == "" {
		missing = append(missing, "POLAR_API_URL")
	}
	if cfg.PolarAccessToken == "" {
		missing = append(missing, "POLAR_ACCESS_TOKEN")
	}
	if len(cfg.PolarProductIDs) == 0 {
		missing = append(missing, "POLAR_PRODUCT_IDS")
	}
	if cfg.PolarWebhookSecret == "" {
		missing = append(missing, "POLAR_WEBHOOK_SECRET")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

func splitList(value string) []string {
	var items []string
	for item := range strings.SplitSeq(value, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}
