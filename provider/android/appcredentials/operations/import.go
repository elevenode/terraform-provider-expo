package operations

import (
	"context"
	"fmt"
	"strings"

	"github.com/elevenode/terraform-provider-expo/internal/client"
	"github.com/elevenode/terraform-provider-expo/internal/eas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Import(ctx context.Context, d *schema.ResourceData, m any) ([]*schema.ResourceData, error) {
	appId, identifier, _ := strings.Cut(d.Id(), "/")
	if appId == "" || identifier == "" || strings.Contains(identifier, "/") {
		return nil, fmt.Errorf("invalid import id %q, expected <app_id>/<identifier>", d.Id())
	}
	data, err := m.(*client.EASClient).Android.AppCredentials.GetByIdentifier(eas.GetByIdentifierAndroidAppCredentialsData{AppId: appId, Identifier: identifier})
	if err != nil {
		return nil, fmt.Errorf("import Android credentials for app %s: %w", appId, err)
	}
	d.SetId(data.Id)
	if err := d.Set("app_id", appId); err != nil {
		return nil, err
	}
	if err := d.Set("identifier", identifier); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}
