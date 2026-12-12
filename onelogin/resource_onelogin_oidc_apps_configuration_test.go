package onelogin

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// TestAccOIDCApp_configurationWithoutRedirectURI covers a configuration that
// leaves redirect_uri out. Nothing in it used to be sent, so the framework's
// plan after the first apply still proposed the login_url.
func TestAccOIDCApp_configurationWithoutRedirectURI(t *testing.T) {
	steps := GetFixtures([]string{
		"onelogin_oidc_app_configuration_without_redirect_uri_example.tf",
		"onelogin_oidc_app_configuration_without_redirect_uri_updated_example.tf",
	}, t)
	name := "onelogin_oidc_apps.no_redirect_uri"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: steps[0],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "configuration.%", "1"),
					resource.TestMatchResourceAttr(name, "configuration.login_url", regexp.MustCompile(`\.example\.com/start$`)),
				),
			},
			{
				Config: steps[1],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "configuration.%", "1"),
					resource.TestMatchResourceAttr(name, "configuration.login_url", regexp.MustCompile(`\.example\.com/start/v2$`)),
				),
			},
		},
	})
}

// TestAccOIDCApp_zeroValues covers OIDC settings changed to 0. The application
// type and auth method were never sent, so OneLogin kept 1; the timeouts were
// sent but not read back. Either way the framework's plan after step 2 was not
// empty.
func TestAccOIDCApp_zeroValues(t *testing.T) {
	steps := GetFixtures([]string{
		"onelogin_oidc_app_zero_values_example.tf",
		"onelogin_oidc_app_zero_values_updated_example.tf",
	}, t)
	name := "onelogin_oidc_apps.zero_values"
	values := func(enum, timeout string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(name, "configuration.oidc_application_type", enum),
			resource.TestCheckResourceAttr(name, "configuration.token_endpoint_auth_method", enum),
			resource.TestCheckResourceAttr(name, "configuration.access_token_expiration_minutes", timeout),
			resource.TestCheckResourceAttr(name, "configuration.refresh_token_expiration_minutes", timeout),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{Config: steps[0], Check: values("1", "5")},
			{Config: steps[1], Check: values("0", "0")},
		},
	})
}
