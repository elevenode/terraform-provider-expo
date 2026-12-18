package keystore

import (
	"github.com/elevenode/terraform-provider-expo/provider/android/keystore/operations"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// keySources are the arguments that supply the key: exactly one must be set.
var keySources = []string{"keystore_base64", "private_key_pem", "keystore_base64_wo", "private_key_pem_wo"}

const writeOnlyNote = "Requires Terraform 1.11 or later and `secrets_wo_version`."

func Resource() *schema.Resource {
	return &schema.Resource{
		Description: "Uploads an Android upload/signing keystore to the EAS account. Reference its `id` from `expo_android_app_credentials.build_credentials.keystore_id`. " +
			"EAS has no API to read a keystore back by id, so changes made outside Terraform are not detected; every argument forces a new keystore. " +
			"Use the `_wo` arguments (Terraform 1.11 or later) to keep the keystore and its passwords out of the Terraform state.",
		CreateContext: operations.Create,
		ReadContext:   operations.Read,
		DeleteContext: operations.Delete,
		Schema: map[string]*schema.Schema{
			"id": {
				Description: "EAS Id of the Android Keystore",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"keystore_base64": {
				Description:  "Base64-encoded keystore file (`.jks` / `.keystore`), e.g. `filebase64(\"release.jks\")`. Exactly one of `keystore_base64`, `private_key_pem`, `keystore_base64_wo` or `private_key_pem_wo` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ForceNew:     true,
				ExactlyOneOf: keySources,
			},
			"keystore_base64_wo": {
				Description:  "Write-only alternative to `keystore_base64`, never stored in the Terraform plan or state. " + writeOnlyNote,
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				WriteOnly:    true,
				ExactlyOneOf: keySources,
				RequiredWith: []string{"secrets_wo_version"},
			},
			"private_key_pem": {
				Description:  "Private key in PEM format (PKCS#8, PKCS#1 RSA or EC), e.g. `tls_private_key.upload.private_key_pem`. The provider builds a JKS keystore holding it under `key_alias`. Requires `certificate_pem`.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ForceNew:     true,
				ExactlyOneOf: keySources,
				RequiredWith: []string{"certificate_pem"},
			},
			"private_key_pem_wo": {
				Description:  "Write-only alternative to `private_key_pem`, never stored in the Terraform plan or state. Requires `certificate_pem`. " + writeOnlyNote,
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				WriteOnly:    true,
				ExactlyOneOf: keySources,
				RequiredWith: []string{"certificate_pem", "secrets_wo_version"},
			},
			"certificate_pem": {
				Description:   "Signing certificate in PEM format for `private_key_pem` / `private_key_pem_wo`, e.g. `tls_self_signed_cert.upload.cert_pem`.",
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"keystore_base64", "keystore_base64_wo"},
			},
			"keystore_password": {
				Description:  "Password of the keystore. Exactly one of `keystore_password` or `keystore_password_wo` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ForceNew:     true,
				ExactlyOneOf: []string{"keystore_password", "keystore_password_wo"},
			},
			"keystore_password_wo": {
				Description:  "Write-only alternative to `keystore_password`, never stored in the Terraform plan or state. " + writeOnlyNote,
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				WriteOnly:    true,
				ExactlyOneOf: []string{"keystore_password", "keystore_password_wo"},
				RequiredWith: []string{"secrets_wo_version"},
			},
			"key_alias": {
				Description: "Alias of the signing key inside the keystore. With `private_key_pem`, the alias written into the generated keystore (JKS aliases are lower case).",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"key_password": {
				Description:   "Password of the signing key. Omit if it is the same as the keystore password.",
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				ForceNew:      true,
				ConflictsWith: []string{"key_password_wo"},
			},
			"key_password_wo": {
				Description:   "Write-only alternative to `key_password`, never stored in the Terraform plan or state. " + writeOnlyNote,
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				WriteOnly:     true,
				ConflictsWith: []string{"key_password"},
				RequiredWith:  []string{"secrets_wo_version"},
			},
			"secrets_wo_version": {
				Description:  "Version of the `_wo` arguments. Terraform cannot detect changes to write-only arguments, so change this number (e.g. increment it) to upload a new keystore from them. Changing it replaces the keystore.",
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"md5_certificate_fingerprint": {
				Description: "MD5 fingerprint of the signing certificate.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"sha1_certificate_fingerprint": {
				Description: "SHA-1 fingerprint of the signing certificate (e.g. for registering the app in Firebase).",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"sha256_certificate_fingerprint": {
				Description: "SHA-256 fingerprint of the signing certificate.",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}
