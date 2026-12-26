package appcredentials

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elevenode/terraform-provider-expo/provider/android/appcredentials/operations"
	"github.com/hashicorp/go-cty/cty"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description:   "Android credentials for an EAS app: the Google service account key used for Play Store submissions, the FCM V1 push key, and the keystores used to sign builds.",
		ReadContext:   operations.Read,
		CreateContext: operations.Create,
		DeleteContext: operations.Delete,
		UpdateContext: operations.Update,
		CustomizeDiff: preventFCMMigration,
		Importer:      &schema.ResourceImporter{StateContext: operations.Import},
		Schema: map[string]*schema.Schema{
			"id": {
				Description: "EAS Android App Credential Id",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"app_id": {
				Description: "EAS App Id",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"identifier": {
				Description: "Identifier of the Android App",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"google_service_account_key_id": {
				Description: "EAS Id of the Google Service Account Key used for Play Store submissions. Use the `id` of an `expo_google_service_account_key` resource (to upload a key) or data source (to look up one already in EAS).",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
			},
			"fcm_google_service_account_key_id": {
				Description:   "EAS ID of an existing Google service account key for FCM V1. Changing the ID updates credentials in place. EAS cannot unset this key, so removing the argument keeps the current key. Conflicts with `fcm_key` and `fcm_key_wo`. To switch from either JSON input, first remove the credentials from state without destroying them and re-import them before using this ID.",
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"fcm_key", "fcm_key_wo"},
				ValidateFunc:  validation.StringIsNotEmpty,
			},
			"fcm_key": {
				Description:   "JSON contents of the Google service account key used for FCM V1 push notifications. The key is stored in the Terraform state; use `fcm_key_wo` to keep it out. Conflicts with `fcm_key_wo`.",
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				ForceNew:      true,
				ConflictsWith: []string{"fcm_key_wo"},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// If both are empty, they're equal
					if strings.TrimSpace(old) == "" && strings.TrimSpace(new) == "" {
						return true
					}

					// Try to parse as JSON and compare the normalized form
					var oldJSON, newJSON interface{}
					if err := json.Unmarshal([]byte(old), &oldJSON); err == nil {
						if err := json.Unmarshal([]byte(new), &newJSON); err == nil {
							// Re-marshal both to get normalized JSON
							oldNorm, _ := json.Marshal(oldJSON)
							newNorm, _ := json.Marshal(newJSON)
							return string(oldNorm) == string(newNorm)
						}
					}

					// Fallback: normalize whitespace by removing all whitespace and comparing
					oldNormalized := strings.Join(strings.Fields(old), "")
					newNormalized := strings.Join(strings.Fields(new), "")
					return oldNormalized == newNormalized
				},
			},
			"fcm_key_wo": {
				Description:   "Write-only alternative to `fcm_key`: the key is uploaded to EAS but never stored in the Terraform plan or state. Requires Terraform 1.11 or later and `fcm_key_wo_version`. Conflicts with `fcm_key`.",
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				WriteOnly:     true,
				ValidateFunc:  validation.StringIsJSON,
				ConflictsWith: []string{"fcm_key"},
				RequiredWith:  []string{"fcm_key_wo_version"},
			},
			"fcm_key_wo_version": {
				Description:  "Version of `fcm_key_wo`. Terraform cannot detect changes to a write-only argument, so change this number (e.g. increment it) to upload a new FCM key. Like a change to `fcm_key`, changing it replaces the app credentials.",
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				RequiredWith: []string{"fcm_key_wo"},
				ValidateFunc: validation.IntAtLeast(1),
			},
			"build_credentials": {
				Description: "EAS Android Build Credentials",
				Type:        schema.TypeList,
				Optional:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Description: "EAS Android Build Credential Id",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"keystore_id": {
							Description: "EAS Id of the Android Keystore, e.g. the `id` of an `expo_android_keystore` resource.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"name": {
							Description: "Name of the Android Build Credential",
							Type:        schema.TypeString,
							Required:    true,
						},
					},
				},
			},
		},
	}
}

// The computed ID may already match the configured ID. Only raw configuration
// distinguishes an explicit reference from the ID retained on legacy rotation.
func preventFCMMigration(_ context.Context, d *schema.ResourceDiff, _ any) error {
	oldJSON, _ := d.GetChange("fcm_key")
	oldVersion, _ := d.GetChange("fcm_key_wo_version")
	if oldJSON == "" && oldVersion == 0 {
		return nil
	}
	id, diags := d.GetRawConfigAt(cty.GetAttrPath("fcm_google_service_account_key_id"))
	if diags.HasError() {
		return fmt.Errorf("cannot determine whether an FCM key ID is configured")
	}
	if !id.IsNull() {
		return fmt.Errorf("switching from fcm_key or fcm_key_wo to fcm_google_service_account_key_id would replace Android credentials: remove them from state without destroying them and re-import before using the ID")
	}
	return nil
}
