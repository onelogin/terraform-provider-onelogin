package appconfigurationschema

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/onelogin/onelogin-go-sdk/v4/pkg/onelogin/models"
	"github.com/stretchr/testify/assert"
)

func TestInflateConfiguration(t *testing.T) {
	tests := map[string]struct {
		ResourceData   map[string]interface{}
		ExpectedOutput interface{}
		ExpectedError  error
	}{
		"creates and returns the address of an AppConfiguration struct for a OIDC app": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "test",
				"refresh_token_expiration_minutes": "2",
				"login_url":                        "test",
				"oidc_application_type":            "2",
				"token_endpoint_auth_method":       "2",
				"access_token_expiration_minutes":  "2",
			},
			ExpectedOutput: CustomConfigurationOpenId{
				RedirectURI:                   "test",
				RefreshTokenExpirationMinutes: intPtr(2),
				LoginURL:                      "test",
				OidcApplicationType:           intPtr(2),
				TokenEndpointAuthMethod:       intPtr(2),
				AccessTokenExpirationMinutes:  intPtr(2),
			},
		},
		"carries post_logout_redirect_uri through to the request body": {
			ResourceData: map[string]interface{}{
				"redirect_uri":               "https://example.com/callback",
				"post_logout_redirect_uri":   "https://example.com/logout\nhttps://example.com/bye",
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "1",
			},
			ExpectedOutput: CustomConfigurationOpenId{
				RedirectURI:             "https://example.com/callback",
				PostLogoutRedirectURI:   strPtr("https://example.com/logout\nhttps://example.com/bye"),
				OidcApplicationType:     intPtr(0),
				TokenEndpointAuthMethod: intPtr(1),
			},
		},
		"handles OIDC app config with only redirect_uri (no timeout fields)": {
			ResourceData: map[string]interface{}{
				"redirect_uri":               "https://example.com/callback",
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "1",
			},
			ExpectedOutput: CustomConfigurationOpenId{
				RedirectURI:             "https://example.com/callback",
				OidcApplicationType:     intPtr(0),
				TokenEndpointAuthMethod: intPtr(1),
				// timeout fields should be nil (not set)
				RefreshTokenExpirationMinutes: nil,
				AccessTokenExpirationMinutes:  nil,
			},
		},
		"handles OIDC app config with empty string timeout fields": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "https://example.com/callback",
				"oidc_application_type":            "0",
				"token_endpoint_auth_method":       "1",
				"refresh_token_expiration_minutes": "",
				"access_token_expiration_minutes":  "",
			},
			ExpectedOutput: CustomConfigurationOpenId{
				RedirectURI:             "https://example.com/callback",
				OidcApplicationType:     intPtr(0),
				TokenEndpointAuthMethod: intPtr(1),
				// timeout fields should be nil when empty strings
				RefreshTokenExpirationMinutes: nil,
				AccessTokenExpirationMinutes:  nil,
			},
		},
		"returns an error if invalid refresh_token_expiration_minutes given": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "test",
				"refresh_token_expiration_minutes": "asdf",
				"login_url":                        "test",
				"oidc_application_type":            "2",
				"token_endpoint_auth_method":       "2",
				"access_token_expiration_minutes":  "2",
			},
			ExpectedError: errors.New(`strconv.Atoi: parsing "asdf": invalid syntax`),
		},
		"returns an error if invalid oidc_application_type given": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "test",
				"refresh_token_expiration_minutes": "2",
				"login_url":                        "test",
				"oidc_application_type":            "asdf",
				"token_endpoint_auth_method":       "2",
				"access_token_expiration_minutes":  "2",
			},
			ExpectedError: errors.New(`strconv.Atoi: parsing "asdf": invalid syntax`),
		},
		"returns an error if invalid token_endpoint_auth_method given": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "test",
				"refresh_token_expiration_minutes": "2",
				"login_url":                        "test",
				"oidc_application_type":            "2",
				"token_endpoint_auth_method":       "asdf",
				"access_token_expiration_minutes":  "2",
			},
			ExpectedError: errors.New(`strconv.Atoi: parsing "asdf": invalid syntax`),
		},
		"returns an error if invalid access_token_expiration_minutes given": {
			ResourceData: map[string]interface{}{
				"redirect_uri":                     "test",
				"refresh_token_expiration_minutes": "2",
				"login_url":                        "test",
				"oidc_application_type":            "2",
				"token_endpoint_auth_method":       "2",
				"access_token_expiration_minutes":  "asdf",
			},
			ExpectedError: errors.New(`strconv.Atoi: parsing "asdf": invalid syntax`),
		},
		"creates and returns the address of an AppConfiguration struct for a SAML app": {
			ResourceData: map[string]interface{}{
				"provider_arn":        "test",
				"signature_algorithm": "test",
				"idp_list":            "test",
			},
			ExpectedOutput: map[string]interface{}{
				"provider_arn":        "test",
				"signature_algorithm": "test",
				"idp_list":            "test",
			},
		},
		"creates and returns the address of an AppConfiguration struct for a SAML app with exra fields": {
			ResourceData: map[string]interface{}{
				"provider_arn":        "test",
				"signature_algorithm": "test",
				"idp_list":            "test",
				"encrypt_assertion":   "1",
			},
			ExpectedOutput: map[string]interface{}{
				"provider_arn":        "test",
				"signature_algorithm": "test",
				"idp_list":            "test",
				"encrypt_assertion":   "1",
			},
		},
		"handles comprehensive SAML configuration with all supported fields": {
			ResourceData: map[string]interface{}{
				"signature_algorithm":           "SHA-256",
				"recipient":                     "https://example.com/auth/?acs",
				"consumer_url":                  "https://example.com/auth/?acs",
				"relaystate":                    "https://example.com/",
				"certificate_id":                "123",
				"logout_url":                    "https://example.com/auth/?sls",
				"validator":                     ".*",
				"audience":                      "https://example.com/auth/metadata/",
				"saml_notonorafter":             "3",
				"generate_attribute_value_tags": "0",
				"saml_initiater_id":             "0",
				"saml_notbefore":                "3",
				"saml_issuer_type":              "0",
				"saml_sign_element":             "0",
				"encrypt_assertion":             "1",
				"login":                         "https://example.com/",
				"saml_sessionnotonorafter":      "1440",
				"saml_encryption_method_id":     "0",
				"saml_nameid_format_id":         "0",
			},
			ExpectedOutput: map[string]interface{}{
				"signature_algorithm":           "SHA-256",
				"recipient":                     "https://example.com/auth/?acs",
				"consumer_url":                  "https://example.com/auth/?acs",
				"relaystate":                    "https://example.com/",
				"certificate_id":                123,
				"logout_url":                    "https://example.com/auth/?sls",
				"validator":                     ".*",
				"audience":                      "https://example.com/auth/metadata/",
				"saml_notonorafter":             "3",
				"generate_attribute_value_tags": "0",
				"saml_initiater_id":             "0",
				"saml_notbefore":                "3",
				"saml_issuer_type":              "0",
				"saml_sign_element":             "0",
				"encrypt_assertion":             "1",
				"login":                         "https://example.com/",
				"saml_sessionnotonorafter":      "1440",
				"saml_encryption_method_id":     "0",
				"saml_nameid_format_id":         "0",
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subj, err := Inflate(test.ResourceData)
			if test.ExpectedOutput != nil {
				if oidcConfig, ok := test.ExpectedOutput.(models.ConfigurationOpenId); ok {
					if oidcResult, ok := subj.(models.ConfigurationOpenId); ok {
						assert.Equal(t, oidcConfig.RedirectURI, oidcResult.RedirectURI)
						assert.Equal(t, oidcConfig.LoginURL, oidcResult.LoginURL)
						assert.Equal(t, oidcConfig.RefreshTokenExpirationMinutes, oidcResult.RefreshTokenExpirationMinutes)
						assert.Equal(t, oidcConfig.OidcApplicationType, oidcResult.OidcApplicationType)
						assert.Equal(t, oidcConfig.TokenEndpointAuthMethod, oidcResult.TokenEndpointAuthMethod)
						assert.Equal(t, oidcConfig.AccessTokenExpirationMinutes, oidcResult.AccessTokenExpirationMinutes)
					} else {
						t.Errorf("Expected ConfigurationOpenId but got different type: %T", subj)
					}
				} else if customOidcConfig, ok := test.ExpectedOutput.(CustomConfigurationOpenId); ok {
					if customOidcResult, ok := subj.(CustomConfigurationOpenId); ok {
						assert.Equal(t, customOidcConfig.RedirectURI, customOidcResult.RedirectURI)
						assert.Equal(t, customOidcConfig.PostLogoutRedirectURI, customOidcResult.PostLogoutRedirectURI)
						assert.Equal(t, customOidcConfig.LoginURL, customOidcResult.LoginURL)
						assert.Equal(t, customOidcConfig.OidcApplicationType, customOidcResult.OidcApplicationType)
						assert.Equal(t, customOidcConfig.TokenEndpointAuthMethod, customOidcResult.TokenEndpointAuthMethod)

						// Handle pointer comparisons for timeout fields
						if customOidcConfig.RefreshTokenExpirationMinutes == nil {
							assert.Nil(t, customOidcResult.RefreshTokenExpirationMinutes)
						} else {
							assert.NotNil(t, customOidcResult.RefreshTokenExpirationMinutes)
							assert.Equal(t, *customOidcConfig.RefreshTokenExpirationMinutes, *customOidcResult.RefreshTokenExpirationMinutes)
						}

						if customOidcConfig.AccessTokenExpirationMinutes == nil {
							assert.Nil(t, customOidcResult.AccessTokenExpirationMinutes)
						} else {
							assert.NotNil(t, customOidcResult.AccessTokenExpirationMinutes)
							assert.Equal(t, *customOidcConfig.AccessTokenExpirationMinutes, *customOidcResult.AccessTokenExpirationMinutes)
						}
					} else {
						t.Errorf("Expected CustomConfigurationOpenId but got different type: %T", subj)
					}
				} else if samlConfigMap, ok := test.ExpectedOutput.(map[string]interface{}); ok {
					if samlResultMap, ok := subj.(map[string]interface{}); ok {
						assert.Equal(t, samlConfigMap, samlResultMap)
					} else {
						t.Errorf("Expected map[string]interface{} for SAML but got different type: %T", subj)
					}
				}
			}
			if test.ExpectedError != nil {
				assert.Error(t, err)
			}
		})
	}
}

