package app

import (
	"fmt"

	"github.com/elevenode/terraform-provider-expo/internal/eas/errs"
)

type getResponse struct {
	Data *Data `json:"appByAppId"`
}

const getQuery = `
	query App ($id: String!) {
    	appByAppId(appId: $id) {
        	id
       		name
        	slug
    	}
	}`

// Retrieves an App from EAS by it's id
func (service *service) Get(id string) (*Data, error) {
	variables := map[string]any{"id": id}

	var response getResponse
	err := service.graphql.Query(getQuery, variables, &response)
	if err != nil {
		return nil, err
	}

	if response.Data == nil {
		return nil, fmt.Errorf("couldn't find app with id %s: %w", id, errs.ErrNotFound)
	}

	return response.Data, nil
}

const getByFullNameQuery = `
	query App($fullName: String!) {
    app {
      byFullName(fullName: $fullName) {
        id
        name
        slug
      }
    }
	}
`

type app struct {
	Data *Data `json:"byFullName"`
}

type getByFullNameResponse struct {
	App *app `json:"app"`
}

// Retrieves an App from EAS by it's full name (@organization/app-slug)
func (service *service) GetByFullName(fullName string) (*Data, error) {
	variables := map[string]any{"fullName": fullName}

	var response getByFullNameResponse
	err := service.graphql.Query(getByFullNameQuery, variables, &response)
	if err != nil {
		return nil, err
	}

	if response.App == nil || response.App.Data == nil {
		return nil, fmt.Errorf("couldn't find app %s: %w", fullName, errs.ErrNotFound)
	}

	return response.App.Data, nil
}
