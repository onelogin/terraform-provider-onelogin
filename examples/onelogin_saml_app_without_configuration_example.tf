# No configuration block: OneLogin's defaults (signature_algorithm and the rest)
# are not managed here.
resource onelogin_saml_apps no_configuration {
  connector_id = 45504
  name         = "SAML without configuration acctest"
}
