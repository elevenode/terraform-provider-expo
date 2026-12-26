package appcredentials

import (
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"testing"

	"github.com/stretchr/testify/require"
)

const fcmID = "fcm_google_service_account_key_id"

func TestFCMKeyReference(t *testing.T) {
	field := Resource().Schema[fcmID]
	require.NotNil(t, field)
	require.True(t, field.Optional)
	require.True(t, field.Computed)
	require.False(t, field.ForceNew)
	require.ElementsMatch(t, []string{"fcm_key", "fcm_key_wo"}, field.ConflictsWith)
}

func TestEmptyKeyID(t *testing.T) {
	_, errs := Resource().Schema[fcmID].ValidateFunc("", fcmID)
	require.NotEmpty(t, errs)
}

func TestFCMPlan(t *testing.T) {
	for _, tc := range []struct {
		name, initialID, legacy string
		old, next               any
		id                      cty.Value
		refuse, replace         bool
	}{
		{"json same", "current", "fcm_key", "{}", nil, cty.StringVal("current"), true, false},
		{"json changed", "current", "fcm_key", "{}", nil, cty.StringVal("new"), true, false},
		{"write-only same", "current", "fcm_key_wo_version", 1, nil, cty.StringVal("current"), true, false},
		{"write-only changed", "current", "fcm_key_wo_version", 1, nil, cty.StringVal("new"), true, false},
		{"unknown ID", "current", "fcm_key", "{}", nil, cty.UnknownVal(cty.String), true, false},
		{"rotate json", "current", "fcm_key", "{}", `{"changed":true}`, cty.NullVal(cty.String), false, true},
		{"rotate write-only", "current", "fcm_key_wo_version", 1, 2, cty.NullVal(cty.String), false, true},
		{"attach ID only", "", "", nil, nil, cty.StringVal("new"), false, false},
		{"rotate ID only", "current", "", nil, nil, cty.StringVal("new"), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Resource()
			d := r.Data(nil)
			d.SetId("credentials")
			cfg := map[string]any{"app_id": "app", "identifier": "com.example"}
			for k, v := range cfg {
				require.NoError(t, d.Set(k, v))
			}
			if tc.initialID != "" {
				require.NoError(t, d.Set(fcmID, tc.initialID))
			}
			if tc.legacy != "" {
				require.NoError(t, d.Set(tc.legacy, tc.old))
			}
			if tc.next != nil {
				cfg[tc.legacy] = tc.next
			}
			if !tc.id.IsNull() && tc.id.IsKnown() {
				cfg[fcmID] = tc.id.AsString()
			}
			state := d.State()
			state.RawConfig = cty.ObjectVal(map[string]cty.Value{fcmID: tc.id})
			diff, err := r.Diff(t.Context(), state, terraform.NewResourceConfigRaw(cfg), nil)
			if tc.refuse {
				require.ErrorContains(t, err, "re-import")
				return
			}
			require.NoError(t, err)
			require.False(t, diff.Empty())
			require.Equal(t, tc.replace, diff.RequiresNew())
			if tc.legacy == "" {
				change := diff.Attributes[fcmID]
				require.NotNil(t, change)
				require.Equal(t, tc.initialID, change.Old)
				require.Equal(t, "new", change.New)
			}
		})
	}
}

func TestFCMPlanMissingConfig(t *testing.T) {
	r := Resource()
	d := r.Data(nil)
	d.SetId("credentials")
	require.NoError(t, d.Set("fcm_key", "{}"))
	_, err := r.Diff(t.Context(), d.State(), terraform.NewResourceConfigRaw(map[string]any{"app_id": "app", "identifier": "com.example", fcmID: "new"}), nil)
	require.ErrorContains(t, err, "cannot determine")
}
