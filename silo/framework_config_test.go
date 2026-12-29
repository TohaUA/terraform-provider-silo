package silo

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func nullFrameworkModel() frameworkProviderModel {
	return frameworkProviderModel{
		MinioServer:           types.StringNull(),
		MinioRegion:           types.StringNull(),
		MinioUser:             types.StringNull(),
		MinioPassword:         types.StringNull(),
		MinioAccessKey:        types.StringNull(),
		MinioSecretKey:        types.StringNull(),
		MinioSessionToken:     types.StringNull(),
		MinioAPIVersion:       types.StringNull(),
		MinioSSL:              types.BoolNull(),
		MinioInsecure:         types.BoolNull(),
		MinioCACertFile:       types.StringNull(),
		MinioCertFile:         types.StringNull(),
		MinioKeyFile:          types.StringNull(),
		MinioDebug:            types.BoolNull(),
		SkipBucketTagging:     types.BoolNull(),
		S3CompatMode:          types.BoolNull(),
		MinioEdition:          types.StringNull(),
		RequestTimeoutSeconds: types.Int64Null(),
		MaxRetries:            types.Int64Null(),
		RetryDelayMs:          types.Int64Null(),
		AssumeRole:            types.ListNull(types.ObjectType{}),
		AssumeRoleWebIdentity: types.ListNull(types.ObjectType{}),
	}
}

// clearSiloEnv blanks the SILO_* variables both provider halves read ahead
// of MINIO_*, so a test that sets MINIO_* is not overridden by ambient SILO_*
// values in the caller's environment.
func clearSiloEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"SILO_ENDPOINT", "SILO_REGION", "SILO_USER", "SILO_PASSWORD", "SILO_ACCESS_KEY",
		"SILO_SECRET_KEY", "SILO_SESSION_TOKEN", "SILO_ENABLE_HTTPS", "SILO_INSECURE",
		"SILO_CACERT_FILE", "SILO_CERT_FILE", "SILO_KEY_FILE", "SILO_DEBUG", "SILO_EDITION",
		"SILO_SKIP_BUCKET_TAGGING", "SILO_S3_COMPAT_MODE",
		"SILO_REQUEST_TIMEOUT_SECONDS", "SILO_MAX_RETRIES", "SILO_RETRY_DELAY_MS",
		"SILO_ASSUME_ROLE_ARN", "SILO_WEB_IDENTITY_TOKEN", "SILO_WEB_IDENTITY_TOKEN_FILE",
	} {
		t.Setenv(key, "")
	}
}

func TestFrameworkConfigDefaults(t *testing.T) {
	clearSiloEnv(t)
	for _, key := range []string{
		"MINIO_ENDPOINT", "MINIO_USER", "MINIO_PASSWORD", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY",
		"MINIO_SESSION_TOKEN", "MINIO_ENABLE_HTTPS", "MINIO_INSECURE", "MINIO_CACERT_FILE",
		"MINIO_CERT_FILE", "MINIO_KEY_FILE", "MINIO_SKIP_BUCKET_TAGGING", "MINIO_S3_COMPAT_MODE",
		"MINIO_EDITION", "MINIO_REQUEST_TIMEOUT_SECONDS", "MINIO_MAX_RETRIES", "MINIO_RETRY_DELAY_MS",
		"MINIO_REGION", "MINIO_DEBUG", "MINIO_ASSUME_ROLE_ARN", "MINIO_WEB_IDENTITY_TOKEN",
		"MINIO_WEB_IDENTITY_TOKEN_FILE",
	} {
		t.Setenv(key, "")
	}

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if config.S3Region != "us-east-1" {
		t.Errorf("S3Region = %q, want %q", config.S3Region, "us-east-1")
	}
	if config.S3APISignature != "v4" {
		t.Errorf("S3APISignature = %q, want %q", config.S3APISignature, "v4")
	}
	if config.RequestTimeoutSeconds != 30 {
		t.Errorf("RequestTimeoutSeconds = %d, want 30", config.RequestTimeoutSeconds)
	}
	if config.MaxRetries != 6 {
		t.Errorf("MaxRetries = %d, want 6", config.MaxRetries)
	}
	if config.RetryDelayMs != 1000 {
		t.Errorf("RetryDelayMs = %d, want 1000", config.RetryDelayMs)
	}
	if config.S3SSL || config.S3SSLSkipVerify || config.SkipBucketTagging || config.S3CompatMode {
		t.Errorf("boolean defaults should all be false, got %+v", config)
	}
}

