// Package config loads QueuePilot's runtime configuration from environment
// variables, following 12-factor conventions.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env         string // "development" | "production"
	Port        string
	DatabaseURL string
	// SessionCookieSecure controls the Secure flag on session cookies.
	// It is derived from Env, not set independently, so it can't be
	// misconfigured to false in production.
	SessionCookieSecure bool
	// TrustProxyHeaders says whether X-Forwarded-For may be believed when
	// identifying a client for rate limiting. It must only be true when
	// the app genuinely sits behind a proxy that overwrites that header:
	// on a directly-exposed server, believing it lets any client mint
	// unlimited identities and defeat the limit entirely. It defaults to
	// false so the unsafe setting is always a deliberate one.
	TrustProxyHeaders bool
	// MetricsToken gates /metrics. Empty — the default — turns the
	// endpoint off entirely, which is deliberate: a scrape describes a
	// business's day (how many people took a number, when the rush was)
	// across every tenant at once, and that is not something to serve to
	// whoever asks. Setting it is how an operator says they have
	// somewhere private to scrape it from.
	MetricsToken string
}

func Load() (Config, error) {
	env := getenv("ENV", "development")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("config: DATABASE_URL is required")
	}

	// A mistyped PORT would otherwise surface only when ListenAndServe
	// fails (or, worse, as a confusing address in the seed command's
	// printed URLs), so reject it here with a message that names the
	// variable.
	port := getenv("PORT", "8080")
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("config: PORT must be a number between 1 and 65535, got %q", port)
	}

	return Config{
		Env:                 env,
		Port:                port,
		DatabaseURL:         dbURL,
		SessionCookieSecure: env == "production",
		TrustProxyHeaders:   getenv("TRUST_PROXY_HEADERS", "") == "true",
		MetricsToken:        os.Getenv("METRICS_TOKEN"),
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
