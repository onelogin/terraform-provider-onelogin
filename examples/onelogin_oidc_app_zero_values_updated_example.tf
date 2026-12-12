# Every value set to 0, which used to be dropped or not read back.
resource onelogin_oidc_apps zero_values {
  connector_id = 108419
  name         = "OIDC zero values acctest"

  configuration = {
    redirect_uri                     = "https://acctest.example.com/callback"
    oidc_application_type            = "0"
    token_endpoint_auth_method       = "0"
    access_token_expiration_minutes  = "0"
    refresh_token_expiration_minutes = "0"
  }
}