func TestFrameworkConfigReadsEnvironment(t *testing.T) {
	clearSiloEnv(t)
	t.Setenv("MINIO_ENDPOINT", "env-host:9000")
	t.Setenv("MINIO_USER", "env-user")
	t.Setenv("MINIO_PASSWORD", "env-password")
	t.Setenv("MINIO_SESSION_TOKEN", "env-token")
	t.Setenv("MINIO_ENABLE_HTTPS", "true")
	t.Setenv("MINIO_INSECURE", "true")
	t.Setenv("MINIO_CACERT_FILE", "/env/ca.pem")
	t.Setenv("MINIO_CERT_FILE", "/env/cert.pem")
	t.Setenv("MINIO_KEY_FILE", "/env/key.pem")
	t.Setenv("MINIO_SKIP_BUCKET_TAGGING", "true")
	t.Setenv("MINIO_S3_COMPAT_MODE", "true")
	t.Setenv("MINIO_EDITION", "AIStor")
	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	checks := []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"S3HostPort", config.S3HostPort, "env-host:9000"},
		{"S3UserAccess", config.S3UserAccess, "env-user"},
		{"S3UserSecret", config.S3UserSecret, "env-password"},
		{"S3SessionToken", config.S3SessionToken, "env-token"},
		{"S3SSL", config.S3SSL, true},
		{"S3SSLSkipVerify", config.S3SSLSkipVerify, true},
		{"S3SSLCACertFile", config.S3SSLCACertFile, "/env/ca.pem"},
		{"S3SSLCertFile", config.S3SSLCertFile, "/env/cert.pem"},
		{"S3SSLKeyFile", config.S3SSLKeyFile, "/env/key.pem"},
		{"SkipBucketTagging", config.SkipBucketTagging, true},
		{"S3CompatMode", config.S3CompatMode, true},
		{"Edition", config.Edition, "AIStor"},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
		}
	}
}

