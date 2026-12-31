// Package config reads all settings from environment variables (and an optional .env file).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type MTN struct {
	BaseURL         string
	TargetEnv       string // "sandbox" or "mtncameroon"
	Currency        string // "EUR" in sandbox, "XAF" live
	SubscriptionKey string
	APIUser         string
	APIKey          string
	Mock            bool // local-only fake MTN, no account needed
}

func (m MTN) IsSandbox() bool { return m.TargetEnv == "sandbox" }

type Config struct {
	Env                 string // "local" or "production"
	Port                string
	DataFile            string // local JSON store
	FirestoreProject    string // empty = detect from Application Default Credentials / Cloud Run
	FirestoreCollection string
	AllowedOrigins      []string
	PublicBaseURL       string
	FeesFile            string // optional override of the built-in fee catalog
	MTN                 MTN
}

func (c Config) IsProduction() bool { return c.Env == "production" }

// LoadDotEnv loads KEY=VALUE lines from path. Variables already set in the real
// environment always win, so Cloud Run settings are never overridden by a stray file.
func LoadDotEnv(path string) {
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
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
}

func get(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func Load() (Config, error) {
	c := Config{
		Env:                 strings.ToLower(get("APP_ENV", "local")),
		Port:                get("PORT", "8080"),
		DataFile:            get("DATA_FILE", "data/transactions.json"),
		FirestoreProject:    get("FIRESTORE_PROJECT_ID", get("GOOGLE_CLOUD_PROJECT", "")),
		FirestoreCollection: get("FIRESTORE_COLLECTION", "transactions"),
		PublicBaseURL:       strings.TrimRight(get("PUBLIC_BASE_URL", ""), "/"),
		FeesFile:            get("FEES_FILE", ""),
	}
	for _, o := range strings.Split(get("ALLOWED_ORIGINS", "*"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.AllowedOrigins = append(c.AllowedOrigins, o)
		}
	}

	target := strings.ToLower(get("MTN_TARGET_ENV", "sandbox"))
	cur := get("MTN_CURRENCY", "")
	if cur == "" {
		cur = "XAF"
		if target == "sandbox" {
			cur = "EUR"
		}
	}
	base := get("MTN_BASE_URL", "")
	if base == "" {
		base = "https://proxy.momoapi.mtn.com"
		if target == "sandbox" {
			base = "https://sandbox.momodeveloper.mtn.com"
		}
	}
	c.MTN = MTN{
		BaseURL:         strings.TrimRight(base, "/"),
		TargetEnv:       target,
		Currency:        strings.ToUpper(cur),
		SubscriptionKey: get("MTN_SUBSCRIPTION_KEY", ""),
		APIUser:         get("MTN_API_USER", ""),
		APIKey:          get("MTN_API_KEY", ""),
		Mock:            strings.EqualFold(get("MTN_MOCK", ""), "true"),
	}
	return c, c.validate()
}

func (c Config) validate() error {
	if c.Env != "local" && c.Env != "production" {
		return fmt.Errorf("APP_ENV must be 'local' or 'production', got %q", c.Env)
	}
	if c.MTN.Mock {
		if c.IsProduction() {
			return errors.New("MTN_MOCK=true is not allowed when APP_ENV=production")
		}
		return nil
	}
	var missing []string
	for k, v := range map[string]string{
		"MTN_SUBSCRIPTION_KEY": c.MTN.SubscriptionKey,
		"MTN_API_USER":         c.MTN.APIUser,
		"MTN_API_KEY":          c.MTN.APIKey,
	} {
		if v == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing MTN settings: %s (or set MTN_MOCK=true for local testing)", strings.Join(missing, ", "))
	}
	if !c.MTN.IsSandbox() && c.MTN.Currency != "XAF" {
		return fmt.Errorf("live MTN Cameroon (%s) must use MTN_CURRENCY=XAF, got %s", c.MTN.TargetEnv, c.MTN.Currency)
	}
	if c.IsProduction() && c.PublicBaseURL == "" {
		return errors.New("PUBLIC_BASE_URL is required in production (MTN sends payment callbacks there)")
	}
	return nil
}
