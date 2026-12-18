package operations

import (
	"context"
	"github.com/elevenode/terraform-provider-expo/internal/client"

	"github.com/elevenode/terraform-provider-expo/internal/eas"
	"github.com/elevenode/terraform-provider-expo/internal/writeonly"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Update(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := m.(*client.EASClient)

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	value, diags := writeonly.StringOr(d, "value_wo", "value")
	if diags.HasError() {
		return diags
	}
	visibility := d.Get("visibility").(string)

	set := d.Get("environments").(*schema.Set).List()

	var environments []string
	for _, v := range set {
		str := v.(string)
		environments = append(environments, str)
	}

	input := eas.UpdateAppVariableData{
		Id:           id,
		Name:         name,
		Value:        value,
		Visibility:   visibility,
		Environments: environments,
		Type:         d.Get("type").(string),
		FileName:     d.Get("file_name").(string),
	}

	data, err := client.AppVariable.Update(input)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(data.Id)

	return diags
}