func TestFlattenConfiguration(t *testing.T) {
	tests := map[string]struct {
		InputData      models.ConfigurationOpenId
		ExpectedOutput map[string]interface{}
	}{
		"creates and returns the address of an AppConfiguration struct for a OIDC app": {
			InputData: models.ConfigurationOpenId{
				RedirectURI:                   "test",
				PostLogoutRedirectURI:         strPtr("https://example.com/logout"),
				RefreshTokenExpirationMinutes: 2,
				LoginURL:                      "test",
				OidcApplicationType:           2,
				TokenEndpointAuthMethod:       2,
				AccessTokenExpirationMinutes:  2,
			},
			ExpectedOutput: map[string]interface{}{
				"redirect_uri":                     "test",
				"post_logout_redirect_uri":         "https://example.com/logout",
				"refresh_token_expiration_minutes": "2",
				"login_url":                        "test",
				"oidc_application_type":            "2",
				"token_endpoint_auth_method":       "2",
				"access_token_expiration_minutes":  "2",
			},
		},
		"keeps a cleared post_logout_redirect_uri so the plan converges": {
			InputData: models.ConfigurationOpenId{
				RedirectURI:           "test",
				PostLogoutRedirectURI: strPtr(""),
			},
			ExpectedOutput: map[string]interface{}{
				"redirect_uri":               "test",
				"post_logout_redirect_uri":   "",
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "0",
			},
		},
		"drops a nil post_logout_redirect_uri, which means the app never had URIs": {
			InputData: models.ConfigurationOpenId{
				RedirectURI: "test",
			},
			ExpectedOutput: map[string]interface{}{
				"redirect_uri": "test",
				// Written even at zero, which is a real value: application
				// type 0 is Web and auth method 0 is basic. Omitting them kept
				// the commonest OIDC configuration out of state.
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "0",
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subj := FlattenOIDC(test.InputData)
			assert.Equal(t, test.ExpectedOutput, subj)
		})
	}
}

