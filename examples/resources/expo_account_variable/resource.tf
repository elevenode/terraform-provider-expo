# Account-level environment variable. It belongs to the account configured on
# the provider (account_name), so no app/account id is needed.
resource "expo_account_variable" "this" {
  name         = "API_KEY"
  value        = "my-api-key"
  visibility   = "SECRET"
  environments = ["production"]
}

# Write-only value (Terraform 1.11 or later): the secret is sent to EAS but is
# never stored in the plan or state. Bump value_wo_version to send a new value.
resource "expo_account_variable" "secret" {
  name             = "SENTRY_AUTH_TOKEN"
  value_wo         = var.sentry_auth_token
  value_wo_version = 1
  visibility       = "SECRET"
  environments     = ["production"]
}
