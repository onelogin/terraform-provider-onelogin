package appconfigurationschema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestInflateOIDCSendsZero covers OIDC settings set to 0. The two enums were
// plain ints with omitempty, so 0 was never sent: an app could not be switched
// back to Web (application type 0) or client secret basic (auth method 0), and
// every plan proposed it again.
func TestInflateOIDCSendsZero(t *testing.T) {
	sent := func(t *testing.T, configuration map[string]interface{}) string {
		t.Helper()
		conf, err := InflateOIDC(configuration)
		assert.NoError(t, err)
		b, err := json.Marshal(conf)
		assert.NoError(t, err)
		return string(b)
	}

	t.Run("sends 0 when the configuration sets it", func(t *testing.T) {
		assert.JSONEq(t, `{
			"oidc_application_type": 0,
			"token_endpoint_auth_method": 0,
			"access_token_expiration_minutes": 0,
			"refresh_token_expiration_minutes": 0
		}`, sent(t, map[string]interface{}{
			"oidc_application_type":            "0",
			"token_endpoint_auth_method":       "0",
			"access_token_expiration_minutes":  "0",
			"refresh_token_expiration_minutes": "0",
		}))
	})

	// A field the configuration does not mention is left alone.
	t.Run("sends nothing for a field left out or empty", func(t *testing.T) {
		assert.JSONEq(t, `{"login_url": "https://example.com/start"}`, sent(t, map[string]interface{}{
			"login_url":                  "https://example.com/start",
			"token_endpoint_auth_method": "",
		}))
	})

	t.Run("a value that is not a number is an error", func(t *testing.T) {
		_, err := InflateOIDC(map[string]interface{}{"oidc_application_type": "web"})
		assert.Error(t, err)
	})
}

// TestFlattenOIDCKeepsZeroTimeouts covers a timeout of 0. OneLogin stores and
// returns it, but the read dropped it, so a configuration that set 0 saw it
// proposed on every plan.
func TestFlattenOIDCKeepsZeroTimeouts(t *testing.T) {
	got := Flatten(map[string]interface{}{
		"redirect_uri":                     "https://example.com/callback",
		"access_token_expiration_minutes":  float64(0),
		"refresh_token_expiration_minutes": float64(0),
	})
	assert.Equal(t, "0", got["access_token_expiration_minutes"])
	assert.Equal(t, "0", got["refresh_token_expiration_minutes"])

	// An app without them returns null, which stays out of state.
	got = Flatten(map[string]interface{}{
		"redirect_uri":                     "https://example.com/callback",
		"access_token_expiration_minutes":  nil,
		"refresh_token_expiration_minutes": nil,
	})
	assert.NotContains(t, got, "access_token_expiration_minutes")
	assert.NotContains(t, got, "refresh_token_expiration_minutes")
}