// The SDKv2 provider reads SILO_* before MINIO_* (provider.go), and the
// framework half serves the actions and ephemeral resources, so it must
// resolve the same environment or they reach a different server.
func TestFrameworkConfigReadsSiloEnvironmentBeforeMinio(t *testing.T) {
	pairs := []struct{ silo, minio string }{
		{"SILO_ENDPOINT", "MINIO_ENDPOINT"},
		{"SILO_REGION", "MINIO_REGION"},
		{"SILO_USER", "MINIO_USER"},
		{"SILO_PASSWORD", "MINIO_PASSWORD"},
		{"SILO_SESSION_TOKEN", "MINIO_SESSION_TOKEN"},
		{"SILO_CACERT_FILE", "MINIO_CACERT_FILE"},
		{"SILO_CERT_FILE", "MINIO_CERT_FILE"},
		{"SILO_KEY_FILE", "MINIO_KEY_FILE"},
		{"SILO_EDITION", "MINIO_EDITION"},
		{"SILO_ASSUME_ROLE_ARN", "MINIO_ASSUME_ROLE_ARN"},
		{"SILO_WEB_IDENTITY_TOKEN", "MINIO_WEB_IDENTITY_TOKEN"},
		{"SILO_WEB_IDENTITY_TOKEN_FILE", "MINIO_WEB_IDENTITY_TOKEN_FILE"},
	}
	for _, p := range pairs {
		t.Setenv(p.silo, "silo-"+p.silo)
		t.Setenv(p.minio, "minio-"+p.minio)
	}
	t.Setenv("SILO_ENABLE_HTTPS", "true")
	t.Setenv("MINIO_ENABLE_HTTPS", "false")
	t.Setenv("SILO_INSECURE", "true")
	t.Setenv("MINIO_INSECURE", "false")
	t.Setenv("SILO_DEBUG", "true")
	t.Setenv("MINIO_DEBUG", "false")
	t.Setenv("SILO_SKIP_BUCKET_TAGGING", "true")
	t.Setenv("MINIO_SKIP_BUCKET_TAGGING", "false")
	t.Setenv("SILO_S3_COMPAT_MODE", "true")
	t.Setenv("MINIO_S3_COMPAT_MODE", "false")
	t.Setenv("SILO_REQUEST_TIMEOUT_SECONDS", "41")
	t.Setenv("MINIO_REQUEST_TIMEOUT_SECONDS", "99")
	t.Setenv("SILO_MAX_RETRIES", "5")
	t.Setenv("MINIO_MAX_RETRIES", "9")
	t.Setenv("SILO_RETRY_DELAY_MS", "250")
	t.Setenv("MINIO_RETRY_DELAY_MS", "900")

	assumeRoleType := assumeRoleObjectType()
	assumeRoleBlock, diags := types.ObjectValue(assumeRoleType.AttrTypes, map[string]attr.Value{
		"role_arn":         types.StringNull(),
		"session_name":     types.StringNull(),
		"duration_seconds": types.Int64Null(),
		"policy":           types.StringNull(),
		"external_id":      types.StringNull(),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role object: %v", diags)
	}
	assumeRoleList, diags := types.ListValue(assumeRoleType, []attr.Value{assumeRoleBlock})
	if diags.HasError() {
		t.Fatalf("building the assume_role list: %v", diags)
	}

	webIdentityType := webIdentityObjectType()
	webIdentityBlock, diags := types.ObjectValue(webIdentityType.AttrTypes, map[string]attr.Value{
		"web_identity_token":      types.StringNull(),
		"web_identity_token_file": types.StringNull(),
		"duration_seconds":        types.Int64Null(),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity object: %v", diags)
	}
	webIdentityList, diags := types.ListValue(webIdentityType, []attr.Value{webIdentityBlock})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity list: %v", diags)
	}

	model := nullFrameworkModel()
	model.AssumeRole = assumeRoleList
	model.AssumeRoleWebIdentity = webIdentityList

	var configDiags diag.Diagnostics
	config := frameworkConfig(context.Background(), model, &configDiags)
	if configDiags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", configDiags)
	}

	checks := []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"S3HostPort", config.S3HostPort, "silo-SILO_ENDPOINT"},
		{"S3Region", config.S3Region, "silo-SILO_REGION"},
		{"S3UserAccess", config.S3UserAccess, "silo-SILO_USER"},
		{"S3UserSecret", config.S3UserSecret, "silo-SILO_PASSWORD"},
		{"S3SessionToken", config.S3SessionToken, "silo-SILO_SESSION_TOKEN"},
		{"S3SSLCACertFile", config.S3SSLCACertFile, "silo-SILO_CACERT_FILE"},
		{"S3SSLCertFile", config.S3SSLCertFile, "silo-SILO_CERT_FILE"},
		{"S3SSLKeyFile", config.S3SSLKeyFile, "silo-SILO_KEY_FILE"},
		{"Edition", config.Edition, "silo-SILO_EDITION"},
		{"S3SSL", config.S3SSL, true},
		{"S3SSLSkipVerify", config.S3SSLSkipVerify, true},
		{"Debug", config.Debug, true},
		{"SkipBucketTagging", config.SkipBucketTagging, true},
		{"S3CompatMode", config.S3CompatMode, true},
		{"RequestTimeoutSeconds", config.RequestTimeoutSeconds, 41},
		{"MaxRetries", config.MaxRetries, 5},
		{"RetryDelayMs", config.RetryDelayMs, 250},
		{"AssumeRoleARN", config.AssumeRoleARN, "silo-SILO_ASSUME_ROLE_ARN"},
		{"WebIdentityToken", config.WebIdentityToken, "silo-SILO_WEB_IDENTITY_TOKEN"},
		{"WebIdentityTokenFile", config.WebIdentityTokenFile, "silo-SILO_WEB_IDENTITY_TOKEN_FILE"},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("framework %s = %v, want %v", check.name, check.got, check.want)
		}
	}

	sdkSchema := Provider().Schema
	sdkConfig := NewConfig(schema.TestResourceDataRaw(t, sdkSchema, map[string]interface{}{}))
	sdkChecks := []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"SkipBucketTagging", sdkConfig.SkipBucketTagging, true},
		{"S3CompatMode", sdkConfig.S3CompatMode, true},
		{"RequestTimeoutSeconds", sdkConfig.RequestTimeoutSeconds, 41},
		{"MaxRetries", sdkConfig.MaxRetries, 5},
		{"RetryDelayMs", sdkConfig.RetryDelayMs, 250},
	}
	for _, check := range sdkChecks {
		if check.got != check.want {
			t.Errorf("SDKv2 %s = %v, want %v", check.name, check.got, check.want)
		}
	}
	nestedDefaults := []struct {
		block string
		attr  string
		want  string
	}{
		{"assume_role", "role_arn", "silo-SILO_ASSUME_ROLE_ARN"},
		{"assume_role_with_web_identity", "web_identity_token", "silo-SILO_WEB_IDENTITY_TOKEN"},
		{"assume_role_with_web_identity", "web_identity_token_file", "silo-SILO_WEB_IDENTITY_TOKEN_FILE"},
	}
	for _, tc := range nestedDefaults {
		got, err := sdkSchema[tc.block].Elem.(*schema.Resource).Schema[tc.attr].DefaultValue()
		if err != nil {
			t.Fatalf("reading SDKv2 %s.%s default: %v", tc.block, tc.attr, err)
		}
		if got != tc.want {
			t.Errorf("SDKv2 %s.%s default = %v, want %q", tc.block, tc.attr, got, tc.want)
		}
	}
}

