package appcredentials

import (
	"testing"

	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/graphql"
	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/utils"
	"github.com/stretchr/testify/require"
)

func TestSetFCMKey(t *testing.T) {
	var response setFCMResponse
	response.AndroidAppCredentials.Result.Id = "credentials"
	utils.Test(t, utils.TestConfig[SetFCMKeyData, string, setFCMResponse, Service]{
		NewServiceFunction: NewService,
		FunctionUnderTest:  "SetFCMKey",
		Input:              &SetFCMKeyData{Id: "credentials", KeyId: "key"},
		MockResponse:       response,
		ExpectedQuery: `mutation ($id: ID!, $googleServiceAccountKeyId: ID!) {
  androidAppCredentials {
    setGoogleServiceAccountKeyForFcmV1(id: $id, googleServiceAccountKeyId: $googleServiceAccountKeyId) { id }
  }
}`,
		ExpectedVariables: map[string]any{"id": "credentials", "googleServiceAccountKeyId": "key"},
		ExpectedData:      new("credentials"),
	})
}

func TestSetFCMKeyMissingConfirmation(t *testing.T) {
	_, err := NewService(graphql.NewGraphQLMock(setFCMResponse{})).SetFCMKey(SetFCMKeyData{Id: "credentials", KeyId: "key"})
	require.ErrorContains(t, err, "did not confirm")
}

func TestSetFCMKeyWrongConfirmation(t *testing.T) {
	var response setFCMResponse
	response.AndroidAppCredentials.Result.Id = "other"
	_, err := NewService(graphql.NewGraphQLMock(response)).SetFCMKey(SetFCMKeyData{Id: "credentials", KeyId: "key"})
	require.ErrorContains(t, err, "did not confirm")
}