func TestFlattenGenericConfiguration(t *testing.T) {
	tests := map[string]struct {
		InputData      map[string]interface{}
		ExpectedOutput map[string]interface{}
	}{
		"flattens OIDC configuration from API response": {
			InputData: map[string]interface{}{
				"redirect_uri":                     "https://example.com/callback",
				"post_logout_redirect_uri":         "https://example.com/logout",
				"login_url":                        "https://example.com/login",
				"oidc_application_type":            float64(0), // JSON unmarshaling makes numbers float64
				"token_endpoint_auth_method":       float64(1),
				"access_token_expiration_minutes":  float64(10),
				"refresh_token_expiration_minutes": float64(20),
			},
			ExpectedOutput: map[string]interface{}{
				"redirect_uri":                     "https://example.com/callback",
				"post_logout_redirect_uri":         "https://example.com/logout",
				"login_url":                        "https://example.com/login",
				"oidc_application_type":            "0",
				"token_endpoint_auth_method":       "1",
				"access_token_expiration_minutes":  "10",
				"refresh_token_expiration_minutes": "20",
				// oidc_application_type 0 is Web, a real value, so it is kept.
				// This case previously asserted it was dropped, which is the
				// behaviour that kept the commonest OIDC app from converging.
			},
		},
		"keeps a cleared post_logout_redirect_uri so the plan converges": {
			InputData: map[string]interface{}{
				"redirect_uri":             "https://example.com/callback",
				"post_logout_redirect_uri": "",
			},
			ExpectedOutput: map[string]interface{}{
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "0",
				"redirect_uri":               "https://example.com/callback",
				"post_logout_redirect_uri":   "",
			},
		},
		"drops a null post_logout_redirect_uri, which means the app never had URIs": {
			InputData: map[string]interface{}{
				"redirect_uri":             "https://example.com/callback",
				"post_logout_redirect_uri": nil,
			},
			ExpectedOutput: map[string]interface{}{
				"oidc_application_type":      "0",
				"token_endpoint_auth_method": "0",
				"redirect_uri":               "https://example.com/callback",
			},
		},
		"flattens comprehensive SAML configuration from API response": {
			InputData: map[string]interface{}{
				"signature_algorithm": "SHA-256",
				"recipient":           "https://example.com/auth/?acs",
				"consumer_url":        "https://example.com/auth/?acs",
				"relaystate":          "https://example.com/",
				"certificate_id":      float64(123), // JSON unmarshaling makes numbers float64
				"logout_url":          "https://example.com/auth/?sls",
				"validator":           ".*",
				"audience":            "https://example.com/auth/metadata/",
				"encrypt_assertion":   "1",
				"saml_notonorafter":   "3",
			},
			ExpectedOutput: map[string]interface{}{
				"signature_algorithm": "SHA-256",
				"recipient":           "https://example.com/auth/?acs",
				"consumer_url":        "https://example.com/auth/?acs",
				"relaystate":          "https://example.com/",
				"certificate_id":      "123",
				"logout_url":          "https://example.com/auth/?sls",
				"validator":           ".*",
				"audience":            "https://example.com/auth/metadata/",
				"encrypt_assertion":   "1",
				"saml_notonorafter":   "3",
			},
		},
		"preserves zero values in SAML configuration": {
			InputData: map[string]interface{}{
				"signature_algorithm":    "SHA-1",
				"saml_issuer_type":       float64(0), // Zero is a valid value for SAML issuer type
				"saml_nameid_format_id":  float64(0), // Zero is a valid value for NameID format
				"saml_encryption_method": float64(0), // Zero is a valid encryption method
				"encrypt_assertion":      false,      // false boolean should be preserved as "0"
				"sign_element":           true,       // true boolean should be preserved as "1"
				"consumer_url":           "https://example.com/acs",
			},
			ExpectedOutput: map[string]interface{}{
				"signature_algorithm":    "SHA-1",
				"saml_issuer_type":       "0", // Zero values preserved
				"saml_nameid_format_id":  "0", // Zero values preserved
				"saml_encryption_method": "0", // Zero values preserved
				"encrypt_assertion":      "0", // false preserved as "0"
				"sign_element":           "1", // true preserved as "1"
				"consumer_url":           "https://example.com/acs",
			},
		},
		"excludes zero certificate_id as it indicates no certificate selected": {
			InputData: map[string]interface{}{
				"signature_algorithm": "SHA-256",
				"certificate_id":      float64(0), // Zero certificate_id should be excluded
				"consumer_url":        "https://example.com/acs",
				"recipient":           "https://example.com/acs",
			},
			ExpectedOutput: map[string]interface{}{
				"signature_algorithm": "SHA-256",
				// certificate_id should be excluded when zero
				"consumer_url": "https://example.com/acs",
				"recipient":    "https://example.com/acs",
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subj := Flatten(test.InputData)
			assert.Equal(t, test.ExpectedOutput, subj)
		})
	}
}

