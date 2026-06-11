package config

import "testing"

func TestValidate(t *testing.T) {
	valid := Config{
		AppBaseURL:        "https://cinecloud.example.com",
		Port:              "8080",
		DatabasePath:      "./data/cinecloud.db",
		TicketStoragePath: "./storage/tickets",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}

	invalid := valid
	invalid.AppBaseURL = "localhost:8080"
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected invalid APP_BASE_URL to be rejected")
	}

	invalid = valid
	invalid.Port = "70000"
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected invalid PORT to be rejected")
	}
}

func TestSESConfiguredSupportsInstanceRoles(t *testing.T) {
	cfg := Config{SESSenderEmail: "verified@example.com"}
	if !cfg.SESConfigured() {
		t.Fatal("sender identity should enable SES credential-chain lookup")
	}
}
