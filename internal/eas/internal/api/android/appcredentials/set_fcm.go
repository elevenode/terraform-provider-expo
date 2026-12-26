package appcredentials

import "fmt"

type SetFCMKeyData struct {
	Id    string
	KeyId string
}

type setFCMResponse struct {
	AndroidAppCredentials struct {
		Result objWithId `json:"setGoogleServiceAccountKeyForFcmV1"`
	} `json:"androidAppCredentials"`
}

const setFCMQuery = `mutation ($id: ID!, $googleServiceAccountKeyId: ID!) {
  androidAppCredentials {
    setGoogleServiceAccountKeyForFcmV1(id: $id, googleServiceAccountKeyId: $googleServiceAccountKeyId) { id }
  }
}`

func (service *service) SetFCMKey(input SetFCMKeyData) (*string, error) {
	var response setFCMResponse
	err := service.graphql.Query(setFCMQuery, map[string]any{"id": input.Id, "googleServiceAccountKeyId": input.KeyId}, &response)
	if err != nil {
		return nil, err
	}
	id := response.AndroidAppCredentials.Result.Id
	if id != input.Id {
		return nil, fmt.Errorf("EAS did not confirm the FCM key update for Android credentials %s", input.Id)
	}
	return &id, nil
}
