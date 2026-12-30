# Near misses of the allow rules tested in negative75.tf, all of these must be flagged
# "Generic Password" - 487f4be7-3fd9-4506-a07a-eae252180c08
# "Generic Token"    - baee238e-1921-4801-9c3f-79ae1d7b2cbc
# "Password in URL"  - c4d3b58a-e6d4-450f-9340-04f1e702eaae
locals {
  db_login     = var.useDefaultPassword == 0 ? "exposed_value" : "other_value" # Generic Password
  numeric_pass = { password = "0 ? 2 : 3" }                                    # Generic Password
  auth_token   = 123456                                                        # Generic Token
}

resource "okta_policy_password" "policy" {
  name                 = "positive57"
  recovery_email_token = "a1b2c3d4e5f6" # Generic Token
}

resource "okta_email_customization" "forgot_password" {
  brand_id      = var.brand_id
  template_name = "ForgotPassword"
  language      = "en"
  subject       = "Account reset"
  body          = <<EOT
#set($resetPassword = "exposed_value")
#set($resetPassword = "https://admin:exposed_value@myaccount.example.com/reset")
EOT
}
