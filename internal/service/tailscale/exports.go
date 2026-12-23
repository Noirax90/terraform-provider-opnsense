package tailscale

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewSingletonResource(authenticationDefinition),
		generic.NewResource(subnetDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newStatusDataSource,
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(authenticationDefinition),
		generic.NewDataSource(subnetDefinition),
	}
}
