// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package system

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

// RouteResourceModel is the Terraform state model for opnsense_system_route.
type RouteResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Network     types.String `tfsdk:"network"`
	Gateway     types.String `tfsdk:"gateway"`
	Description types.String `tfsdk:"description"`
}

// OPNsense 26.7 renamed the route flag from disabled to enabled
// (opnsense/core#10027). Responses carry whichever field the release knows.
type routeAPIResponse struct {
	Enabled     string               `json:"enabled"`
	Disabled    string               `json:"disabled"`
	Network     string               `json:"network"`
	Gateway     opnsense.SelectedMap `json:"gateway"`
	Description string               `json:"descr"`
}

// Both flag fields are sent so a request is correct on either release; the
// model ignores the field it does not define.
type routeAPIRequest struct {
	Enabled     string `json:"enabled"`
	Disabled    string `json:"disabled"`
	Network     string `json:"network"`
	Gateway     string `json:"gateway"`
	Description string `json:"descr"`
}

func (m *RouteResourceModel) toAPI(_ context.Context) *routeAPIRequest {
	enabled := m.Enabled.ValueBool()

	return &routeAPIRequest{
		Enabled:     opnsense.BoolToString(enabled),
		Disabled:    opnsense.BoolToString(!enabled),
		Network:     m.Network.ValueString(),
		Gateway:     m.Gateway.ValueString(),
		Description: m.Description.ValueString(),
	}
}

func (m *RouteResourceModel) fromAPI(_ context.Context, a *routeAPIResponse, uuid string) {
	enabled := true
	if a.Enabled != "" {
		enabled = opnsense.StringToBool(a.Enabled)
	} else if a.Disabled != "" {
		enabled = !opnsense.StringToBool(a.Disabled)
	}

	m.ID = types.StringValue(uuid)
	m.Enabled = types.BoolValue(enabled)
	m.Network = types.StringValue(a.Network)
	m.Gateway = types.StringValue(string(a.Gateway))
	m.Description = types.StringValue(a.Description)
}
