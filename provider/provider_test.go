package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("provider schema is invalid: %s", err)
	}
}

// Variable values can hold secrets, so they must be redacted in plan output.
func TestVariableValuesAreSensitive(t *testing.T) {
	resources := Provider().ResourcesMap
	for _, name := range []string{"expo_app_variable", "expo_account_variable"} {
		resource, ok := resources[name]
		if !ok {
			t.Fatalf("resource %s is not registered", name)
		}
		if !resource.Schema["value"].Sensitive {
			t.Errorf("%s.value must be Sensitive", name)
		}
	}
}

// Every write-only argument must be sensitive and come with a version argument
// that is a regular (stored) attribute.
func TestWriteOnlyArguments(t *testing.T) {
	writeOnly := map[string]map[string]string{
		"expo_app_variable":               {"value_wo": "value_wo_version"},
		"expo_account_variable":           {"value_wo": "value_wo_version"},
		"expo_google_service_account_key": {"key_json_wo": "key_json_wo_version"},
		"expo_android_app_credentials":    {"fcm_key_wo": "fcm_key_wo_version"},
		"expo_android_keystore": {
			"keystore_base64_wo":   "secrets_wo_version",
			"private_key_pem_wo":   "secrets_wo_version",
			"keystore_password_wo": "secrets_wo_version",
			"key_password_wo":      "secrets_wo_version",
		},
	}
	resources := Provider().ResourcesMap
	for name, attrs := range writeOnly {
		for attr, version := range attrs {
			s := resources[name].Schema[attr]
			if s == nil || !s.WriteOnly || !s.Sensitive {
				t.Errorf("%s.%s must be a sensitive write-only argument", name, attr)
			}
			if v := resources[name].Schema[version]; v == nil || v.WriteOnly {
				t.Errorf("%s.%s must be a regular argument", name, version)
			}
		}
	}
}

func TestVariableValueArguments(t *testing.T) {
	base := map[string]any{"name": "API_KEY", "visibility": "SECRET", "environments": []any{"production"}}
	cases := []struct {
		name    string
		extra   map[string]any
		wantErr bool
	}{
		{"value", map[string]any{"value": "v"}, false},
		{"value_wo", map[string]any{"value_wo": "v", "value_wo_version": 1}, false},
		{"neither", map[string]any{}, true},
		{"both", map[string]any{"value": "v", "value_wo": "v", "value_wo_version": 1}, true},
		{"value_wo without version", map[string]any{"value_wo": "v"}, true},
		{"version without value_wo", map[string]any{"value": "v", "value_wo_version": 1}, true},
	}
	resources := Provider().ResourcesMap
	for _, resourceName := range []string{"expo_app_variable", "expo_account_variable"} {
		for _, c := range cases {
			raw := map[string]any{}
			for k, v := range base {
				raw[k] = v
			}
			if resourceName == "expo_app_variable" {
				raw["app_id"] = "app-id"
			}
			for k, v := range c.extra {
				raw[k] = v
			}
			diags := resources[resourceName].Validate(terraform.NewResourceConfigRaw(raw))
			if diags.HasError() != c.wantErr {
				t.Errorf("%s/%s: got errors %v, want error: %v", resourceName, c.name, diags, c.wantErr)
			}
		}
	}
}

func TestKeystoreKeyArguments(t *testing.T) {
	cases := []struct {
		name    string
		raw     map[string]any
		wantErr bool
	}{
		{"keystore_base64", map[string]any{"keystore_base64": "a", "keystore_password": "p"}, false},
		{"write-only keystore", map[string]any{"keystore_base64_wo": "a", "keystore_password_wo": "p", "secrets_wo_version": 1}, false},
		{"write-only pem", map[string]any{"private_key_pem_wo": "k", "certificate_pem": "c", "keystore_password": "p", "secrets_wo_version": 1}, false},
		{"two key sources", map[string]any{"keystore_base64": "a", "keystore_base64_wo": "a", "keystore_password": "p", "secrets_wo_version": 1}, true},
		{"pem without certificate", map[string]any{"private_key_pem_wo": "k", "keystore_password": "p", "secrets_wo_version": 1}, true},
		{"certificate with keystore", map[string]any{"keystore_base64": "a", "certificate_pem": "c", "keystore_password": "p"}, true},
		{"no password", map[string]any{"keystore_base64": "a"}, true},
		{"write-only without version", map[string]any{"keystore_base64": "a", "keystore_password_wo": "p"}, true},
	}
	resource := Provider().ResourcesMap["expo_android_keystore"]
	for _, c := range cases {
		c.raw["key_alias"] = "upload"
		diags := resource.Validate(terraform.NewResourceConfigRaw(c.raw))
		if diags.HasError() != c.wantErr {
			t.Errorf("%s: got errors %v, want error: %v", c.name, diags, c.wantErr)
		}
	}
}