func TestFlattenSAMLConfiguration(t *testing.T) {
	tests := map[string]struct {
		InputData      models.ConfigurationSAML
		ExpectedOutput map[string]interface{}
	}{
		"creates and returns the address of an AppConfiguration struct for a SAML app": {
			InputData: models.ConfigurationSAML{
				ProviderArn:        "test",
				SignatureAlgorithm: "test",
			},
			ExpectedOutput: map[string]interface{}{
				"provider_arn":        "test",
				"signature_algorithm": "test",
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subj := FlattenSAML(test.InputData)
			assert.Equal(t, test.ExpectedOutput, subj)
		})
	}
}

func TestValidSignatureAlgorithm(t *testing.T) {
	tests := map[string]struct {
		InputKey       string
		InputValue     string
		ExpectedOutput []error
	}{
		"no errors on valid input": {
			InputKey:       "signature_algorithm",
			InputValue:     "SHA-1",
			ExpectedOutput: nil,
		},
		"errors on invalid input": {
			InputKey:       "signature_algorithm",
			InputValue:     "asdf",
			ExpectedOutput: []error{fmt.Errorf("signature_algorithm must be one of [SHA-1 SHA-256 SHA-348 SHA-512], got: asdf")},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, errs := validSignatureAlgorithm(test.InputValue, test.InputKey)
			assert.Equal(t, test.ExpectedOutput, errs)
		})
	}
}

