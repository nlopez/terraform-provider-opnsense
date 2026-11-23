// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package system

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// routeGetResponse is the envelope /api/routes/routes/getroute returns.
type routeGetResponse struct {
	Route routeAPIResponse `json:"route"`
}

// OPNsense 26.7 renamed the route flag from disabled to enabled
// (opnsense/core#10027); older releases send only disabled.
func TestRouteModelFromAPIEnabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields string
		want   bool
	}{
		{
			name:   "26.7 enabled",
			fields: `"enabled":"1",`,
			want:   true,
		},
		{
			name:   "26.7 disabled",
			fields: `"enabled":"0",`,
			want:   false,
		},
		{
			name:   "26.1 enabled",
			fields: `"disabled":"0",`,
			want:   true,
		},
		{
			name:   "26.1 disabled",
			fields: `"disabled":"1",`,
			want:   false,
		},
		{
			name:   "neither flag defaults to enabled",
			fields: ``,
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			body := `{"route":{"network":"198.51.100.0/24",` +
				`"gateway":{"Null4":{"value":"Null4 - 127.0.0.1","selected":1}},` +
				tt.fields + `"descr":"Documentation route"}}`

			var resp routeGetResponse
			if err := json.Unmarshal([]byte(body), &resp); err != nil {
				t.Fatalf("unmarshal getroute payload: %s", err)
			}

			var model RouteResourceModel
			model.fromAPI(context.Background(), &resp.Route, "route-uuid")

			if got := model.Enabled.ValueBool(); got != tt.want {
				t.Fatalf("enabled = %t, want %t for %s", got, tt.want, tt.name)
			}
			if got := model.Network.ValueString(); got != "198.51.100.0/24" {
				t.Fatalf("network = %q, want 198.51.100.0/24", got)
			}
		})
	}
}

func TestRouteModelToAPIEnabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		enabled     bool
		wantEnabled string
		wantDisable string
	}{
		{name: "enabled", enabled: true, wantEnabled: `"enabled":"1"`, wantDisable: `"disabled":"0"`},
		{name: "disabled", enabled: false, wantEnabled: `"enabled":"0"`, wantDisable: `"disabled":"1"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			model := RouteResourceModel{
				Enabled:     types.BoolValue(tt.enabled),
				Network:     types.StringValue("198.51.100.0/24"),
				Gateway:     types.StringValue("Null4"),
				Description: types.StringValue("Documentation route"),
			}

			body, err := json.Marshal(model.toAPI(context.Background()))
			if err != nil {
				t.Fatalf("marshal API request: %s", err)
			}

			if !strings.Contains(string(body), tt.wantEnabled) {
				t.Fatalf("API request %s does not carry %s", body, tt.wantEnabled)
			}
			if !strings.Contains(string(body), tt.wantDisable) {
				t.Fatalf("API request %s does not carry %s", body, tt.wantDisable)
			}
		})
	}
}
