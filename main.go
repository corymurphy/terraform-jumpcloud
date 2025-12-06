package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: Provider,
	})
}

// Provider returns the JumpCloud Terraform provider
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_key": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("JUMPCLOUD_API_KEY", nil),
				Description: "JumpCloud API Key",
			},
			"org_id": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("JUMPCLOUD_ORG_ID", ""),
				Description: "JumpCloud Organization ID",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"jumpcloud_command": resourceCommand(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

type providerConfig struct {
	APIKey string
	OrgID  string
	Client *JumpCloudClient
}

func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	apiKey := d.Get("api_key").(string)
	orgID := d.Get("org_id").(string)

	var diags diag.Diagnostics

	if apiKey == "" {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Missing API Key",
			Detail:   "API Key must be provided via api_key argument or JUMPCLOUD_API_KEY environment variable",
		})
		return nil, diags
	}

	config := &providerConfig{
		APIKey: apiKey,
		OrgID:  orgID,
		Client: NewJumpCloudClient(apiKey, orgID),
	}

	return config, diags
}
