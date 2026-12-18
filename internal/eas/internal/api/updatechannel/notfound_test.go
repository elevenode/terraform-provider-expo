package updatechannel

import (
	"errors"
	"testing"

	"github.com/elevenode/terraform-provider-expo/internal/eas/errs"
	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// queryErrorMock fails every query, to check that transport/GraphQL errors
// are passed through instead of being reported as not found.
func queryErrorMock() *graphql.GraphQLMock {
	m := &graphql.GraphQLMock{}
	m.On("Query", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("boom"))
	return m
}

func TestGetByNameNotFound(t *testing.T) {
	_, err := NewService(graphql.NewGraphQLMock(getResponse{})).GetByName(GetByNameData{AppId: "test-app-id", Name: "missing"})
	assert.ErrorIs(t, err, errs.ErrNotFound)
}

func TestGetByNameQueryErrorIsNotNotFound(t *testing.T) {
	_, err := NewService(queryErrorMock()).GetByName(GetByNameData{AppId: "test-app-id", Name: "production"})
	assert.Error(t, err)
	assert.False(t, errors.Is(err, errs.ErrNotFound))
}
