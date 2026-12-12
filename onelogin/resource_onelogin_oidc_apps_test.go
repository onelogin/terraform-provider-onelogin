package onelogin

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccOIDCApp_crud(t *testing.T) {
	base := GetFixture("onelogin_oidc_app_example.tf", t)
	update := GetFixture("onelogin_oidc_app_updated_example.tf", t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			TestAccPreCheck(t)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: base,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "name", "OIDC APP"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "description", "OIDC"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "connector_id", "108419"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.redirect_uri", "https://localhost:3000/callback"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.refresh_token_expiration_minutes", "1"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.login_url", "https://www.test.com"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.oidc_application_type", "0"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.token_endpoint_auth_method", "1"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.access_token_expiration_minutes", "1"),
				),
			},
			{
				Config: update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "name", "Updated OIDC APP"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "description", "OIDC"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "connector_id", "108419"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.redirect_uri", "https://localhost:3000/callback"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.refresh_token_expiration_minutes", "1"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.login_url", "https://www.updated.com"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.oidc_application_type", "0"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.token_endpoint_auth_method", "1"),
					resource.TestCheckResourceAttr("onelogin_oidc_apps.oidc", "configuration.access_token_expiration_minutes", "1"),
				),
			},
		},
	})
}

// TestAccOIDCApp_withoutConfiguration covers an app with no configuration
// block. The read recorded include_amr_claims, oidc_application_type and
// token_endpoint_auth_method, so every plan proposed removing them.
func TestAccOIDCApp_withoutConfiguration(t *testing.T) {
	name := "onelogin_oidc_apps.no_configuration"
	config := GetFixture("onelogin_oidc_app_without_configuration_example.tf", t)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "configuration.%", "0"),
				),
			},
			// Import records every key. sso.client_secret is returned only on create.
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"configuration", "sso"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d resources, want 1", len(states))
					}
					if got := states[0].Attributes["configuration.oidc_application_type"]; got != "0" {
						return fmt.Errorf("imported configuration.oidc_application_type = %q, want %q", got, "0")
					}
					return nil
				},
			},
		},
	})
}
