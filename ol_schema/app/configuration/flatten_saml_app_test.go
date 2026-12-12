package appconfigurationschema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// GET /api/2/apps/<id> for a QuickLink (connector 40802), checked on a test
// tenant: url is the connector's only setting, and there is no
// signature_algorithm.
var quickLinkConfiguration = map[string]interface{}{
	"url": "https://example.com/login",
}

// TestFlattenSAMLApp covers how onelogin_saml_apps renders what the API
// returns. Flatten guessed the kind from signature_algorithm and returned
// nothing for a configuration without it. #285.
func TestFlattenSAMLApp(t *testing.T) {
	t.Run("keeps a configuration without signature_algorithm", func(t *testing.T) {
		assert.Equal(t, map[string]interface{}{
			"url": "https://example.com/login",
		}, FlattenSAMLApp(quickLinkConfiguration))
	})

	t.Run("renders a SAML connector's configuration as Flatten did", func(t *testing.T) {
		fromAPI := map[string]interface{}{
			"signature_algorithm": "SHA-1",
			"audience":            "https://example.com/metadata",
			"certificate_id":      float64(123),
			"encrypt_assertion":   false,
			"consumer_url":        nil,
			"recipient":           "",
		}
		assert.Equal(t, Flatten(fromAPI), FlattenSAMLApp(fromAPI))
		assert.Equal(t, map[string]interface{}{
			"signature_algorithm": "SHA-1",
			"audience":            "https://example.com/metadata",
			"certificate_id":      "123",
			"encrypt_assertion":   "0",
			"recipient":           "",
		}, FlattenSAMLApp(fromAPI))
	})

	// The SAML rendering would turn include_amr_claims into "1", a diff for
	// anyone with "true" in state.
	t.Run("renders a configuration with redirect_uri as Flatten did", func(t *testing.T) {
		fromAPI := map[string]interface{}{
			"redirect_uri":             "https://example.com/callback",
			"include_amr_claims":       true,
			"post_logout_redirect_uri": "",
		}
		assert.Equal(t, Flatten(fromAPI), FlattenSAMLApp(fromAPI))
		assert.Equal(t, "true", FlattenSAMLApp(fromAPI)["include_amr_claims"])
	})

	t.Run("an empty or missing configuration is an empty map", func(t *testing.T) {
		assert.Equal(t, map[string]interface{}{}, FlattenSAMLApp(map[string]interface{}{}))
		assert.Equal(t, map[string]interface{}{}, FlattenSAMLApp(nil))
	})
}

// TestRetainManagedSAMLApp covers what onelogin_saml_apps records after a read.
func TestRetainManagedSAMLApp(t *testing.T) {
	t.Run("records a managed key when signature_algorithm is absent", func(t *testing.T) {
		prior := map[string]interface{}{"url": "https://example.com/login"}

		assert.Equal(t, map[string]interface{}{
			"url": "https://example.com/login",
		}, RetainManaged(prior, FlattenSAMLApp(quickLinkConfiguration)))
	})

	t.Run("records drift in a managed key when signature_algorithm is absent", func(t *testing.T) {
		prior := map[string]interface{}{"url": "https://example.com/old"}

		assert.Equal(t, map[string]interface{}{
			"url": "https://example.com/login",
		}, RetainManaged(prior, FlattenSAMLApp(quickLinkConfiguration)))
	})

	t.Run("records only the managed keys of a SAML connector's app", func(t *testing.T) {
		fromAPI := map[string]interface{}{
			"signature_algorithm": "SHA-1",
			"audience":            "https://example.com/metadata",
			"certificate_id":      float64(123),
		}
		prior := map[string]interface{}{"audience": "https://example.com/metadata"}

		assert.Equal(t, map[string]interface{}{
			"audience": "https://example.com/metadata",
		}, RetainManaged(prior, FlattenSAMLApp(fromAPI)))
	})

	// No configuration block. Recording what the API returns here was a
	// removal every plan proposed and the read after every apply put back.
	// Import writes the whole configuration before the read, so it never
	// arrives here empty.
	t.Run("an empty prior state records nothing", func(t *testing.T) {
		fromAPI := map[string]interface{}{
			"signature_algorithm": "SHA-256",
			"certificate_id":      float64(123),
		}
		assert.Equal(t, map[string]interface{}{}, RetainManaged(map[string]interface{}{}, FlattenSAMLApp(fromAPI)))
		assert.Equal(t, map[string]interface{}{}, RetainManaged(nil, FlattenSAMLApp(fromAPI)))
		assert.Equal(t, map[string]interface{}{}, RetainManaged(nil, FlattenSAMLApp(quickLinkConfiguration)))
	})
}
