package main

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestProvider(t *testing.T) {
	p := Provider()

	if p == nil {
		t.Fatal("Provider should not be nil")
	}

	if err := p.InternalValidate(); err != nil {
		t.Fatalf("Provider internal validation failed: %v", err)
	}
}

func TestProviderSchema(t *testing.T) {
	p := Provider()

	if p.Schema == nil {
		t.Fatal("Provider schema should not be nil")
	}

	apiKeySchema, ok := p.Schema["api_key"]
	if !ok {
		t.Fatal("Provider schema should have 'api_key' field")
	}

	if !apiKeySchema.Required {
		t.Error("api_key should be required")
	}

	if !apiKeySchema.Sensitive {
		t.Error("api_key should be sensitive")
	}

	if apiKeySchema.Type != schema.TypeString {
		t.Error("api_key should be TypeString")
	}

	orgIDSchema, ok := p.Schema["org_id"]
	if !ok {
		t.Fatal("Provider schema should have 'org_id' field")
	}

	if orgIDSchema.Required {
		t.Error("org_id should be optional")
	}

	if orgIDSchema.Type != schema.TypeString {
		t.Error("org_id should be TypeString")
	}
}

func TestProviderResources(t *testing.T) {
	p := Provider()

	if p.ResourcesMap == nil {
		t.Fatal("Provider ResourcesMap should not be nil")
	}

	_, ok := p.ResourcesMap["jumpcloud_command"]
	if !ok {
		t.Fatal("Provider should have 'jumpcloud_command' resource")
	}
}

func TestProviderConfigure(t *testing.T) {
	tests := []struct {
		name      string
		apiKey    string
		orgID     string
		wantError bool
	}{
		{
			name:      "Valid configuration",
			apiKey:    "test-api-key",
			orgID:     "test-org-id",
			wantError: false,
		},
		{
			name:      "Valid configuration without org_id",
			apiKey:    "test-api-key",
			orgID:     "",
			wantError: false,
		},
		{
			name:      "Missing API key",
			apiKey:    "",
			orgID:     "test-org-id",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Provider()
			d := schema.TestResourceDataRaw(t, p.Schema, map[string]interface{}{
				"api_key": tt.apiKey,
				"org_id":  tt.orgID,
			})

			config, diags := p.ConfigureContextFunc(nil, d)

			if tt.wantError {
				if !diags.HasError() {
					t.Error("Expected error but got none")
				}
			} else {
				if diags.HasError() {
					t.Errorf("Unexpected error: %v", diags)
				}

				if config == nil {
					t.Fatal("Expected config to be non-nil")
				}

				provConfig, ok := config.(*providerConfig)
				if !ok {
					t.Fatal("Config should be of type *providerConfig")
				}

				if provConfig.APIKey != tt.apiKey {
					t.Errorf("Expected APIKey '%s', got '%s'", tt.apiKey, provConfig.APIKey)
				}

				if provConfig.OrgID != tt.orgID {
					t.Errorf("Expected OrgID '%s', got '%s'", tt.orgID, provConfig.OrgID)
				}

				if provConfig.Client == nil {
					t.Error("Client should be initialized")
				}
			}
		})
	}
}

func TestProviderConfigureWithEnvironmentVariables(t *testing.T) {
	// Note: In a real test, you would set environment variables
	// os.Setenv("JUMPCLOUD_API_KEY", "env-api-key")
	// os.Setenv("JUMPCLOUD_ORG_ID", "env-org-id")
	// defer os.Unsetenv("JUMPCLOUD_API_KEY")
	// defer os.Unsetenv("JUMPCLOUD_ORG_ID")

	t.Skip("Skipping environment variable test - would require setting env vars")
}

func TestProviderConfig_ClientInitialization(t *testing.T) {
	config := &providerConfig{
		APIKey: "test-key",
		OrgID:  "test-org",
		Client: NewJumpCloudClient("test-key", "test-org"),
	}

	if config.Client == nil {
		t.Error("Client should be initialized")
	}

	if config.Client.APIKey != config.APIKey {
		t.Errorf("Client APIKey should match config APIKey")
	}

	if config.Client.OrgID != config.OrgID {
		t.Errorf("Client OrgID should match config OrgID")
	}
}
