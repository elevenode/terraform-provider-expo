package appcredentials

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/elevenode/terraform-provider-expo/internal/client"
	"github.com/elevenode/terraform-provider-expo/internal/eas"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

type exchange struct {
	operation string
	variables map[string]any
	body      string
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Expect exactly these requests, in order, including all IDs.
func fakeEAS(t *testing.T, requests ...exchange) *client.EASClient {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old; require.Empty(t, requests) })
	http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
		var q struct {
			Query     string
			Variables map[string]any
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&q))
		require.NotEmpty(t, requests, q.Query)
		next := requests[0]
		requests = requests[1:]
		require.Contains(t, q.Query, next.operation)
		require.Equal(t, next.variables, q.Variables)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(next.body))}, nil
	})
	return &client.EASClient{EASClient: *eas.NewEASClient("test")}
}

func attach(key string) exchange {
	return exchange{"setGoogleServiceAccountKeyForFcmV1", map[string]any{"id": "credentials", "googleServiceAccountKeyId": key}, `{"data":{"androidAppCredentials":{"setGoogleServiceAccountKeyForFcmV1":{"id":"credentials"}}}}`}
}

func createCredentials() exchange {
	return exchange{
		"createAndroidAppCredentials",
		map[string]any{"appId": "app", "identifier": "com.example", "googleServiceAccountKeyId": nil},
		`{"data":{"androidAppCredentials":{"createAndroidAppCredentials":{"id":"credentials","app":{"id":"app"},"applicationIdentifier":"com.example"}}}}`,
	}
}
func TestCreateWithKeyID(t *testing.T) {
	create := createCredentials()
	for _, key := range []string{"key", "", "denied"} {
		t.Run("key="+key, func(t *testing.T) {
			calls := []exchange{create}
			cfg := map[string]any{"app_id": "app", "identifier": "com.example"}
			if key != "" {
				call := attach(key)
				if key == "denied" {
					cfg["build_credentials"] = []any{map[string]any{"name": "release", "keystore_id": "signing"}}
					call.body = `{"errors":[{"message":"denied"}]}`
				}
				calls = append(calls, call)
				cfg[fcmID] = key
			}
			c := fakeEAS(t, calls...)
			r := Resource()
			config := terraform.NewResourceConfigRaw(cfg)
			diff, err := r.Diff(t.Context(), nil, config, c)
			require.NoError(t, err)
			diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"fcm_key_wo": cty.NullVal(cty.String)})
			state, diags := r.Apply(t.Context(), nil, diff, c)
			if key == "denied" {
				require.True(t, diags.HasError())
				require.Contains(t, diags[0].Summary, "denied")
				require.Equal(t, "credentials", state.ID)
				require.Empty(t, state.Attributes[fcmID])
				return
			}
			require.Empty(t, diags)
			require.Equal(t, "credentials", state.ID)
			require.Equal(t, key, state.Attributes[fcmID])
		})
	}
}

