package onelogin

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/onelogin/onelogin-go-sdk/v4/pkg/onelogin"
)

// appStubClient is a real SDK client whose API answers GET
// /api/2/apps/1 with appBody.
func appStubClient(t *testing.T, appBody string) *onelogin.OneloginSDK {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/auth/oauth2/v2/token":
			io.WriteString(w, `{"access_token":"x","token_type":"bearer","expires_in":36000}`)
		case "/api/2/apps/1":
			io.WriteString(w, appBody)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	t.Setenv("ONELOGIN_API_URL", srv.URL)
	t.Setenv("ONELOGIN_SUBDOMAIN", "test")
	t.Setenv("ONELOGIN_CLIENT_ID", "id")
	t.Setenv("ONELOGIN_CLIENT_SECRET", "secret")
	client, err := onelogin.NewOneloginSDK()
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	return client
}

// What GET /api/2/apps/<id> returns for a QuickLink (connector 40802) on a
// test tenant, trimmed: configuration has url and no signature_algorithm.
const quickLinkAppBody = `{"id":1,"name":"QuickLink","connector_id":40802,"auth_method":0,"configuration":{"url":"https://example.com/login"},"parameters":null,"sso":{}}`

// samlAppReadFrom runs samlAppRead for app 1 starting from a state whose
// configuration is prior.
func samlAppReadFrom(t *testing.T, appBody string, prior map[string]interface{}) map[string]interface{} {
	t.Helper()

	d := SAMLApps().Data(&terraform.InstanceState{ID: "1"})
	if err := d.Set("configuration", prior); err != nil {
		t.Fatal(err)
	}
	if diags := samlAppRead(context.Background(), d, appStubClient(t, appBody)); diags.HasError() {
		t.Fatalf("read: %s", diags[0].Summary)
	}
	return d.Get("configuration").(map[string]interface{})
}

// #285: the read after an apply recorded an empty configuration for a
// QuickLink, so every plan proposed url again.
func TestSAMLAppReadQuickLinkConfiguration(t *testing.T) {
	got := samlAppReadFrom(t, quickLinkAppBody, map[string]interface{}{"url": "https://example.com/old"})

	if len(got) != 1 || got["url"] != "https://example.com/login" {
		t.Errorf("configuration = %v, want only url = https://example.com/login", got)
	}
}

// No configuration block. Recording what the API returned was a removal
// every plan proposed and every apply's read put back.
func TestSAMLAppReadWithoutConfigurationBlock(t *testing.T) {
	samlApp := `{"id":1,"name":"SAML","connector_id":45504,"configuration":{"signature_algorithm":"SHA-1","audience":"https://example.com/metadata"},"parameters":null,"sso":{}}`

	if got := samlAppReadFrom(t, samlApp, map[string]interface{}{}); len(got) != 0 {
		t.Errorf("configuration = %v, want empty", got)
	}
}

// importThenRead imports app 1 through the resource's own importer, then runs
// read from the imported state, the way Terraform does.
func importThenRead(t *testing.T, res *schema.Resource, read schema.ReadContextFunc, client *onelogin.OneloginSDK) map[string]interface{} {
	t.Helper()

	// An importer without StateContext is a passthrough, as in the SDK.
	importer := res.Importer.StateContext
	if importer == nil {
		importer = schema.ImportStatePassthroughContext
	}
	imported, err := importer(context.Background(), res.Data(&terraform.InstanceState{ID: "1"}), client)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(imported) != 1 {
		t.Fatalf("import returned %d resources, want 1", len(imported))
	}

	d := res.Data(imported[0].State())
	if diags := read(context.Background(), d, client); diags.HasError() {
		t.Fatalf("read: %s", diags[0].Summary)
	}
	return d.Get("configuration").(map[string]interface{})
}

// Import writes the whole configuration, so the read that follows keeps it.
// It used to rely on the read treating an empty state as an import, and
// recorded nothing for a QuickLink.
func TestSAMLAppImportConfiguration(t *testing.T) {
	got := importThenRead(t, SAMLApps(), samlAppRead, appStubClient(t, quickLinkAppBody))

	if len(got) != 1 || got["url"] != "https://example.com/login" {
		t.Errorf("configuration = %v, want only url = https://example.com/login", got)
	}
}

const oidcAppBody = `{"id":1,"name":"OIDC","connector_id":108419,"configuration":{"redirect_uri":"https://example.com/callback","include_amr_claims":false,"oidc_application_type":0,"token_endpoint_auth_method":0},"parameters":null,"sso":{"client_id":"abc"}}`

// No configuration block: the read recorded include_amr_claims,
// oidc_application_type and token_endpoint_auth_method, and every plan
// proposed removing them.
func TestOIDCAppReadWithoutConfigurationBlock(t *testing.T) {
	d := OIDCApps().Data(&terraform.InstanceState{ID: "1"})
	if diags := oidcAppRead(context.Background(), d, appStubClient(t, oidcAppBody)); diags.HasError() {
		t.Fatalf("read: %s", diags[0].Summary)
	}

	if got := d.Get("configuration").(map[string]interface{}); len(got) != 0 {
		t.Errorf("configuration = %v, want empty", got)
	}
}

func TestOIDCAppImportConfiguration(t *testing.T) {
	got := importThenRead(t, OIDCApps(), oidcAppRead, appStubClient(t, oidcAppBody))

	want := map[string]interface{}{
		"redirect_uri":               "https://example.com/callback",
		"include_amr_claims":         "false",
		"oidc_application_type":      "0",
		"token_endpoint_auth_method": "0",
	}
	if len(got) != len(want) {
		t.Fatalf("configuration = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("configuration[%q] = %v, want %v", k, got[k], v)
		}
	}
}

func TestAppImportRejectsNonNumericID(t *testing.T) {
	res := SAMLApps()
	if _, err := res.Importer.StateContext(context.Background(), res.Data(&terraform.InstanceState{ID: "abc"}), (*onelogin.OneloginSDK)(nil)); err == nil {
		t.Error("expected an error for a non-numeric ID")
	}
}
