# A QuickLink's only setting is url, so its configuration never comes back with
# a signature_algorithm.
resource onelogin_saml_apps quicklink {
  connector_id = 40802
  name         = "QuickLink configuration acctest"

  configuration = {
    url = "https://acctest.example.com/login"
  }
}
