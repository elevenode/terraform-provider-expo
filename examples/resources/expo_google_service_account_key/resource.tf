resource "expo_google_service_account_key" "this" {
  key_json = file("${path.module}/play-service-account.json")
}

# Write-only key (Terraform 1.11 or later): the key is uploaded but never
# stored in the plan or state. Bump key_json_wo_version to upload a new key.
resource "expo_google_service_account_key" "write_only" {
  key_json_wo         = file("${path.module}/play-service-account.json")
  key_json_wo_version = 1
}
