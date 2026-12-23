package netbird

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// What the plugin's own Apply button calls (settings.volt).
const reconfigureEndpoint = "/netbird/service/reconfigure"

// settingsDefinition is opnsense_netbird_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[netbird.Settings, settingsResourceModel]{
	ServiceName: "netbird",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*netbird.Settings, error) {
		result, err := c.Netbird().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Settings, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *netbird.Settings) error {
		res, err := c.Netbird().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the NetBird settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Netbird().Client().ReconfigureService(ctx, reconfigureEndpoint)
	},
}
