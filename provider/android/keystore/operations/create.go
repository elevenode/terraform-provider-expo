package operations

import (
	"context"

	"github.com/elevenode/terraform-provider-expo/internal/client"
	"github.com/elevenode/terraform-provider-expo/internal/eas"
	"github.com/elevenode/terraform-provider-expo/internal/writeonly"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Create(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*client.EASClient)

	secrets := map[string]string{}
	for _, attr := range []string{"keystore_base64", "private_key_pem", "keystore_password", "key_password"} {
		value, valueDiags := writeonly.StringOr(d, attr+"_wo", attr)
		if valueDiags.HasError() {
			return valueDiags
		}
		secrets[attr] = value
	}

	keystoreBase64 := secrets["keystore_base64"]
	if keystoreBase64 == "" {
		built, err := jksFromPEM(
			secrets["private_key_pem"],
			d.Get("certificate_pem").(string),
			d.Get("key_alias").(string),
			secrets["keystore_password"],
			secrets["key_password"],
		)
		if err != nil {
			return diag.FromErr(err)
		}
		keystoreBase64 = built
	}

	input := eas.CreateAndroidKeystoreData{
		AccountId:        client.AccountId,
		KeystoreBase64:   keystoreBase64,
		KeystorePassword: secrets["keystore_password"],
		KeyAlias:         d.Get("key_alias").(string),
		KeyPassword:      secrets["key_password"],
	}

	data, err := client.Android.Keystore.Create(input)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(data.Id)

	fields := map[string]string{
		"md5_certificate_fingerprint":    data.Md5CertificateFingerprint,
		"sha1_certificate_fingerprint":   data.Sha1CertificateFingerprint,
		"sha256_certificate_fingerprint": data.Sha256CertificateFingerprint,
	}
	for key, value := range fields {
		if err := d.Set(key, value); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags
}
