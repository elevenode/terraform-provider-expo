package accountvariable

import (
	"github.com/elevenode/terraform-provider-expo/provider/accountvariable/operations"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// Resource defines the expo_account_variable resource. Account environment
// variables belong to the account configured on the provider (account_name),
// so — unlike expo_app_variable — this resource takes no app/account id.
func Resource() *schema.Resource {
	return &schema.Resource{
		ReadContext:   operations.Read,
		CreateContext: operations.Create,
		UpdateContext: operations.Update,
		DeleteContext: operations.Delete,
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "The name of the account environment variable",
				Type:        schema.TypeString,
				Required:    true,
			},
			"id": {
				Description: "The id of the environment variable",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"value": {
				Description:  "The value of the account environment variable. The value is stored in the Terraform state; use `value_wo` to keep it out. Exactly one of `value` or `value_wo` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ExactlyOneOf: []string{"value", "value_wo"},
			},
			"value_wo": {
				Description:  "Write-only alternative to `value`: the value is sent to EAS but never stored in the Terraform plan or state. Requires Terraform 1.11 or later and `value_wo_version`. Exactly one of `value` or `value_wo` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				WriteOnly:    true,
				ExactlyOneOf: []string{"value", "value_wo"},
				RequiredWith: []string{"value_wo_version"},
			},
			"value_wo_version": {
				Description:  "Version of `value_wo`. Terraform cannot detect changes to a write-only argument, so change this number (e.g. increment it) to send a new `value_wo` to EAS.",
				Type:         schema.TypeInt,
				Optional:     true,
				RequiredWith: []string{"value_wo"},
				ValidateFunc: validation.IntAtLeast(1),
			},
			"visibility": {
				Description:  "The visibility of the account environment variable",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"PUBLIC", "SENSITIVE", "SECRET"}, false),
			},
			"environments": {
				Description: "The environments of the account environment variable",
				Type:        schema.TypeSet,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{"development", "preview", "production"}, true),
					StateFunc: func(val any) string {
						return strings.ToLower(val.(string))
					},
				},
				Required: true,
			},
		},
	}
}
