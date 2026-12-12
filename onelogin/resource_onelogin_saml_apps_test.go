package onelogin

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccSAMLApp_crud(t *testing.T) {
	base := GetFixture("onelogin_saml_app_example.tf", t)
	update := GetFixture("onelogin_saml_app_updated_example.tf", t)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: base,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "name", "SAML App"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "description", "SAML"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "configuration.signature_algorithm", "SHA-1"),
					// Check that the parameters exist and have the correct values
					checkParameterExists("onelogin_saml_apps.saml", "email"),
					checkParameterExists("onelogin_saml_apps.saml", "firstname"),
					checkParameterExists("onelogin_saml_apps.saml", "lastname"),
					checkParameterExists("onelogin_saml_apps.saml", "department"),
					checkParameterValues("onelogin_saml_apps.saml", "multivalued", "one", "two"),
				),
			},
			{
				Config: update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "name", "Updated SAML App"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "description", "Updated SAML"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.saml", "configuration.signature_algorithm", "SHA-256"),
					// Check that the parameters exist and have the correct values
					checkParameterExists("onelogin_saml_apps.saml", "email"),
					checkParameterExists("onelogin_saml_apps.saml", "firstname"),
					checkParameterExists("onelogin_saml_apps.saml", "lastname"),
					checkParameterExists("onelogin_saml_apps.saml", "department"),
					checkParameterExists("onelogin_saml_apps.saml", "title"),
					checkParameterValues("onelogin_saml_apps.saml", "multivalued", "one", "two", "three"),
				),
			},
		},
	})
}

// TestAccSAMLApp_bearerTokenWO covers issue #29 against a SCIM connector.
//
// Each step's apply is followed by the framework's own plan, which fails the
// step if anything is left to change. That is the convergence check: a token
// kept anywhere a read could disagree with would show up there.
func TestAccSAMLApp_bearerTokenWO(t *testing.T) {
	steps := GetFixtures([]string{
		"onelogin_saml_app_scim_bearer_token_example.tf",
		"onelogin_saml_app_scim_bearer_token_updated_example.tf",
	}, t)

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: steps[0],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("onelogin_saml_apps.scim", "bearer_token_wo"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.scim", "bearer_token_wo_version", "1"),
					resource.TestCheckNoResourceAttr("onelogin_saml_apps.scim", "configuration.bearer_token"),
				),
			},
			{
				Config: steps[1],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("onelogin_saml_apps.scim", "bearer_token_wo"),
					resource.TestCheckResourceAttr("onelogin_saml_apps.scim", "bearer_token_wo_version", "2"),
				),
			},
		},
	})
}

// TestAccSAMLApp_configurationWithoutSignatureAlgorithm covers a configuration
// that leaves signature_algorithm out. Nothing in it used to be sent, so the
// framework's plan after the first apply still proposed the audience.
func TestAccSAMLApp_configurationWithoutSignatureAlgorithm(t *testing.T) {
	steps := GetFixtures([]string{
		"onelogin_saml_app_configuration_without_signature_algorithm_example.tf",
		"onelogin_saml_app_configuration_without_signature_algorithm_updated_example.tf",
	}, t)
	name := "onelogin_saml_apps.no_signature_algorithm"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: steps[0],
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(name, "configuration.audience", regexp.MustCompile(`/metadata$`)),
					resource.TestCheckNoResourceAttr(name, "configuration.signature_algorithm"),
				),
			},
			{
				Config: steps[1],
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(name, "configuration.audience", regexp.MustCompile(`/metadata/v2$`)),
				),
			},
		},
	})
}

// TestAccSAMLApp_quickLinkConfiguration covers an app whose configuration
// comes back without signature_algorithm. The apply set url, the read after it
// recorded an empty configuration, and the framework's plan after each step
// proposed url again. #285.
func TestAccSAMLApp_quickLinkConfiguration(t *testing.T) {
	steps := GetFixtures([]string{
		"onelogin_saml_app_quicklink_configuration_example.tf",
		"onelogin_saml_app_quicklink_configuration_updated_example.tf",
	}, t)
	name := "onelogin_saml_apps.quicklink"

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { TestAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: steps[0],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "configuration.%", "1"),
					resource.TestMatchResourceAttr(name, "configuration.url", regexp.MustCompile(`\.example\.com/login$`)),
				),
			},
			{
				Config: steps[1],
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "configuration.%", "1"),
					resource.TestMatchResourceAttr(name, "configuration.url", regexp.MustCompile(`\.example\.com/login/v2$`)),
				),
			},
			// Import used to record an empty configuration for it too.
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccSAMLApp_withoutConfiguration covers an app with no configuration
// block. The read recorded every key OneLogin returned, so the framework's plan
// after the apply proposed removing them.
func TestAccSAMLApp_withoutConfiguration(t *testing.T) {
	name := "onelogin_saml_apps.no_configuration"
	config := GetFixture("onelogin_saml_app_without_configuration_example.tf", t)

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
			// Import records every key, which this configuration does not have.
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"configuration"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d resources, want 1", len(states))
					}
					if got := states[0].Attributes["configuration.signature_algorithm"]; got != "SHA-1" {
						return fmt.Errorf("imported configuration.signature_algorithm = %q, want %q", got, "SHA-1")
					}
					return nil
				},
			},
		},
	})
}

// paramKeyName matches the state address of a parameter's key name. parameters
// is a TypeSet, so the middle element is the set hash rather than an index.
//
// The pattern used to end in `\s*=\s*<name>` and was matched against the
// attribute key, which is only ever an address -- so it matched nothing and no
// parameter was ever found. The name belongs in the value comparison below,
// which was already there and never reached.
var paramKeyName = regexp.MustCompile(`^parameters\.\d+\.param_key_name$`)

// checkParameterExists verifies that a parameter with the given key name exists in the SAML app
func checkParameterExists(resourceName, keyName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Resource %s not found", resourceName)
		}

		for k, v := range rs.Primary.Attributes {
			if paramKeyName.MatchString(k) && v == keyName {
				return nil
			}
		}

		return fmt.Errorf("Parameter with key_name %s not found in %s", keyName, resourceName)
	}
}

// checkParameterValues asserts a parameter's default_values, which is the list
// #239 reported the provider could not represent. Parameters are a set, so the
// element has to be found by key name rather than addressed by index.
func checkParameterValues(resourceName, keyName string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Resource %s not found", resourceName)
		}

		for k, v := range rs.Primary.Attributes {
			if !paramKeyName.MatchString(k) || v != keyName {
				continue
			}

			prefix := strings.TrimSuffix(k, "param_key_name") + "default_values"
			if got := rs.Primary.Attributes[prefix+".#"]; got != strconv.Itoa(len(want)) {
				return fmt.Errorf("expected %d default_values on %s, got %q", len(want), keyName, got)
			}
			for i, value := range want {
				if got := rs.Primary.Attributes[fmt.Sprintf("%s.%d", prefix, i)]; got != value {
					return fmt.Errorf("expected default_values[%d] of %s to be %q, got %q", i, keyName, value, got)
				}
			}
			return nil
		}

		return fmt.Errorf("Parameter with key_name %s not found in %s", keyName, resourceName)
	}
}
