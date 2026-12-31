package config

import "testing"

func clear(t *testing.T) {
	for _, k := range []string{"APP_ENV", "PORT", "MTN_BASE_URL", "MTN_TARGET_ENV", "MTN_CURRENCY", "MTN_SUBSCRIPTION_KEY", "MTN_API_USER", "MTN_API_KEY", "MTN_MOCK", "PUBLIC_BASE_URL"} {
		t.Setenv(k, "")
	}
}

func TestSandboxDefaults(t *testing.T) {
	clear(t)
	t.Setenv("MTN_SUBSCRIPTION_KEY", "s")
	t.Setenv("MTN_API_USER", "u")
	t.Setenv("MTN_API_KEY", "k")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.MTN.TargetEnv != "sandbox" || c.MTN.Currency != "EUR" || c.MTN.BaseURL != "https://sandbox.momodeveloper.mtn.com" || c.Port != "8080" || c.Env != "local" {
		t.Fatalf("%+v", c)
	}
}

func TestSwitchingToLiveNeedsOnlyTwoVariables(t *testing.T) {
	clear(t)
	t.Setenv("MTN_SUBSCRIPTION_KEY", "s")
	t.Setenv("MTN_API_USER", "u")
	t.Setenv("MTN_API_KEY", "k")
	t.Setenv("MTN_TARGET_ENV", "mtncameroon")
	t.Setenv("MTN_CURRENCY", "XAF")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.MTN.IsSandbox() || c.MTN.Currency != "XAF" || c.MTN.BaseURL != "https://proxy.momoapi.mtn.com" {
		t.Fatalf("%+v", c.MTN)
	}
}

func TestGuards(t *testing.T) {
	clear(t)
	if _, err := Load(); err == nil {
		t.Error("missing MTN settings must fail")
	}
	t.Setenv("MTN_MOCK", "true")
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil {
		t.Error("mock in production must fail")
	}
	clear(t)
	t.Setenv("MTN_SUBSCRIPTION_KEY", "s")
	t.Setenv("MTN_API_USER", "u")
	t.Setenv("MTN_API_KEY", "k")
	t.Setenv("MTN_TARGET_ENV", "mtncameroon")
	t.Setenv("MTN_CURRENCY", "EUR")
	if _, err := Load(); err == nil {
		t.Error("live with EUR must fail")
	}
	t.Setenv("MTN_CURRENCY", "XAF")
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil {
		t.Error("production without PUBLIC_BASE_URL must fail")
	}
	t.Setenv("PUBLIC_BASE_URL", "https://x.run.app")
	if _, err := Load(); err != nil {
		t.Errorf("valid production config rejected: %v", err)
	}
}
