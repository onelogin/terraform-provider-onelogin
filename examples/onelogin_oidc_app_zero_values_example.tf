# Non-zero values to start from.
resource onelogin_oidc_apps zero_values {
  connector_id = 108419
  name         = "OIDC zero values acctest"

  configuration = {
    redirect_uri                     = "https://acctest.example.com/callback"
    oidc_application_type            = "1"
    token_endpoint_auth_method       = "1"
    access_token_expiration_minutes  = "5"
    refresh_token_expiration_minutes = "5"
  }
}
