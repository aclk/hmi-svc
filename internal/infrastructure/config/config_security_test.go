package config

import (
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// TestJWTSecretValidation tests JWT secret validation rules
func TestJWTSecretValidation(t *testing.T) {
	tests := []struct {
		name          string
		jwtSecret     string
		refreshSecret string
		serverMode    string
		wantErr       bool
		errorContains string
	}{
		{
			name:          "missing JWT secret",
			jwtSecret:     "",
			refreshSecret: "valid-refresh-secret-32-chars-long",
			serverMode:    "debug",
			wantErr:       true,
			errorContains: "JWT secret is required",
		},
		{
			name:          "missing refresh secret",
			jwtSecret:     "valid-jwt-secret-32-chars-long",
			refreshSecret: "",
			serverMode:    "debug",
			wantErr:       true,
			errorContains: "JWT refresh secret is required",
		},
		{
			name:          "unsafe default JWT secret",
			jwtSecret:     "your-secret-key",
			refreshSecret: "valid-refresh-secret-32-chars-long",
			serverMode:    "debug",
			wantErr:       true,
			errorContains: "cannot use default value",
		},
		{
			name:          "unsafe default refresh secret",
			jwtSecret:     "valid-jwt-secret-32-chars-long",
			refreshSecret: "your-refresh-secret",
			serverMode:    "debug",
			wantErr:       true,
			errorContains: "cannot use default value",
		},
		{
			name:          "identical secrets",
			jwtSecret:     "same-secret-key-32-characters-long",
			refreshSecret: "same-secret-key-32-characters-long",
			serverMode:    "debug",
			wantErr:       true,
			errorContains: "must be different",
		},
		{
			name:          "short secret in production",
			jwtSecret:     "short",
			refreshSecret: "also-short",
			serverMode:    "release",
			wantErr:       true,
			errorContains: "must be at least 32 characters",
		},
		{
			name:          "valid secrets in debug mode (short but allowed)",
			jwtSecret:     "debug-jwt-key-24-chars",
			refreshSecret: "debug-ref-key-24-chars",
			serverMode:    "debug",
			wantErr:       false,
		},
		{
			name:          "valid secrets in production (requires WMS API key test separately)",
			jwtSecret:     "production-jwt-secret-key-minimum-32-characters",
			refreshSecret: "production-refresh-secret-key-minimum-32-chars",
			serverMode:    "debug", // Use debug to skip WMS API key check in this test
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset viper
			viper.Reset()

			// Set test configuration
			viper.Set("server.port", 8080)
			viper.Set("server.mode", tt.serverMode)
			viper.Set("database.url", "test.db")
			viper.Set("jwt.secret", tt.jwtSecret)
			viper.Set("jwt.refresh_secret", tt.refreshSecret)
			viper.Set("logger.level", "info")

			var config Config
			err := viper.Unmarshal(&config)
			if err != nil {
				t.Fatalf("Failed to unmarshal config: %v", err)
			}

			err = validateConfig(&config)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errorContains)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// TestProductionModeValidation tests production mode specific validations
func TestProductionModeValidation(t *testing.T) {
	tests := []struct {
		name          string
		serverMode    string
		wmsAPIKey     string
		wantErr       bool
		errorContains string
	}{
		{
			name:          "production without WMS API key",
			serverMode:    "release",
			wmsAPIKey:     "",
			wantErr:       true,
			errorContains: "WMS API key is required in production",
		},
		{
			name:       "production with WMS API key",
			serverMode: "release",
			wmsAPIKey:  "valid-api-key",
			wantErr:    false,
		},
		{
			name:       "debug mode without WMS API key (allowed)",
			serverMode: "debug",
			wmsAPIKey:  "",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset viper
			viper.Reset()

			// Set test configuration
			viper.Set("server.port", 8080)
			viper.Set("server.mode", tt.serverMode)
			viper.Set("database.url", "test.db")
			viper.Set("jwt.secret", "valid-jwt-secret-key-minimum-32-characters")
			viper.Set("jwt.refresh_secret", "valid-refresh-secret-key-minimum-32-chars")
			viper.Set("wms.api_key", tt.wmsAPIKey)
			viper.Set("logger.level", "info")

			var config Config
			err := viper.Unmarshal(&config)
			if err != nil {
				t.Fatalf("Failed to unmarshal config: %v", err)
			}

			err = validateConfig(&config)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errorContains)
				} else if tt.errorContains != "" && !contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// TestEnvironmentVariableOverride tests that environment variables override config file values
func TestEnvironmentVariableOverride(t *testing.T) {
	// Set environment variables
	os.Setenv("VLM_JWT_SECRET", "env-jwt-secret-key-minimum-32-characters")
	os.Setenv("VLM_JWT_REFRESH_SECRET", "env-refresh-secret-key-minimum-32-chars")
	defer func() {
		os.Unsetenv("VLM_JWT_SECRET")
		os.Unsetenv("VLM_JWT_REFRESH_SECRET")
	}()

	// Reset viper and configure like Load() does
	viper.Reset()
	viper.SetEnvPrefix("VLM")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Bind environment variables BEFORE setting defaults
	viper.BindEnv("jwt.secret")
	viper.BindEnv("jwt.refresh_secret")

	// Set base config
	viper.Set("server.port", 8080)
	viper.Set("server.mode", "debug")
	viper.Set("database.url", "test.db")
	viper.Set("logger.level", "info")

	var config Config
	err := viper.Unmarshal(&config)
	if err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	// Environment variables should override file values
	if config.JWT.Secret != "env-jwt-secret-key-minimum-32-characters" {
		t.Errorf("Expected JWT secret from env var, got: %s", config.JWT.Secret)
	}

	if config.JWT.RefreshSecret != "env-refresh-secret-key-minimum-32-chars" {
		t.Errorf("Expected JWT refresh secret from env var, got: %s", config.JWT.RefreshSecret)
	}

	// Validation should pass
	err = validateConfig(&config)
	if err != nil {
		t.Errorf("Expected no error with env var secrets, got: %v", err)
	}
}

// TestNoDefaultSecrets ensures that there are no default values for secrets
func TestNoDefaultSecrets(t *testing.T) {
	// Reset viper
	viper.Reset()

	// Set defaults like in setDefaults()
	setDefaults()

	// Check that JWT secrets don't have default values
	if viper.IsSet("jwt.secret") {
		secret := viper.GetString("jwt.secret")
		if secret != "" {
			t.Errorf("JWT secret should not have a default value, got: %s", secret)
		}
	}

	if viper.IsSet("jwt.refresh_secret") {
		refreshSecret := viper.GetString("jwt.refresh_secret")
		if refreshSecret != "" {
			t.Errorf("JWT refresh secret should not have a default value, got: %s", refreshSecret)
		}
	}
}

// Helper function to check if error contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
