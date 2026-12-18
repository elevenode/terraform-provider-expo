package graphql

import (
	"net/http"
	"time"

	"github.com/elevenode/terraform-provider-expo/internal/eas/internal/graphql/machinebox"
	"github.com/machinebox/graphql"
)

// requestTimeout bounds every request to the Expo GraphQL API, so a stalled
// connection fails instead of hanging the Terraform run forever.
const requestTimeout = 60 * time.Second

type VariableValue interface {
	~int | ~string | ~[]string
}

type GraphQL interface {
	Query(query string, variables map[string]any, response any) error
}

type graphQL struct {
	client machinebox.MachineboxGraphqlClient
	token  string
}

var _ GraphQL = (*graphQL)(nil)

func NewGraphQL(token string) GraphQL {
	client := graphql.NewClient(
		"https://api.expo.dev/graphql",
		graphql.WithHTTPClient(&http.Client{Timeout: requestTimeout}),
	)
	return &graphQL{
		client: client,
		token:  token,
	}
}
