# The url changed.
resource onelogin_saml_apps quicklink {
  connector_id = 40802
  name         = "QuickLink configuration acctest"

  configuration = {
    url = "https://acctest.example.com/login/v2"
  }
}
