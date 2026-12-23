package tailscale

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const reconfigureEndpoint = "/tailscale/service/reconfigure"

// settingsDefinition is opnsense_tailscale_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[tailscale.Settings, settingsResourceModel]{
	ServiceName: "tailscale",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*tailscale.Settings, error) {
		result, err := c.Tailscale().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Settings, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *tailscale.Settings) error {
		res, err := c.Tailscale().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Tailscale settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Tailscale().Client().ReconfigureService(ctx, reconfigureEndpoint)
	},
}