func TestFrameworkConfigReadsSiloLegacyCredentials(t *testing.T) {
	t.Setenv("SILO_USER", "")
	t.Setenv("MINIO_USER", "")
	t.Setenv("SILO_PASSWORD", "")
	t.Setenv("MINIO_PASSWORD", "")
	t.Setenv("SILO_ACCESS_KEY", "silo-access")
	t.Setenv("MINIO_ACCESS_KEY", "minio-access")
	t.Setenv("SILO_SECRET_KEY", "silo-secret")
	t.Setenv("MINIO_SECRET_KEY", "minio-secret")

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if config.S3UserAccess != "silo-access" {
		t.Errorf("S3UserAccess = %q, want %q", config.S3UserAccess, "silo-access")
	}
	if config.S3UserSecret != "silo-secret" {
		t.Errorf("S3UserSecret = %q, want %q", config.S3UserSecret, "silo-secret")
	}
}

func TestFrameworkConfigConfigurationWinsOverEnvironment(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "env-host:9000")
	t.Setenv("MINIO_USER", "env-user")
	t.Setenv("MINIO_MAX_RETRIES", "9")

	model := nullFrameworkModel()
	model.MinioServer = types.StringValue("config-host:9000")
	model.MinioUser = types.StringValue("config-user")
	model.MaxRetries = types.Int64Value(2)

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), model, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if config.S3HostPort != "config-host:9000" {
		t.Errorf("S3HostPort = %q, want the configured value", config.S3HostPort)
	}
	if config.S3UserAccess != "config-user" {
		t.Errorf("S3UserAccess = %q, want the configured value", config.S3UserAccess)
	}
	if config.MaxRetries != 2 {
		t.Errorf("MaxRetries = %d, want the configured value 2", config.MaxRetries)
	}
}

func TestFrameworkConfigFallsBackToLegacyCredentialFields(t *testing.T) {
	clearSiloEnv(t)
	t.Setenv("MINIO_USER", "")
	t.Setenv("MINIO_PASSWORD", "")
	t.Setenv("MINIO_ACCESS_KEY", "legacy-access")
	t.Setenv("MINIO_SECRET_KEY", "legacy-secret")

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if config.S3UserAccess != "legacy-access" {
		t.Errorf("S3UserAccess = %q, want the legacy access key", config.S3UserAccess)
	}
	if config.S3UserSecret != "legacy-secret" {
		t.Errorf("S3UserSecret = %q, want the legacy secret key", config.S3UserSecret)
	}
}

func TestFrameworkConfigReadsAssumeRoleBlock(t *testing.T) {
	ctx := context.Background()

	objectType := assumeRoleObjectType()

	block, diags := types.ObjectValue(objectType.AttrTypes, map[string]attr.Value{
		"role_arn":         types.StringValue("arn:aws:iam:::role/reader"),
		"session_name":     types.StringValue("ci"),
		"duration_seconds": types.Int64Value(900),
		"policy":           types.StringValue(`{"Version":"2012-10-17"}`),
		"external_id":      types.StringValue("external"),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role object: %v", diags)
	}

	list, diags := types.ListValue(objectType, []attr.Value{block})
	if diags.HasError() {
		t.Fatalf("building the assume_role list: %v", diags)
	}

	model := nullFrameworkModel()
	model.AssumeRole = list

	var configDiags diag.Diagnostics
	config := frameworkConfig(ctx, model, &configDiags)
	if configDiags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", configDiags)
	}

	if config.AssumeRoleARN != "arn:aws:iam:::role/reader" {
		t.Errorf("AssumeRoleARN = %q", config.AssumeRoleARN)
	}
	if config.AssumeRoleSessionName != "ci" {
		t.Errorf("AssumeRoleSessionName = %q", config.AssumeRoleSessionName)
	}
	if config.AssumeRoleDuration != 900 {
		t.Errorf("AssumeRoleDuration = %d", config.AssumeRoleDuration)
	}
	if config.AssumeRoleExternalID != "external" {
		t.Errorf("AssumeRoleExternalID = %q", config.AssumeRoleExternalID)
	}
}

