package system_config_migrations

import (
	"time"

	"server/alerts"
	"server/app_migrations"
	"server/apps_basic"
	"server/backup_server"
	"server/certificates"
	"server/configs"
	"server/maintenance"
	"server/maintenance/retention"
	"server/tools"
	"server/users"

	u "github.com/quollix/common/utils"
)

const DefaultPostgresVersion = "17.5"

var SamplePostgresCreationDate = time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

const (
	DefaultInitialAdminName   = "administrator"
	legacyServerHostConfigKey = "server_host"

	systemConfigMigrationLogMessage = "running system config migration"
)

type SystemConfigMigrationsProviderImpl struct {
	Config                     *tools.GlobalConfig
	ComposeExtractor           app_migrations.ComposeDatabaseExtractor
	UserRepo                   users.UserRepository
	AppService                 apps_basic.AppService
	AppRepo                    apps_basic.AppRepository
	DirectoryProvider          tools.DirectoryProvider
	AuthHelper                 u.AuthHelper
	ClientCredentialsGenerator apps_basic.ClientCredentialsGenerator
	ConfigsRepo                configs.ConfigsRepository
	OidcEmailService           configs.OidcEmailExposureService
	CertificatePersister       certificates.CertificatePersister
	EmailRepo                  configs.EmailRepository
	SshRepository              backup_server.SshRepository
	RetentionPolicyRepository  retention.RetentionPolicyRepository
	MaintenanceServiceHelper   maintenance.AgentHelper
	MaintenanceRepo            configs.MaintenanceRepository
	OsWrapper                  u.OsWrapper
	CertificateService         certificates.CertificateService
	AlertSettingsRepository    alerts.AlertSettingsRepository
	AlertStateRepository       *alerts.StateRepositoryImpl
}

func (s *SystemConfigMigrationsProviderImpl) List() []func() error {
	// Append only. The stored system_config_version is the 1-based index in this slice.
	return []func() error{
		s.runInitialBootstrapMigration,
		s.renameServerHostConfigToBaseDomain,
		s.createObservabilitySettings,
		s.createBackupFolderPath,
		s.createAlertConfiguration,
		s.createBroadcastEmailTemplate,
		s.createLatestBlogArticleDate,
		s.removeLeadingDotFromBackupFolderPath,
	}
}
