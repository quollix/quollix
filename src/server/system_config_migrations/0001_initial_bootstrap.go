package system_config_migrations

import (
	"crypto/x509"
	"encoding/pem"
	"path/filepath"

	"server/apps_basic"
	"server/backup_server"
	"server/certificates"
	"server/configs"
	"server/maintenance/retention"
	"server/tools"
	"server/users"

	"github.com/quollix/common/bootstrap"
	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

func (s *SystemConfigMigrationsProviderImpl) runInitialBootstrapMigration() error {
	u.Logger.Info(systemConfigMigrationLogMessage, "step", 1, "action", "initial bootstrap")
	steps := []func() error{
		s.createAdminUserIfNotExist,
		s.setHostIfNotExist,
		s.createOidcPrivateKeyIfNotExist,
		s.createOidcEmailExposureConfigIfNotExist,
		s.createServerCertificateIfNotExist,
		s.loadEmailSettingsIfNotExist,
		s.createLetsEncryptAccountKeyIfNotExist,
		s.createAcmeAccountCreatedFlagIfNotExist,
		s.createBackupServerConfigIfItNotExist,
		s.createEmailTemplatesIfNotExist,
		s.createRetentionPolicyIfNotExist,
		s.createMaintenanceConfigIfNotExist,
		s.createVersionConfigIfNotExist,
		s.createOfficialDatabaseAppEntryIfNotExist,
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createBackupServerConfigIfItNotExist() error {
	doesBackupServerConfigExist, err := s.SshRepository.IsRemoteBackupConfigPresent()
	if err != nil {
		return err
	}
	if !doesBackupServerConfigExist {
		if err := s.SshRepository.SaveRemoteBackupRepository(backup_server.GetEmptyRemoteRepoConfigs()); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createLetsEncryptAccountKeyIfNotExist() error {
	isSet, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.AcmeAccountPrivateKey)
	if err != nil {
		return err
	}
	if isSet {
		return nil
	}

	privateKeyPemBytes, err := certificates.GenerateAcmeAccountPrivateKeyPemBytes()
	if err != nil {
		return err
	}

	return s.ConfigsRepo.SetConfig(configs.ConfigKeys.AcmeAccountPrivateKey, string(privateKeyPemBytes))
}

func (s *SystemConfigMigrationsProviderImpl) loadEmailSettingsIfNotExist() error {
	isEmailConfigPresent, err := s.EmailRepo.IsEmailConfigPresent()
	if err != nil {
		return err
	}
	if !isEmailConfigPresent {
		if err := s.EmailRepo.SaveEmailConfig(configs.GetEmptyEmailConfig()); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createServerCertificateIfNotExist() error {
	if err := s.CertificatePersister.LoadCertificateFromHostSystemToDatabaseIfExist(); err != nil {
		return err
	}

	isCertificatePresent, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.CertificatePemBundle)
	if err != nil {
		return err
	}

	if isCertificatePresent {
		return nil
	}

	certBundle, err := s.CertificateService.GenerateUniversalSelfSignedCert()
	if err != nil {
		return err
	}
	return s.CertificateService.ReplaceCertificate(certBundle)
}

func (s *SystemConfigMigrationsProviderImpl) createOidcPrivateKeyIfNotExist() error {
	ok, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.OidcPrivateKey)
	if err != nil {
		return err
	}
	if !ok {
		key, err := certificates.GenerateRsaKey()
		if err != nil {
			return u.Logger.NewError(err.Error())
		}

		der := x509.MarshalPKCS1PrivateKey(key)
		pemBytes := pem.EncodeToMemory(&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: der,
		})

		if err := s.ConfigsRepo.SetConfig(configs.ConfigKeys.OidcPrivateKey, string(pemBytes)); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createOidcEmailExposureConfigIfNotExist() error {
	isSet, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.ExposeRealEmailInOidcToken)
	if err != nil {
		return err
	}
	if isSet {
		return nil
	}

	return s.OidcEmailService.SaveExposeRealEmailInOidcToken(false)
}

func (s *SystemConfigMigrationsProviderImpl) createOfficialDatabaseAppEntryIfNotExist() error {
	doesAppExist, err := s.AppRepo.DoesAppExist(u.OfficialDatabaseAppName)
	if err != nil {
		return err
	}
	if doesAppExist {
		return nil
	}

	composeFilePath := filepath.Join(s.DirectoryProvider.GetOfficialDatabaseDockerDir(), s.Config.OfficialDatabaseComposeFileName)
	appBytes, err := s.OsWrapper.ReadFile(composeFilePath)
	if err != nil {
		return u.Logger.NewError(err.Error(), "compose_file_path", composeFilePath)
	}
	// client credentials not needed for postgres, since OIDC is not possible here, but keeping it for consistency
	clientId, clientSecret, err := s.ClientCredentialsGenerator.Generate()
	if err != nil {
		return err
	}
	appSecret, err := s.AuthHelper.GenerateSecret()
	if err != nil {
		return err
	}
	postgres, exists, err := s.ComposeExtractor.ExtractPostgresService(appBytes)
	if err != nil {
		return err
	}
	if !exists {
		return u.Logger.NewError("official database compose file has no PostgreSQL service", "compose_file_path", composeFilePath)
	}
	_, version, _ := u.SplitTag(postgres.ImageTag)
	app := apps_basic.NewRepoApp(
		u.OfficialMaintainer,
		u.OfficialDatabaseAppName,
		version,
		api.Policies.AdminOnlyAccessPolicy,
		"1",
		clientId,
		clientSecret,
		appSecret,
		SamplePostgresCreationDate,
		appBytes,
		true,
		false, // disabling auto updates for postgres, since it is managed by quollix itself
		true,
	)
	return s.AppService.UpsertAppInDatabase(app)
}

func (s *SystemConfigMigrationsProviderImpl) setHostIfNotExist() error {
	ok, err := s.ConfigsRepo.IsConfigSet(legacyServerHostConfigKey)
	if err != nil {
		return err
	}
	if !ok {
		return s.ConfigsRepo.SetConfig(legacyServerHostConfigKey, "localhost")
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createAdminUserIfNotExist() error {
	doesAdminExist, err := s.UserRepo.DoesAnyAdminUserExist()
	if err != nil {
		return err
	}

	if doesAdminExist {
		return nil
	} else {
		return s.createAdminsUser()
	}
}

func (s *SystemConfigMigrationsProviderImpl) createAdminsUser() error {
	adminName, adminPassword, err := bootstrap.GetInitialAdminCredentials(DefaultInitialAdminName)
	if err != nil {
		return err
	}

	hashedPassword, err := s.AuthHelper.SaltAndHash(adminPassword)
	if err != nil {
		return err
	}
	user := users.NewUser(
		adminName,
		initialAdminEmail(adminName),
		hashedPassword,
		"",
		tools.DefaultTime,
		true,
		"",
		tools.DefaultTime,
		s.OsWrapper.Now(),
	)

	_, err = s.UserRepo.CreateUser(user)
	if err != nil {
		return err
	}
	return nil
}

func initialAdminEmail(adminName string) string {
	return adminName + "@example.invalid"
}

func (s *SystemConfigMigrationsProviderImpl) createEmailTemplatesIfNotExist() error {
	doesInvitationEmailTemplateExist, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.InvitationEmailTemplate)
	if err != nil {
		return err
	}
	if !doesInvitationEmailTemplateExist {
		if err := s.ConfigsRepo.SetConfig(configs.ConfigKeys.InvitationEmailTemplate, users.DefaultInvitationEmailTemplate); err != nil {
			return err
		}
	}

	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createRetentionPolicyIfNotExist() error {
	isSet, err := s.RetentionPolicyRepository.IsRetentionPolicySet()
	if err != nil {
		return err
	}
	if !isSet {
		defaultPolicy := retention.GetDefaultRetentionPolicy()
		if err := s.RetentionPolicyRepository.SetRetentionPolicy(defaultPolicy); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createMaintenanceConfigIfNotExist() error {
	isSet, err := s.MaintenanceRepo.IsMaintenanceConfigSet()
	if err != nil {
		return err
	}
	if isSet {
		return nil
	}

	maintenanceWindowStartHour := 2
	defaultIanaTimeZone := "Europe/London"
	nextMaintenanceAtUtc, err := s.MaintenanceServiceHelper.CalculateNextMaintenanceAtUtc(s.OsWrapper.Now(), defaultIanaTimeZone, maintenanceWindowStartHour)
	if err != nil {
		return err
	}

	config := &api.MaintenanceConfig{
		MaintenanceWindowStartHour: maintenanceWindowStartHour,
		NextMaintenanceAt:          *nextMaintenanceAtUtc,
		IanaTimezone:               defaultIanaTimeZone,
	}
	return s.MaintenanceRepo.SetMaintenanceConfig(config)
}

func (s *SystemConfigMigrationsProviderImpl) createVersionConfigIfNotExist() error {
	isSet, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.ApplicationVersion)
	if err != nil {
		return err
	}
	if !isSet {
		if err := s.ConfigsRepo.SetConfig(configs.ConfigKeys.ApplicationVersion, tools.ApplicationVersion); err != nil {
			return err
		}
	}
	return nil
}

func (s *SystemConfigMigrationsProviderImpl) createAcmeAccountCreatedFlagIfNotExist() error {
	isSet, err := s.ConfigsRepo.IsConfigSet(configs.ConfigKeys.AcmeAccountRegistered)
	if err != nil {
		return err
	}
	if !isSet {
		if err := s.ConfigsRepo.SetConfig(configs.ConfigKeys.AcmeAccountRegistered, "false"); err != nil {
			return err
		}
	}
	return nil
}
