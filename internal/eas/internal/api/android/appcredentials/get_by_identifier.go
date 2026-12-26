package appcredentials

import (
	"fmt"

	"github.com/elevenode/terraform-provider-expo/internal/eas/errs"
)

type GetByIdentifierData struct {
	AppId      string
	Identifier string
}

func (service *service) GetByIdentifier(data GetByIdentifierData) (*Data, error) {
	var response getResponse
	if err := service.graphql.Query(getQuery, map[string]any{"appId": data.AppId}, &response); err != nil {
		return nil, err
	}
	if response.AppByAppId.Data == nil {
		return nil, fmt.Errorf("EAS app %s: %w", data.AppId, errs.ErrNotFound)
	}
	for _, item := range response.AppByAppId.Data {
		if item.App.Id == data.AppId && item.Identifier == data.Identifier {
			result := mapData(item)
			return &result, nil
		}
	}
	return nil, fmt.Errorf("Android credentials for %s in app %s: %w", data.Identifier, data.AppId, errs.ErrNotFound)
}