func TestFrameworkConfigAssumeRoleDefaults(t *testing.T) {
	ctx := context.Background()
	t.Setenv("SILO_ASSUME_ROLE_ARN", "")
	t.Setenv("MINIO_ASSUME_ROLE_ARN", "")

	objectType := assumeRoleObjectType()

	block, diags := types.ObjectValue(objectType.AttrTypes, map[string]attr.Value{
		"role_arn":         types.StringValue("arn:aws:iam:::role/reader"),
		"session_name":     types.StringNull(),
		"duration_seconds": types.Int64Null(),
		"policy":           types.StringNull(),
		"external_id":      types.StringNull(),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role object: %v", diags)
	}

	list, diags := types.ListValue(objectType, []attr.Value{block})
	if diags.HasError() {
		t.Fatalf("building the assume_role list: %v", diags)
	}

	model := nullFrameworkModel()
	model.AssumeRole = list

	var configDiags diag.Diagnostics
	config := frameworkConfig(ctx, model, &configDiags)
	if configDiags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", configDiags)
	}

	if config.AssumeRoleSessionName != "terraform" {
		t.Errorf("AssumeRoleSessionName = %q, want the default %q", config.AssumeRoleSessionName, "terraform")
	}
	if config.AssumeRoleDuration != 3600 {
		t.Errorf("AssumeRoleDuration = %d, want the default 3600", config.AssumeRoleDuration)
	}
}

func TestFrameworkConfigResolvesRetryTuningLikeTheSDK(t *testing.T) {
	for _, tc := range retryTuningAttributes {
		t.Setenv(tc.envKey, strconv.Itoa(tc.envValue))
	}

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	sdkConfig := NewConfig(schema.TestResourceDataRaw(t, Provider().Schema, map[string]interface{}{}))

	for _, tc := range retryTuningAttributes {
		got := retryTuning(config)[tc.attribute]
		if got != tc.envValue {
			t.Errorf("%s = %d, want %d from %s", tc.attribute, got, tc.envValue, tc.envKey)
		}
		if want := retryTuning(sdkConfig)[tc.attribute]; got != want {
			t.Errorf("%s = %d in the framework half and %d in the SDKv2 half: both must resolve this attribute the same way", tc.attribute, got, want)
		}
	}
}

func TestFrameworkConfigPrefersTheConfigurationOverTheRetryEnvironment(t *testing.T) {
	for _, tc := range retryTuningAttributes {
		t.Setenv(tc.envKey, strconv.Itoa(tc.envValue))
	}

	model := nullFrameworkModel()
	model.RequestTimeoutSeconds = types.Int64Value(12)
	model.MaxRetries = types.Int64Value(2)
	model.RetryDelayMs = types.Int64Value(75)

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	for _, tc := range retryTuningAttributes {
		if got := retryTuning(config)[tc.attribute]; got != tc.configValue {
			t.Errorf("%s = %d, want the configured value %d", tc.attribute, got, tc.configValue)
		}
	}
}

func TestFrameworkConfigRejectsARetryValueThatIsNotAWholeNumber(t *testing.T) {
	clearRetryTuningEnvironment(t)
	t.Setenv("MINIO_MAX_RETRIES", "abc")

	var diags diag.Diagnostics
	frameworkConfig(context.Background(), nullFrameworkModel(), &diags)

	if !diags.HasError() {
		t.Fatal("an unparsable MINIO_MAX_RETRIES must be reported, not silently replaced by the default")
	}
	for _, d := range diags.Errors() {
		if strings.Contains(d.Summary(), "MINIO_MAX_RETRIES") && strings.Contains(d.Detail(), `"abc"`) {
			return
		}
	}
	t.Errorf("no diagnostic names the variable and the value: %v", diags)
}