// TestInflateOIDCPostLogoutSerialization locks the wire contract for
// post_logout_redirect_uri. The API treats a present key as an assignment, so
// the three states have to stay distinct on the way out: an attribute the
// practitioner never wrote must stay off the request body entirely rather than
// clearing what the app already has, while one they deliberately blanked has to
// reach the API as "" so the URIs are removed.
func TestInflateOIDCPostLogoutSerialization(t *testing.T) {
	tests := map[string]struct {
		ResourceData map[string]interface{}
		ExpectKey    bool
		ExpectValue  string
	}{
		"omits the key when the practitioner does not set it": {
			ResourceData: map[string]interface{}{"redirect_uri": "https://example.com/callback"},
			ExpectKey:    false,
		},
		"sends an empty value when the practitioner blanks it, to clear the URIs": {
			ResourceData: map[string]interface{}{
				"redirect_uri":             "https://example.com/callback",
				"post_logout_redirect_uri": "",
			},
			ExpectKey:   true,
			ExpectValue: "",
		},
		"sends the key when the practitioner sets a value": {
			ResourceData: map[string]interface{}{
				"redirect_uri":             "https://example.com/callback",
				"post_logout_redirect_uri": "https://example.com/logout",
			},
			ExpectKey:   true,
			ExpectValue: "https://example.com/logout",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subj, err := Inflate(test.ResourceData)
			assert.NoError(t, err)

			body, err := json.Marshal(subj)
			assert.NoError(t, err)

			var got map[string]interface{}
			assert.NoError(t, json.Unmarshal(body, &got))

			val, present := got["post_logout_redirect_uri"]
			assert.Equal(t, test.ExpectKey, present, "request body was %s", body)
			if test.ExpectKey {
				assert.Equal(t, test.ExpectValue, val)
			}
		})
	}
}

// strPtr mirrors intPtr for the pointer-valued string fields.
func strPtr(val string) *string {
	return &val
}
