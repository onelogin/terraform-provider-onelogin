# No configuration block: OneLogin's defaults (oidc_application_type and the
# rest) are not managed here.
resource onelogin_oidc_apps no_configuration {
  connector_id = 108419
  name         = "OIDC without configuration acctest"
}
