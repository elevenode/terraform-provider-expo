resource "expo_android_keystore" "release" {
  keystore_base64   = filebase64("${path.module}/release.jks")
  keystore_password = var.keystore_password
  key_alias         = "upload"
  key_password      = var.key_password
}

# Or let the provider build the keystore from a key and certificate.
resource "tls_private_key" "upload" {
  algorithm = "RSA"
  rsa_bits  = 2048
}

resource "tls_self_signed_cert" "upload" {
  private_key_pem       = tls_private_key.upload.private_key_pem
  validity_period_hours = 24 * 365 * 30
  allowed_uses          = ["digital_signature"]

  subject {
    common_name = "My App"
  }
}

resource "expo_android_keystore" "generated" {
  private_key_pem   = tls_private_key.upload.private_key_pem
  certificate_pem   = tls_self_signed_cert.upload.cert_pem
  keystore_password = var.keystore_password
  key_alias         = "upload"
}

output "release_sha1" {
  value = expo_android_keystore.release.sha1_certificate_fingerprint
}
