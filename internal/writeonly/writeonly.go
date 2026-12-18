// Package writeonly reads write-only resource arguments.
//
// Terraform (>= 1.11) never stores write-only arguments in plan or state, so
// ResourceData.Get always returns their zero value. Their value is only
// available from the raw configuration, during Create and Update.
package writeonly

import (
	"fmt"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceData is the part of *schema.ResourceData used by this package.
type ResourceData interface {
	Get(key string) any
	GetRawConfigAt(valPath cty.Path) (cty.Value, diag.Diagnostics)
}

var _ ResourceData = (*schema.ResourceData)(nil)

// String returns the configured value of the top-level write-only string
// argument attr, or "" when it is not set.
func String(d ResourceData, attr string) (string, diag.Diagnostics) {
	value, _, diags := lookup(d, attr)
	return value, diags
}

// StringOr returns the value of the write-only argument woAttr when it is set
// in the configuration, otherwise the value of the regular argument attr.
// It lets a resource accept a secret through either argument.
func StringOr(d ResourceData, woAttr, attr string) (string, diag.Diagnostics) {
	value, set, diags := lookup(d, woAttr)
	if diags.HasError() || set {
		return value, diags
	}
	regular, _ := d.Get(attr).(string)
	return regular, diags
}

func lookup(d ResourceData, attr string) (string, bool, diag.Diagnostics) {
	path := cty.GetAttrPath(attr)
	value, diags := d.GetRawConfigAt(path)
	if diags.HasError() {
		return "", false, diags
	}

	switch {
	case value.IsNull():
		return "", false, nil
	case !value.IsKnown():
		return "", false, errorDiag(attr, "The value is not known yet. Write-only arguments must be known during apply.")
	case !value.Type().Equals(cty.String):
		return "", false, errorDiag(attr, fmt.Sprintf("Expected a string, got %s.", value.Type().FriendlyName()))
	}

	return value.AsString(), true, nil
}

func errorDiag(attr, detail string) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity:      diag.Error,
		Summary:       fmt.Sprintf("Invalid write-only argument %q", attr),
		Detail:        detail,
		AttributePath: cty.GetAttrPath(attr),
	}}
}
