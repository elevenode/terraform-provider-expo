package appidentifier

import (
	"errors"
	"testing"

	"github.com/elevenode/terraform-provider-expo/internal/eas/errs"
	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/graphql"
	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/utils"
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

func TestGetByIdentifierNotFound(t *testing.T) {
	gql := graphql.NewGraphQLMock(utils.AccountResponse[getResponse]{})
	_, err := NewService(gql).GetByIdentifier(GetByIdentifierData{Identifier: "com.example.missing", AccountId: "test-account-id"})
	assert.ErrorIs(t, err, errs.ErrNotFound)
}

func TestGetByIdentifierQueryErrorIsNotNotFound(t *testing.T) {
	_, err := NewService(queryErrorMock()).GetByIdentifier(GetByIdentifierData{Identifier: "com.example.app", AccountId: "test-account-id"})
	assert.Error(t, err)
	assert.False(t, errors.Is(err, errs.ErrNotFound))
}
