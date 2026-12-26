package operations

import (
	"context"
	"errors"
	"github.com/elevenode/terraform-provider-expo/internal/client"

	"github.com/elevenode/terraform-provider-expo/internal/eas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Read(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*client.EASClient)

	input := eas.GetAndroidAppCredentialsData{
		Id:    d.Get("id").(string),
		AppId: d.Get("app_id").(string),
	}

	data, err := client.Android.AppCredentials.Get(input)

	if errors.Is(err, eas.ErrNotFound) {
		// Deleted outside Terraform: drop it from state so the next plan recreates it.
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(data.Id)

	if err := d.Set("id", data.Id); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("app_id", data.AppId); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("identifier", data.Identifier); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("google_service_account_key_id", data.GoogleServiceAccountKeyId); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("fcm_google_service_account_key_id", data.FCMKeyId); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	// Import and ID references must never populate the ForceNew JSON argument.
	if _, managed := d.GetOk("fcm_key"); managed {
		if err := d.Set("fcm_key", data.FCMKey); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	buildCredentials := []map[string]any{}
	for _, buildCredential := range data.BuildCredentials {
		buildCredentialMap := map[string]any{
			"id":          buildCredential.Id,
			"name":        buildCredential.Name,
			"keystore_id": buildCredential.KeystoreId,
		}
		buildCredentials = append(buildCredentials, buildCredentialMap)
	}

	if err := d.Set("build_credentials", buildCredentials); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
