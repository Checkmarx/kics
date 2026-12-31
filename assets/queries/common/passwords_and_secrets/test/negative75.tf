# "Generic Password" - 487f4be7-3fd9-4506-a07a-eae252180c08 - "Avoiding numeric comparisons in Terraform conditionals" allow rule test
# "Generic Password" - 487f4be7-3fd9-4506-a07a-eae252180c08 - "Avoiding Velocity template URLs without credentials" allow rule test
# "Generic Token"    - baee238e-1921-4801-9c3f-79ae1d7b2cbc - "Avoiding Okta recovery_email_token lifetime" allow rule test
variable "allowLoginWithOktaPassword" {
  type    = number
  default = 0
}

resource "okta_app_signon_policy_rule" "mfa" {
  name      = "negative75"
  policy_id = okta_app_signon_policy.policy.id
  priority  = var.allowLoginWithOktaPassword == 0 ? 2 : 3
}

resource "okta_app_signon_policy_rule" "password_only" {
  count     = var.allowLoginWithOktaPassword == 1 ? 1 : 0 # only when enabled
  name      = "negative75-password-only"
  policy_id = okta_app_signon_policy.policy.id
  priority  = 1
}

resource "okta_policy_password" "commented" {
  name                 = "negative75"
  recovery_email_token = 60 # token lifetime in minutes
}

resource "okta_policy_password" "plain" {
  name                 = "negative75-plain"
  recovery_email_token = 10080
}

resource "okta_email_customization" "forgot_password" {
  brand_id      = var.brand_id
  template_name = "ForgotPassword"
  language      = "en"
  subject       = "Account reset"
  body          = <<EOT
<html>
  <body>
    #set($resetPassword = "https://#{WebEnv}myaccount.${var.brandDomain}.com/Authentication/reset-password/$${recoveryToken}?u=$${user.profile.login}" )
    #set($resetPassword = "https://#{WebEnv}myaccount.example.com/Authentication/reset-password/$${recoveryToken}?u=$${user.profile.login}&association=Example" )
    <a href="$resetPassword">Reset</a>
  </body>
</html>
EOT
}