func TestUpdateFCM(t *testing.T) {
	for _, tc := range []struct {
		name, old, key    string
		fail, changeBuild bool
	}{
		{"attach", "", "new", false, false},
		{"rotate", "previous", "new", false, false},
		{"failed", "previous", "new", true, false},
		{"rotate with build", "previous", "new", false, true},
		{"denied with build", "previous", "new", true, true},
		{"keep", "previous", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []exchange
			if tc.key != "" {
				calls = append(calls, attach(tc.key))
			}
			if tc.fail {
				calls[0].body = `{"errors":[{"message":"denied"}]}`
			} else if tc.changeBuild {
				calls = append(calls, exchange{"deleteAndroidAppBuildCredentials", map[string]any{"id": "build"}, `{"data":{"androidAppBuildCredentials":{"deleteAndroidAppBuildCredentials":{"id":"build"}}}}`},
					exchange{"createAndroidAppBuildCredentials", map[string]any{"appCredentialsId": "credentials", "keystoreId": "replacement", "name": "release"},
						`{"data":{"androidAppBuildCredentials":{"createAndroidAppBuildCredentials":{"id":"new-build","name":"release","androidKeystore":{"id":"replacement"}}}}}`})
			}
			c := fakeEAS(t, calls...)
			r := Resource()
			d := r.Data(nil)
			d.SetId("credentials")
			build := []any{map[string]any{"name": "release", "keystore_id": "signing"}}
			cfg := map[string]any{"app_id": "app", "identifier": "com.example", "build_credentials": build}
			for k, v := range cfg {
				require.NoError(t, d.Set(k, v))
			}
			require.NoError(t, d.Set("build_credentials", []any{map[string]any{"name": "release", "keystore_id": "signing", "id": "build"}}))
			require.NoError(t, d.Set(fcmID, tc.old))
			if tc.changeBuild {
				cfg["build_credentials"] = []any{map[string]any{"name": "release", "keystore_id": "replacement"}}
			}
			if tc.key != "" {
				cfg[fcmID] = tc.key
			}
			diff, err := r.Diff(t.Context(), d.State(), terraform.NewResourceConfigRaw(cfg), c)
			require.NoError(t, err)
			if tc.key == "" {
				require.True(t, diff.Empty())
				return
			}
			require.False(t, diff.RequiresNew())
			state, diags := r.Apply(t.Context(), d.State(), diff, c)
			expected := tc.key
			if tc.fail {
				require.True(t, diags.HasError())
				require.Contains(t, diags[0].Summary, "denied")
				expected = tc.old
			} else {
				require.Empty(t, diags)
			}
			require.Equal(t, expected, state.Attributes[fcmID])
			require.Equal(t, "credentials", state.ID)
			buildID, keystoreID := "build", "signing"
			if tc.changeBuild && !tc.fail {
				buildID, keystoreID = "new-build", "replacement"
			}
			require.Equal(t, buildID, state.Attributes["build_credentials.0.id"])
			require.Equal(t, keystoreID, state.Attributes["build_credentials.0.keystore_id"])
		})
	}
}

func list(app string) exchange {
	return exchange{"appByAppId", map[string]any{"appId": app}, `{"data":{"appByAppId":{"androidAppCredentials":[
 {"id":"decoy","app":{"id":"other"},"applicationIdentifier":"com.example"},
 {"id":"dev","app":{"id":"app"},"applicationIdentifier":"com.example.dev"},
 {"id":"credentials","app":{"id":"app"},"applicationIdentifier":"com.example","googleServiceAccountKeyForSubmissions":{"id":"play"},"googleServiceAccountKeyForFcmV1":{"id":"external","keyJson":"remote"}}
 ]}}}`}
}

func TestRefreshFCM(t *testing.T) {
	for _, tc := range []struct {
		name, legacy string
		wo           bool
	}{
		{"drift", "", false},
		{"legacy", "local", false},
		{"write-only", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Resource()
			d := r.Data(nil)
			d.SetId("credentials")
			require.NoError(t, d.Set("app_id", "app"))
			require.NoError(t, d.Set(fcmID, "previous"))
			require.NoError(t, d.Set("fcm_key", tc.legacy))
			if tc.wo {
				require.NoError(t, d.Set("fcm_key_wo_version", 1))
			}
			require.Empty(t, r.ReadContext(t.Context(), d, fakeEAS(t, list("app"))))
			if tc.legacy == "" {
				require.Empty(t, d.Get("fcm_key"))
			} else {
				require.Equal(t, "remote", d.Get("fcm_key"))
			}
			require.Equal(t, "external", d.Get(fcmID))
		})
	}
}

