# The login_url changed, and redirect_uri is still not set.
resource onelogin_oidc_apps no_redirect_uri {
  connector_id = 108419
  name         = "OIDC configuration acctest"

  configuration = {
    login_url = "https://acctest.example.com/start/v2"
  }
}
