package tools

import (
	"os"
)

const DevProfile = "DEV"
const MockBlogPagePath = "/test-blog"

const (
	DatabaseHostNameEnvVar    = "DATABASE_HOST_NAME"
	DevPostgresFilenameEnvVar = "DEV_POSTGRES_FILENAME"
	RedirectHttpToHttpsEnvVar = "REDIRECT_HTTP_TO_HTTPS"
	AppForwardedProtoEnvVar   = "APP_FORWARDED_PROTO"
)

const (
	AppForwardedProtoHttps = "https"
	AppForwardedProtoHttp  = "http"
)

func NewGlobalConfigFromEnv() *GlobalConfig {
	config := newProdGlobalConfig()
	if os.Getenv("PROFILE") == DevProfile {
		config = newDevGlobalConfig()
		if composeFileName := os.Getenv(DevPostgresFilenameEnvVar); composeFileName != "" {
			config.OfficialDatabaseComposeFileName = composeFileName
		}
	}
	databaseHostName := os.Getenv(DatabaseHostNameEnvVar)
	if databaseHostName != "" {
		config.DatabaseHostName = databaseHostName
		config.UseQuollixManagedDatabase = false
	}
	if os.Getenv(RedirectHttpToHttpsEnvVar) == "false" {
		config.RedirectHttpToHttps = false
	}
	if os.Getenv(AppForwardedProtoEnvVar) == AppForwardedProtoHttp {
		config.AppForwardedProto = AppForwardedProtoHttp
	}
	return config
}

func newDevGlobalConfig() *GlobalConfig {
	return &GlobalConfig{
		CollectMetricsAutomatically:           false,
		ForceFlushMetricsAfterPush:            true,
		PrintCommandOutput:                    true,
		ShouldRunMaintenanceAgent:             false,
		ShouldRunAlertAgent:                   false,
		DeployOfficialDatabaseWithPortExposed: true,
		RedirectHttpToHttps:                   true,
		AppForwardedProto:                     AppForwardedProtoHttps,
		DatabaseHostName:                      OfficialDatabaseAppContainerName,
		OfficialDatabaseComposeFileName:       "docker-compose.yml",
		ExposeDevelopmentRoutes:               true,
		UseMockAlertStateRepository:           true,
		CreateDatabaseSnapshotOnStartup:       true,
		PruneDockerSystemDuringMaintenance:    false,
		UseDevelopmentLogger:                  true,
		UseLocalAppStoreClient:                true,
		UseLocalTestingAuthorizedKey:          true,
		UseStrictEmailClientStub:              true,
		UseMockWildcardCertificateService:     true,
		MockRSSClient:                         true,
		BlogURL:                               "https://quollix.localhost" + MockBlogPagePath,
		UseQuollixManagedDatabase:             true,
		AllowInsecureOidcProviderTls:          true,
	}
}

func newProdGlobalConfig() *GlobalConfig {
	return &GlobalConfig{
		CollectMetricsAutomatically:           true,
		ForceFlushMetricsAfterPush:            false,
		PrintCommandOutput:                    false,
		ShouldRunMaintenanceAgent:             true,
		ShouldRunAlertAgent:                   true,
		DeployOfficialDatabaseWithPortExposed: false,
		RedirectHttpToHttps:                   true,
		AppForwardedProto:                     AppForwardedProtoHttps,
		DatabaseHostName:                      OfficialDatabaseAppContainerName,
		OfficialDatabaseComposeFileName:       "docker-compose.yml",
		ExposeDevelopmentRoutes:               false,
		UseMockAlertStateRepository:           false,
		CreateDatabaseSnapshotOnStartup:       false,
		PruneDockerSystemDuringMaintenance:    true,
		UseDevelopmentLogger:                  false,
		UseLocalAppStoreClient:                false,
		UseLocalTestingAuthorizedKey:          false,
		UseStrictEmailClientStub:              false,
		UseMockWildcardCertificateService:     false,
		MockRSSClient:                         false,
		BlogURL:                               "https://quollix.org/blog/",
		UseQuollixManagedDatabase:             true,
		AllowInsecureOidcProviderTls:          false,
	}
}