func TestFrameworkProviderConfigurePassesConfigToEphemeralResources(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "")

	p := NewFrameworkProvider()

	var schemaResp provider.SchemaResponse
	p.Schema(context.Background(), provider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the provider schema: %v", schemaResp.Diagnostics)
	}

	model := nullFrameworkModel()
	model.MinioServer = types.StringValue("localhost:9000")
	model.MinioUser = types.StringValue("minio")
	model.MinioPassword = types.StringValue("minio123")
	model.AssumeRole = types.ListNull(assumeRoleObjectType())
	model.AssumeRoleWebIdentity = types.ListNull(webIdentityObjectType())

	object, diags := types.ObjectValueFrom(context.Background(), schemaResp.Schema.Type().(types.ObjectType).AttrTypes, model)
	if diags.HasError() {
		t.Fatalf("converting the model: %v", diags)
	}
	raw, err := object.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("converting the model to a Terraform value: %s", err)
	}

	var resp provider.ConfigureResponse
	p.Configure(context.Background(), provider.ConfigureRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw},
	}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the framework provider: %v", resp.Diagnostics)
	}

	config, ok := resp.EphemeralResourceData.(*S3MinioConfig)
	if !ok {
		t.Fatalf("EphemeralResourceData is %T, want *S3MinioConfig", resp.EphemeralResourceData)
	}
	if config.S3HostPort != "localhost:9000" {
		t.Errorf("S3HostPort = %q, want the configured endpoint", config.S3HostPort)
	}
	if config.S3UserAccess != "minio" {
		t.Errorf("S3UserAccess = %q, want the configured user", config.S3UserAccess)
	}
	if resp.ResourceData == nil || resp.DataSourceData == nil {
		t.Error("the provider must hand the same configuration to every kind of consumer")
	}
}

func assumeRoleObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"role_arn":         types.StringType,
		"session_name":     types.StringType,
		"duration_seconds": types.Int64Type,
		"policy":           types.StringType,
		"external_id":      types.StringType,
	}}
}

func webIdentityObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"web_identity_token":      types.StringType,
		"web_identity_token_file": types.StringType,
		"duration_seconds":        types.Int64Type,
	}}
}

func TestFrameworkConfigReadsTheWebIdentityBlock(t *testing.T) {
	ctx := context.Background()

	objectType := webIdentityObjectType()

	block, diags := types.ObjectValue(objectType.AttrTypes, map[string]attr.Value{
		"web_identity_token":      types.StringValue("a.jwt.token"),
		"web_identity_token_file": types.StringValue("/run/secrets/token"),
		"duration_seconds":        types.Int64Value(5400),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity object: %v", diags)
	}

	list, diags := types.ListValue(objectType, []attr.Value{block})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity list: %v", diags)
	}

	model := nullFrameworkModel()
	model.AssumeRoleWebIdentity = list

	var configDiags diag.Diagnostics
	config := frameworkConfig(ctx, model, &configDiags)
	if configDiags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", configDiags)
	}

	if config.WebIdentityToken != "a.jwt.token" {
		t.Errorf("WebIdentityToken = %q", config.WebIdentityToken)
	}
	if config.WebIdentityTokenFile != "/run/secrets/token" {
		t.Errorf("WebIdentityTokenFile = %q", config.WebIdentityTokenFile)
	}
	if config.WebIdentityDuration != 5400 {
		t.Errorf("WebIdentityDuration = %d, want 5400", config.WebIdentityDuration)
	}
}

func TestFrameworkConfigWebIdentityDefaults(t *testing.T) {
	ctx := context.Background()

	t.Setenv("SILO_WEB_IDENTITY_TOKEN", "")
	t.Setenv("SILO_WEB_IDENTITY_TOKEN_FILE", "")
	t.Setenv("MINIO_WEB_IDENTITY_TOKEN", "")
	t.Setenv("MINIO_WEB_IDENTITY_TOKEN_FILE", "")

	objectType := webIdentityObjectType()

	block, diags := types.ObjectValue(objectType.AttrTypes, map[string]attr.Value{
		"web_identity_token":      types.StringNull(),
		"web_identity_token_file": types.StringNull(),
		"duration_seconds":        types.Int64Null(),
	})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity object: %v", diags)
	}

	list, diags := types.ListValue(objectType, []attr.Value{block})
	if diags.HasError() {
		t.Fatalf("building the assume_role_with_web_identity list: %v", diags)
	}

	model := nullFrameworkModel()
	model.AssumeRoleWebIdentity = list

	var configDiags diag.Diagnostics
	config := frameworkConfig(ctx, model, &configDiags)
	if configDiags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", configDiags)
	}

	if config.WebIdentityDuration != 3600 {
		t.Errorf("WebIdentityDuration = %d, want the default 3600", config.WebIdentityDuration)
	}
}