func TestImport(t *testing.T) {
	for _, tc := range []struct {
		id, message string
		calls       []exchange
	}{
		{"app/com.example", "", []exchange{list("app"), list("app")}},
		{"app/com.error", "unavailable", []exchange{{"appByAppId", map[string]any{"appId": "app"}, `{"errors":[{"message":"unavailable"}]}`}}},
		{"app/com.missing", "Android credentials for com.missing", []exchange{list("app")}},
		{"missing/com.example", "EAS app missing: not found", []exchange{{"appByAppId", map[string]any{"appId": "missing"}, `{"data":{"appByAppId":null}}`}}},
		{"bad", "<app_id>/<identifier>", nil},
		{"/pkg", "<app_id>/<identifier>", nil},
		{"app/", "<app_id>/<identifier>", nil},
		{"app/pkg/extra", "<app_id>/<identifier>", nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			r := Resource()
			require.NotNil(t, r.Importer)
			d := r.Data(nil)
			d.SetId(tc.id)
			c := fakeEAS(t, tc.calls...)
			states, err := r.Importer.StateContext(t.Context(), d, c)
			if tc.message != "" {
				require.ErrorContains(t, err, tc.message)
				return
			}
			require.NoError(t, err)
			require.Len(t, states, 1)
			require.Equal(t, "credentials", states[0].Id())
			require.Equal(t, "app", states[0].Get("app_id"))
			require.Equal(t, "com.example", states[0].Get("identifier"))
			require.Empty(t, r.ReadContext(t.Context(), states[0], c))
			require.Empty(t, states[0].Get("fcm_key"))
			state := states[0].State()
			state.RawConfig = cty.ObjectVal(map[string]cty.Value{fcmID: cty.StringVal("new")})
			cfg := terraform.NewResourceConfigRaw(map[string]any{"app_id": "app", "identifier": "com.example", "google_service_account_key_id": "play", fcmID: "new"})
			diff, err := r.Diff(t.Context(), state, cfg, c)
			require.NoError(t, err)
			require.False(t, diff.RequiresNew())
			require.Equal(t, "new", diff.Attributes[fcmID].New)
		})
	}
}

func TestBuildOnlyUpdateKeepsFCM(t *testing.T) {
	c := fakeEAS(t, exchange{
		"createAndroidAppBuildCredentials",
		map[string]any{"appCredentialsId": "credentials", "keystoreId": "signing", "name": "release"},
		`{"data":{"androidAppBuildCredentials":{"createAndroidAppBuildCredentials":{"id":"build","name":"release","androidKeystore":{"id":"signing"}}}}}`,
	})
	r := Resource()
	d := r.Data(nil)
	d.SetId("credentials")
	require.NoError(t, d.Set(fcmID, "current"))
	require.NoError(t, d.Set("app_id", "app"))
	require.NoError(t, d.Set("identifier", "com.example"))
	cfg := terraform.NewResourceConfigRaw(map[string]any{"app_id": "app", "identifier": "com.example",
		"build_credentials": []any{map[string]any{"name": "release", "keystore_id": "signing"}}})
	diff, err := r.Diff(t.Context(), d.State(), cfg, c)
	require.NoError(t, err)
	state, diags := r.Apply(t.Context(), d.State(), diff, c)
	require.Empty(t, diags)
	require.Equal(t, "current", state.Attributes[fcmID])
	require.Equal(t, "build", state.Attributes["build_credentials.0.id"])
}

func TestCreateFCMUpload(t *testing.T) {
	for _, field := range []string{"fcm_key", "fcm_key_wo"} {
		t.Run(field, func(t *testing.T) {
			c := fakeEAS(t, createCredentials(), exchange{"createFcmV1Credential", map[string]any{"appCredentialsId": "credentials", "keyJson": "{}"},
				`{"data":{"androidAppCredentials":{"createFcmV1Credential":{"googleServiceAccountKeyForFcmV1":{"id":"external","keyJson":"{}"}}}}}`}, list("app"))
			cfg := map[string]any{"app_id": "app", "identifier": "com.example"}
			wo := cty.NullVal(cty.String)
			if field == "fcm_key" {
				cfg[field] = "{}"
			} else {
				cfg["fcm_key_wo_version"] = 1
				wo = cty.StringVal("{}")
			}
			r := Resource()
			diff, err := r.Diff(t.Context(), nil, terraform.NewResourceConfigRaw(cfg), c)
			require.NoError(t, err)
			diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"fcm_key_wo": wo})
			state, diags := r.Apply(t.Context(), nil, diff, c)
			require.Empty(t, diags)
			require.Equal(t, "external", state.Attributes[fcmID])
			d := r.Data(state)
			require.Empty(t, r.ReadContext(t.Context(), d, c))
			require.Equal(t, "external", d.Get(fcmID))
			if field == "fcm_key_wo" {
				require.Empty(t, state.Attributes["fcm_key"])
				require.Empty(t, d.Get("fcm_key"))
			}
		})
	}
}
