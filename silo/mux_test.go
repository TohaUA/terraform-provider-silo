package silo

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestMuxProviderServerStarts(t *testing.T) {
	if _, err := MuxProviderServer(context.Background()); err != nil {
		t.Fatalf("building the mux server: %s", err)
	}
}

func TestMuxServerSchemasMatch(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
	}{
		{name: "MINIO_ENDPOINT unset", endpoint: ""},
		{name: "MINIO_ENDPOINT set", endpoint: "localhost:9000"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MINIO_ENDPOINT", tc.endpoint)

			ctx := context.Background()

			server, err := MuxProviderServer(ctx)
			if err != nil {
				t.Fatalf("building the mux server: %s", err)
			}

			resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
			if err != nil {
				t.Fatalf("reading the provider schema: %s", err)
			}

			for _, diagnostic := range resp.Diagnostics {
				if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
					t.Fatalf("the SDKv2 and framework provider schemas disagree: %s: %s", diagnostic.Summary, diagnostic.Detail)
				}
			}

			if resp.Provider == nil {
				t.Fatal("the mux server returned no provider schema")
			}
		})
	}
}

func TestMuxServerServesEphemeralResources(t *testing.T) {
	ctx := context.Background()

	server, err := MuxProviderServer(ctx)
	if err != nil {
		t.Fatalf("building the mux server: %s", err)
	}

	resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("reading the provider schema: %s", err)
	}

	for _, name := range []string{"silo_sts_credentials", "minio_sts_credentials"} {
		if _, ok := resp.EphemeralResourceSchemas[name]; !ok {
			t.Fatalf("%s is not served; the mux advertises %d ephemeral resources", name, len(resp.EphemeralResourceSchemas))
		}
	}
}

func TestMuxServerServesActions(t *testing.T) {
	ctx := context.Background()

	server, err := MuxProviderServer(ctx)
	if err != nil {
		t.Fatalf("building the mux server: %s", err)
	}

	resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("reading the provider schema: %s", err)
	}

	wantActions := []string{
		"silo_service_restart",
		"minio_service_restart",
		"silo_s3_abort_incomplete_uploads",
		"minio_s3_abort_incomplete_uploads",
		"silo_pool_rebalance_start",
		"minio_pool_rebalance_start",
		"silo_pool_decommission_start",
		"minio_pool_decommission_start",
	}
	for _, name := range wantActions {
		if _, ok := resp.ActionSchemas[name]; !ok {
			t.Errorf("action %s is not served; the mux advertises %d actions", name, len(resp.ActionSchemas))
		}
	}
}

func TestMuxServerServesListResources(t *testing.T) {
	ctx := context.Background()

	server, err := MuxProviderServer(ctx)
	if err != nil {
		t.Fatalf("building the mux server: %s", err)
	}

	resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("reading the provider schema: %s", err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("provider schema: %s: %s", d.Summary, d.Detail)
		}
	}

	metadataResp, err := server.GetMetadata(ctx, &tfprotov6.GetMetadataRequest{})
	if err != nil {
		t.Fatalf("reading the provider metadata: %s", err)
	}
	var advertised []string
	for _, lr := range metadataResp.ListResources {
		advertised = append(advertised, lr.TypeName)
	}

	wantListResources := []string{
		"silo_s3_bucket",
		"minio_s3_bucket",
		"silo_iam_user",
		"minio_iam_user",
		"silo_iam_group",
		"minio_iam_group",
		"silo_iam_policy",
		"minio_iam_policy",
		"silo_iam_service_account",
		"minio_iam_service_account",
	}
	for _, typeName := range wantListResources {
		if _, ok := resp.ListResourceSchemas[typeName]; !ok {
			t.Errorf("no list resource schema for %s", typeName)
		}
		if !slices.Contains(advertised, typeName) {
			t.Errorf("GetMetadata does not advertise the %s list resource", typeName)
		}
	}
	if len(resp.ListResourceSchemas) != len(wantListResources) {
		t.Errorf("list resource schemas = %d, want %d", len(resp.ListResourceSchemas), len(wantListResources))
	}
}

func TestMuxServerStillServesSDKResources(t *testing.T) {
	ctx := context.Background()

	server, err := MuxProviderServer(ctx)
	if err != nil {
		t.Fatalf("building the mux server: %s", err)
	}

	resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("reading the provider schema: %s", err)
	}

	sdkProvider := Provider()
	for name := range sdkProvider.ResourcesMap {
		if _, ok := resp.ResourceSchemas[name]; !ok {
			t.Errorf("resource %s is no longer served through the mux", name)
		}
	}
	for _, alias := range []string{
		"minio_iam_idp_tls",
		"minio_iam_idp_plugin",
		"minio_lambda_webhook",
		"minio_server_config_ilm",
		"minio_server_config_batch",
		"minio_server_config_drive",
	} {
		if _, ok := resp.ResourceSchemas[alias]; !ok {
			t.Errorf("resource alias %s is not served through the mux", alias)
		}
	}
	for name := range sdkProvider.DataSourcesMap {
		if _, ok := resp.DataSourceSchemas[name]; !ok {
			t.Errorf("data source %s is no longer served through the mux", name)
		}
	}
}
