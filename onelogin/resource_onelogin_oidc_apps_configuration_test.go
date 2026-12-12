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
