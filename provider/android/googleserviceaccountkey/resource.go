package googleserviceaccountkey

import (
	"encoding/json"
	"strings"

	"github.com/elevenode/terraform-provider-expo/provider/android/googleserviceaccountkey/operations"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description: "Uploads a Google service account key (JSON key file) to the EAS account. " +
			"Use its `id` as `expo_android_app_credentials.google_service_account_key_id` for Play Store submissions. " +
			"To reference a key that is already in EAS, use the `expo_google_service_account_key` data source instead.",
		CreateContext: operations.ResourceCreate,
		ReadContext:   operations.ResourceRead,
		DeleteContext: operations.ResourceDelete,
		Schema: map[string]*schema.Schema{
			"id": {
				Description: "EAS Id of the Google Service Account Key",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"key_json": {
				Description:      "JSON contents of the Google service account key file, e.g. `file(\"service-account.json\")`. The key is stored in the Terraform state; use `key_json_wo` to keep it out. Exactly one of `key_json` or `key_json_wo` must be set.",
				Type:             schema.TypeString,
				Optional:         true,
				Sensitive:        true,
				ForceNew:         true,
				ValidateFunc:     validation.StringIsJSON,
				DiffSuppressFunc: jsonEqual,
				ExactlyOneOf:     []string{"key_json", "key_json_wo"},
			},
			"key_json_wo": {
				Description:  "Write-only alternative to `key_json`: the key is uploaded to EAS but never stored in the Terraform plan or state. Requires Terraform 1.11 or later and `key_json_wo_version`. Exactly one of `key_json` or `key_json_wo` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				WriteOnly:    true,
				ValidateFunc: validation.StringIsJSON,
				ExactlyOneOf: []string{"key_json", "key_json_wo"},
				RequiredWith: []string{"key_json_wo_version"},
			},
			"key_json_wo_version": {
				Description:  "Version of `key_json_wo`. Terraform cannot detect changes to a write-only argument, so change this number (e.g. increment it) to upload a new key. Changing it replaces the key.",
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				RequiredWith: []string{"key_json_wo"},
				ValidateFunc: validation.IntAtLeast(1),
			},
			"project_identifier": {
				Description: "GCP project id of the key (`project_id` in the JSON key file)",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"client_email": {
				Description: "Google Service Account Email",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"client_identifier": {
				Description: "Google Service Account Identifier",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"private_key_identifier": {
				Description: "Identifier of the private key (`private_key_id` in the JSON key file)",
				Type:        schema.TypeString,
				Computed:    true,
			},
		},
	}
}

// jsonEqual ignores formatting differences in the key JSON.
func jsonEqual(k, old, new string, d *schema.ResourceData) bool {
	if strings.TrimSpace(old) == "" || strings.TrimSpace(new) == "" {
		return strings.TrimSpace(old) == strings.TrimSpace(new)
	}
	var oldJSON, newJSON any
	if json.Unmarshal([]byte(old), &oldJSON) != nil || json.Unmarshal([]byte(new), &newJSON) != nil {
		return old == new
	}
	oldNorm, _ := json.Marshal(oldJSON)
	newNorm, _ := json.Marshal(newJSON)
	return string(oldNorm) == string(newNorm)
}
