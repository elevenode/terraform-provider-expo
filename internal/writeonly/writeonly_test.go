package writeonly

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

var testSchema = map[string]*schema.Schema{
	"value":    {Type: schema.TypeString, Optional: true, Sensitive: true},
	"value_wo": {Type: schema.TypeString, Optional: true, Sensitive: true, WriteOnly: true},
}

// resourceData builds ResourceData whose state holds value and whose raw
// configuration holds both arguments, as Terraform sends them during apply.
func resourceData(t *testing.T, value, valueWo cty.Value) *schema.ResourceData {
	t.Helper()
	attributes := map[string]string{}
	if !value.IsNull() {
		attributes["value"] = value.AsString()
	}
	resource := &schema.Resource{Schema: testSchema}
	return resource.Data(&terraform.InstanceState{
		ID:         "test-id",
		Attributes: attributes,
		RawConfig:  cty.ObjectVal(map[string]cty.Value{"value": value, "value_wo": valueWo}),
	})
}

func TestString(t *testing.T) {
	d := resourceData(t, cty.NullVal(cty.String), cty.StringVal("secret"))
	value, diags := String(d, "value_wo")
	assert.False(t, diags.HasError())
	assert.Equal(t, "secret", value)

	d = resourceData(t, cty.StringVal("classic"), cty.NullVal(cty.String))
	value, diags = String(d, "value_wo")
	assert.False(t, diags.HasError())
	assert.Equal(t, "", value)
}

func TestStringOr(t *testing.T) {
	d := resourceData(t, cty.NullVal(cty.String), cty.StringVal("secret"))
	value, diags := StringOr(d, "value_wo", "value")
	assert.False(t, diags.HasError())
	assert.Equal(t, "secret", value)

	d = resourceData(t, cty.StringVal("classic"), cty.NullVal(cty.String))
	value, diags = StringOr(d, "value_wo", "value")
	assert.False(t, diags.HasError())
	assert.Equal(t, "classic", value)

	// An empty write-only value is still the configured one.
	d = resourceData(t, cty.NullVal(cty.String), cty.StringVal(""))
	value, diags = StringOr(d, "value_wo", "value")
	assert.False(t, diags.HasError())
	assert.Equal(t, "", value)
}

func TestStringUnknown(t *testing.T) {
	d := resourceData(t, cty.NullVal(cty.String), cty.UnknownVal(cty.String))
	_, diags := String(d, "value_wo")
	assert.True(t, diags.HasError())
}

func TestStringWrongType(t *testing.T) {
	resource := &schema.Resource{Schema: map[string]*schema.Schema{
		"count_wo": {Type: schema.TypeInt, Optional: true, WriteOnly: true},
	}}
	d := resource.Data(&terraform.InstanceState{
		ID:        "test-id",
		RawConfig: cty.ObjectVal(map[string]cty.Value{"count_wo": cty.NumberIntVal(1)}),
	})
	_, diags := String(d, "count_wo")
	assert.True(t, diags.HasError())
}

// A path outside the configuration resolves to an unknown value.
func TestStringMissingAttribute(t *testing.T) {
	d := resourceData(t, cty.NullVal(cty.String), cty.StringVal("secret"))
	_, diags := String(d, "does_not_exist")
	assert.True(t, diags.HasError())
}
