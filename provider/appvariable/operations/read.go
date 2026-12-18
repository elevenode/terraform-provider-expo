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

	input := eas.GetAppVariableData{
		Id:    d.Get("id").(string),
		AppId: d.Get("app_id").(string),
	}

	data, err := client.AppVariable.Get(input)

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
	if err := d.Set("name", data.Name); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	// With value_wo the value must stay out of state, so only the regular
	// value argument is refreshed from EAS.
	if _, writeOnly := d.GetOk("value_wo_version"); !writeOnly {
		if err := d.Set("value", data.Value); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}
	if err := d.Set("visibility", data.Visibility); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	variableType := data.Type
	if variableType == "" {
		variableType = "STRING"
	}
	if err := d.Set("type", variableType); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("file_name", data.FileName); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("environments", data.Environments); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("app_id", input.AppId); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
