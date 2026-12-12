package onelogin

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	appschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app"
)

// TestOIDCAppConfigurationWithoutRedirectURI covers what onelogin_oidc_apps
// sends for a configuration that leaves redirect_uri out.
//
// It used to send an empty configuration: appschema.Inflate could only tell an
// OIDC configuration by that one key. The apply succeeded, the next read did
// not have the values, and every plan proposed them again.
func TestOIDCAppConfigurationWithoutRedirectURI(t *testing.T) {
	raw := map[string]interface{}{
		"name":          "OIDC app",
		"connector_id":  108419,
		"configuration": map[string]interface{}{"login_url": "https://example.com/start"},
	}

	for name, build := range map[string]func(*schema.ResourceData) map[string]interface{}{
		"create": oidcAppCreateMap,
		"update": oidcAppUpdateMap,
	} {
		t.Run(name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, OIDCApps().Schema, raw)
			d.SetId("1")

			app, err := appschema.Inflate(build(d))
			if err != nil {
				t.Fatalf("inflate: %v", err)
			}
			got, err := json.Marshal(app.Configuration)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != `{"login_url":"https://example.com/start"}` {
				t.Fatalf("configuration sent = %s, want only login_url", got)
			}
		})
	}
}