func TestFrameworkConfigPrefersTheConfiguredBooleanOverTheEnvironment(t *testing.T) {
	t.Setenv("MINIO_ENABLE_HTTPS", "true")
	t.Setenv("MINIO_INSECURE", "true")

	model := nullFrameworkModel()
	model.MinioSSL = types.BoolValue(false)
	model.MinioInsecure = types.BoolValue(false)

	var diags diag.Diagnostics
	config := frameworkConfig(context.Background(), model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if config.S3SSL {
		t.Error("S3SSL = true, want the configured false to win over MINIO_ENABLE_HTTPS")
	}
	if config.S3SSLSkipVerify {
		t.Error("S3SSLSkipVerify = true, want the configured false to win over MINIO_INSECURE")
	}
}

func TestFrameworkConfigSaysWhenARetryValueIsOutOfRange(t *testing.T) {
	clearRetryTuningEnvironment(t)
	t.Setenv("MINIO_RETRY_DELAY_MS", "99999999999999999999")

	var diags diag.Diagnostics
	frameworkConfig(context.Background(), nullFrameworkModel(), &diags)

	if !diags.HasError() {
		t.Fatal("a value beyond the integer range must be reported")
	}
	for _, d := range diags.Errors() {
		if strings.Contains(d.Detail(), "out of range") {
			return
		}
	}
	t.Errorf("no diagnostic says the value is out of range: %v", diags)
}

func TestFrameworkProviderConfigureStopsOnAnInvalidEnvironment(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "")
	clearRetryTuningEnvironment(t)
	t.Setenv("MINIO_MAX_RETRIES", "abc")

	p := NewFrameworkProvider()

	var schemaResp provider.SchemaResponse
	p.Schema(context.Background(), provider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the provider schema: %v", schemaResp.Diagnostics)
	}

	model := nullFrameworkModel()
	model.MinioServer = types.StringValue("localhost:9000")
	model.AssumeRole = types.ListNull(assumeRoleObjectType())
	model.AssumeRoleWebIdentity = types.ListNull(webIdentityObjectType())

	object, diags := types.ObjectValueFrom(context.Background(), schemaResp.Schema.Type().(types.ObjectType).AttrTypes, model)
	if diags.HasError() {
		t.Fatalf("converting the model: %v", diags)
	}
	raw, err := object.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("converting the model to a Terraform value: %s", err)
	}

	var resp provider.ConfigureResponse
	p.Configure(context.Background(), provider.ConfigureRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw},
	}, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an unusable environment variable must stop the provider from configuring")
	}
	if resp.EphemeralResourceData != nil || resp.ResourceData != nil || resp.DataSourceData != nil {
		t.Error("the provider handed out a configuration it could not build correctly")
	}
}

func TestRegionComesFromMinioRegionInBothProviderHalves(t *testing.T) {
	clearSiloEnv(t)
	cases := []struct {
		name string
		env  string
		want string
	}{
		{name: "unset falls back to us-east-1", env: "", want: "us-east-1"},
		{name: "MINIO_REGION is used for signing", env: "us-west-004", want: "us-west-004"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MINIO_REGION", tc.env)

			sdkDefault, err := Provider().Schema["minio_region"].DefaultValue()
			if err != nil {
				t.Fatalf("reading the SDKv2 default: %s", err)
			}
			if sdkDefault != tc.want {
				t.Errorf("SDKv2 minio_region default = %v, want %q", sdkDefault, tc.want)
			}

			var diags diag.Diagnostics
			config := frameworkConfig(context.Background(), nullFrameworkModel(), &diags)
			if diags.HasError() {
				t.Fatalf("framework config: %v", diags)
			}
			if config.S3Region != tc.want {
				t.Errorf("framework S3Region = %q, want %q", config.S3Region, tc.want)
			}
		})
	}
}
