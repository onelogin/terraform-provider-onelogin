# configuration does not need redirect_uri. Left out, the app's redirect URIs
# are left alone.
resource onelogin_oidc_apps no_redirect_uri {
  connector_id = 108419
  name         = "OIDC configuration acctest"

  configuration = {
    login_url = "https://acctest.example.com/start"
  }
}
