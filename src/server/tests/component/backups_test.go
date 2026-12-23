//go:build component

package component

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"server/backup_server"
	"server/certificates"
	"server/system_config_migrations"
	"server/tools"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
	"github.com/quollix/common/quollix/api_client"
	u "github.com/quollix/common/utils"
)

const notExistingBackupId = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestBackupLifecycle(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	_, err := InstallAndStartSample(t, client, "2.0")
	assert.Nil(t, err)
	configureBackupRepo(t, client)

	appBackups, err := client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appBackups))

	assert.Nil(t, CreateSampleBackup(t, client))
	// we create two backups to check if backend can handle this, and backup operations are heavy so we combine this feature with whole lifecycle flow
	assert.Nil(t, CreateSampleBackup(t, client))

	appBackups, err = client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(appBackups))

	for _, backup := range appBackups {
		assert.Equal(t, tools.SampleMaintainer, backup.Maintainer)
		assert.Equal(t, tools.SampleApp, backup.AppName)
		assert.Equal(t, "2.0", backup.VersionName)
		assert.Equal(t, tools.SampleAppVersion2CreationTimestamp, backup.VersionCreationTimestamp)
		assert.Equal(t, tools.ManualBackupDescription, backup.Description)
		assert.True(t, backup.BackupCreationTimestamp.Before(time.Now()))
		assert.True(t, backup.BackupCreationTimestamp.After(time.Now().Add(-1*time.Minute)))
		assert.Equal(t, backup.ApplicationVersion, tools.ApplicationVersion)
	}

	assert.Nil(t, client.Backups.Delete([]string{appBackups[0].BackupId, appBackups[1].BackupId}))

	appBackups, err = client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appBackups))
}

func TestBackupOperationsRequireRepoConfigured(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	app, err := InstallSample(t, client, "2.0")
	assert.Nil(t, err)

	err = client.Backups.Create(app.AppId)
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.ErrBackupRepoNotConfigured)

	err = client.Backups.Delete([]string{notExistingBackupId})
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.ErrBackupRepoNotConfigured)

	err = client.Backups.Restore(notExistingBackupId)
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.ErrBackupRepoNotConfigured)

	_, err = client.Backups.ListAppsInRepository()
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.ErrBackupRepoNotConfigured)

	_, err = client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.ErrBackupRepoNotConfigured)
}

func TestAppListingInBackupRepo(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	_, err := InstallAndStartSample(t, client, "2.0")
	assert.Nil(t, err)

	configureBackupRepoWithSettings(t, client, backup_server.GetSampleRemoteRepo())
	assertAppsNumbersInBackupRepo(t, client, 0)

	assert.Nil(t, CreateSampleBackup(t, client))
	assertAppsNumbersInBackupRepo(t, client, 1)
}

func TestBackupsAreIsolatedByRemoteFolder(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	_, err := InstallAndStartSample(t, client, "2.0")
	assert.Nil(t, err)

	repo := backup_server.GetSampleRemoteRepo()
	repo.BackupFolderPath = "/config/backups1"
	configureBackupRepoWithSettings(t, client, repo)
	assert.Nil(t, CreateSampleBackup(t, client))
	assertAppsNumbersInBackupRepo(t, client, 1)

	repo.BackupFolderPath = "backups2"
	configureBackupRepoWithSettings(t, client, repo)
	assertAppsNumbersInBackupRepo(t, client, 0)
	assert.Nil(t, CreateSampleBackup(t, client))
	assertAppsNumbersInBackupRepo(t, client, 1)

	assert.Nil(t, client.Backups.PurgeServer(&api.PurgeBackupServerRequest{
		Host:             repo.Host,
		SshPort:          repo.SshPort,
		SshUser:          repo.SshUser,
		SshPassword:      repo.SshPassword,
		SshKnownHosts:    repo.SshKnownHosts,
		BackupFolderPath: repo.BackupFolderPath,
	}))
	configureBackupRepoWithSettings(t, client, repo)
	assertAppsNumbersInBackupRepo(t, client, 0)

	repo.BackupFolderPath = "/config/backups1"
	configureBackupRepoWithSettings(t, client, repo)
	assertAppsNumbersInBackupRepo(t, client, 1)
}

func TestFileBackupAndRestore(t *testing.T) {
	fixture := createSampleAppWithBackupAndDeleteIt(t, func(client *api_client.QuollixClient, app *api.AdminAppDto) {
		appClient := GetSampleAppClient(t, client)
		assert.Nil(t, storeStringInSampleApp(appClient, "sample string"))

		appResponseString, err := readStringFromSampleApp(appClient)
		assert.Nil(t, err)
		assert.Equal(t, "sample string", appResponseString)
	})
	defer fixture.client.Test.ResetTestState()

	assert.Nil(t, fixture.client.Backups.Restore(fixture.backup.BackupId))

	appClient := GetSampleAppClient(t, fixture.client)
	appResponseString, err := readStringFromSampleApp(appClient)
	assert.Nil(t, err)
	assert.Equal(t, "sample string", appResponseString)
}

func TestDatabaseBackupAndRestore(t *testing.T) {
	client := prepareSshRemoteServerSetup(t)
	defer client.Test.ResetTestState()

	certificateBeforeBackup, err := client.Certificates.DownloadCertificateBundleBytes()
	assert.Nil(t, err)
	certificateLeafBeforeBackup := ExtractLeafCertificateDerBytesFromBundle(t, certificateBeforeBackup)

	InviteUserAndSetPassword(t, client, SampleUsername, SampleUserPassword, SampleUserEmail)

	installedApps := ListInstalledApps(t, client)
	assert.Equal(t, 1, len(installedApps))
	postgresApp := installedApps[0]

	app, err := InstallAndStartSample(t, client, tools.SampleAppVersion2Name)
	assert.Nil(t, err)
	assert.Nil(t, client.Apps.SetAccessPolicy(app.AppId, api.Policies.AdminOnlyAccessPolicy))
	assert.Nil(t, client.AppDomains.Add(learningDomain, containerNameForApp(app.AppName)))
	assert.Nil(t, client.Redirects.Add(sampleRedirectSourceDomain, sampleRedirectTargetDomain))
	assert.Nil(t, client.Backups.Create(postgresApp.AppId))

	assert.Nil(t, client.Apps.SetAccessPolicy(app.AppId, api.Policies.PublicAccessPolicy))
	assert.Nil(t, client.AppDomains.Delete(learningDomain))
	assert.Nil(t, client.Redirects.Delete(sampleRedirectSourceDomain))

	certificateService := certificates.CertificateServiceImpl{}
	updatedCertificate, err := certificateService.GenerateUniversalSelfSignedCert()
	assert.Nil(t, err)
	assert.Nil(t, client.Certificates.UploadCertificateBundle(updatedCertificate.GetBytes()))

	testuser := GetRequiredUserByUsername(t, client, SampleUsername)
	assert.Equal(t, 2, len(ListUsers(t, client)))
	assert.Nil(t, client.Users.Delete(testuser.Id))
	assert.Equal(t, 1, len(ListUsers(t, client)))

	backup := getSingleBackup(t, client, u.OfficialMaintainer, u.OfficialDatabaseAppName)
	assert.Nil(t, client.Backups.Restore(backup.BackupId))

	assert.Equal(t, 2, len(ListUsers(t, client)))
	_ = assertPostgresDetails(t, client)

	status, headers, _, err := requestSampleAppWithUrlNoRedirect(learningHttpsUrl, nil)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusFound, status)
	assert.True(t, strings.Contains(headers.Get("Location"), api.Paths.FrontendAppOpen))
	status, headers, _, err = requestSampleAppWithUrlNoRedirect(sampleRedirectSourceURL, nil)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusFound, status)
	assert.Equal(t, sampleRedirectTargetURL, headers.Get("Location"))

	restoredCertificate, err := client.Certificates.DownloadCertificateBundleBytes()
	assert.Nil(t, err)
	assert.Equal(t, certificateLeafBeforeBackup, ExtractLeafCertificateDerBytesFromBundle(t, restoredCertificate))
	assert.Equal(t, certificateLeafBeforeBackup, GetServerLeafCertificateDerBytes(t))
}

func TestRestoreAppMetaData(t *testing.T) {
	var originalSharedSecret string
	var originalVersionSecret string
	fixture := createSampleAppWithBackupAndDeleteIt(t, func(client *api_client.QuollixClient, app *api.AdminAppDto) {
		assert.Nil(t, client.Apps.SetEnabledProfiles(app.AppId, []string{"editor"}))
		app.AccessPolicy = api.Policies.PublicAccessPolicy
		assert.Nil(t, client.Apps.SetAccessPolicy(app.AppId, api.Policies.PublicAccessPolicy))
		assert.True(t, app.AutomaticUpdatesEnabled)
		assert.True(t, app.AutomaticBackupsEnabled)
		app.AutomaticUpdatesEnabled = false
		app.AutomaticBackupsEnabled = false
		assert.Nil(t, client.Apps.UpdateMaintenanceSettings(app.AppId, false, false))

		appClient := GetSampleAppClient(t, client)
		originalSharedSecret = readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_SHARED")
		originalVersionSecret = readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_VERSION_TWO")
	})
	defer fixture.client.Test.ResetTestState()

	assert.Nil(t, fixture.client.Backups.Restore(fixture.backup.BackupId))

	restoredApp := GetInstalledSample(t, fixture.client)
	assertAppState(t, fixture.originalApp, restoredApp)
	assert.Equal(t, []string{"editor"}, restoredApp.EnabledProfiles)

	appClient := GetSampleAppClient(t, fixture.client)
	assert.Equal(t, originalSharedSecret, readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_SHARED"))
	assert.Equal(t, originalVersionSecret, readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_VERSION_TWO"))
	assert.Nil(t, AssertSampleAppDefaultContent(fixture.client, false))
}

func TestRestoreAppSecretsOverwriteInstalledAppSecrets(t *testing.T) {
	var backupSharedSecret string
	var backupVersionSecret string
	fixture := createSampleAppWithBackupAndDeleteIt(t, func(client *api_client.QuollixClient, app *api.AdminAppDto) {
		appClient := GetSampleAppClient(t, client)
		backupSharedSecret = readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_SHARED")
		backupVersionSecret = readRequiredSampleAppEnvValue(t, appClient, "SECRET_SAMPLE_VERSION_TWO")
	})
	defer fixture.client.Test.ResetTestState()

	_, err := InstallAndStartSample(t, fixture.client, "2.0")
	assert.Nil(t, err)
	installedAppClient := GetSampleAppClient(t, fixture.client)
	assert.True(t, backupSharedSecret != readRequiredSampleAppEnvValue(t, installedAppClient, "SECRET_SAMPLE_SHARED"))
	assert.True(t, backupVersionSecret != readRequiredSampleAppEnvValue(t, installedAppClient, "SECRET_SAMPLE_VERSION_TWO"))

	assert.Nil(t, fixture.client.Backups.Restore(fixture.backup.BackupId))

	restoredAppClient := GetSampleAppClient(t, fixture.client)
	assert.Equal(t, backupSharedSecret, readRequiredSampleAppEnvValue(t, restoredAppClient, "SECRET_SAMPLE_SHARED"))
	assert.Equal(t, backupVersionSecret, readRequiredSampleAppEnvValue(t, restoredAppClient, "SECRET_SAMPLE_VERSION_TWO"))
}

func configureBackupRepo(t *testing.T, client *api_client.QuollixClient) {
	repo := backup_server.GetSampleRemoteRepo()
	repo.BackupFolderPath = "/config/backups1"
	configureBackupRepoWithSettings(t, client, repo)
}

func configureBackupRepoWithSettings(t *testing.T, client *api_client.QuollixClient, repo *api.BackupServerConfigs) {

	knownHosts, err := client.Settings.GetKnownHosts(repo)
	assert.Nil(t, err)
	assert.True(t, strings.Contains(knownHosts, "["+repo.Host+"]:2222"))

	repo.SshKnownHosts = knownHosts

	assert.Nil(t, client.Settings.SaveSshConfigs(repo))
}

func prepareSshRemoteServerSetup(t *testing.T) *api_client.QuollixClient {
	client := GetClientAndLogin(t)
	configureBackupRepo(t, client)
	return client
}

func getSingleBackup(t *testing.T, client *api_client.QuollixClient, maintainer string, appName string) api.BackupInfo {
	appBackups, err := client.Backups.ListByApp(maintainer, appName)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(appBackups))
	return appBackups[0]
}

func assertAppBackupsCount(t *testing.T, client *api_client.QuollixClient, maintainer string, appName string, expectedCount int) {
	appBackups, err := client.Backups.ListByApp(maintainer, appName)
	assert.Nil(t, err)
	assert.Equal(t, expectedCount, len(appBackups))
}

func assertAppsNumbersInBackupRepo(t *testing.T, client *api_client.QuollixClient, expectedAppNumberInBackupRepo int) {
	backupRepoApps, err := client.Backups.ListAppsInRepository()
	assert.Nil(t, err)
	assert.Equal(t, expectedAppNumberInBackupRepo, len(backupRepoApps))
}

func assertAppState(t *testing.T, expected *api.AdminAppDto, actual *api.AdminAppDto) {
	assert.Equal(t, expected.Maintainer, actual.Maintainer)
	assert.Equal(t, expected.AppName, actual.AppName)
	assert.Equal(t, expected.VersionName, actual.VersionName)
	assert.Equal(t, expected.VersionCreationTimestamp, actual.VersionCreationTimestamp)
	assert.Equal(t, expected.Port, actual.Port)
	assert.Equal(t, expected.AccessPolicy, actual.AccessPolicy)
	assert.Equal(t, expected.IsOfficialDatabaseApp, actual.IsOfficialDatabaseApp)
	assert.Equal(t, expected.VersionContent, actual.VersionContent)
	assert.Equal(t, expected.IsRunning, actual.IsRunning)
	assert.Equal(t, expected.ClientId, actual.ClientId)
	assert.Equal(t, expected.ClientSecret, actual.ClientSecret)
	assert.Equal(t, expected.AppSecret, actual.AppSecret)
	assert.Equal(t, expected.AutomaticUpdatesEnabled, actual.AutomaticUpdatesEnabled)
	assert.Equal(t, expected.AutomaticBackupsEnabled, actual.AutomaticBackupsEnabled)
}

func assertPostgresDetails(t *testing.T, client *api_client.QuollixClient) api.AdminAppDto {
	installedApps := ListInstalledApps(t, client)

	var postgresApp api.AdminAppDto
	for _, app := range installedApps {
		if app.AppName == u.OfficialDatabaseAppName {
			postgresApp = app
		}
	}

	assert.True(t, postgresApp.IsRunning)
	assert.Equal(t, u.OfficialMaintainer, postgresApp.Maintainer)
	assert.Equal(t, u.OfficialDatabaseAppName, postgresApp.AppName)
	assert.Equal(t, system_config_migrations.DefaultPostgresVersion, postgresApp.VersionName)
	assert.Equal(t, api.Policies.AdminOnlyAccessPolicy, postgresApp.AccessPolicy)

	return postgresApp
}

type SampleAppBackupFixture struct {
	client      *api_client.QuollixClient
	app         *api.AdminAppDto
	originalApp *api.AdminAppDto
	backup      api.BackupInfo
}

func createSampleAppWithBackupAndDeleteIt(t *testing.T, beforeBackup func(client *api_client.QuollixClient, app *api.AdminAppDto)) SampleAppBackupFixture {
	client := prepareSshRemoteServerSetup(t)

	app, err := InstallAndStartSample(t, client, "2.0")
	assert.Nil(t, err)

	if beforeBackup != nil {
		beforeBackup(client, app)
	}

	originalApp := GetInstalledSample(t, client)

	assert.Nil(t, client.Backups.Create(originalApp.AppId))
	assert.Nil(t, client.Apps.Delete(originalApp.AppId))
	assertAppBackupsCount(t, client, tools.SampleMaintainer, tools.SampleApp, 1)

	backup := getSingleBackup(t, client, tools.SampleMaintainer, tools.SampleApp)

	return SampleAppBackupFixture{
		client:      client,
		app:         app,
		originalApp: originalApp,
		backup:      backup,
	}
}

func TestWrongEncryptionPassword_PurgeBackupServerAndRecreateWithNewPassword(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	repo := backup_server.GetSampleRemoteRepo()
	repo.BackupFolderPath = "/config/backups1"
	knownHosts, err := client.Settings.GetKnownHosts(repo)
	assert.Nil(t, err)
	repo.SshKnownHosts = knownHosts

	assert.Nil(t, client.Settings.SaveSshConfigs(repo))

	repo.EncryptionPassword = "wrongpassword"

	err = client.Settings.SaveSshConfigs(repo)
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.WrongEncryptionPasswordErr)

	assert.Nil(t, client.Backups.PurgeServer(&api.PurgeBackupServerRequest{
		Host:             repo.Host,
		SshPort:          repo.SshPort,
		SshUser:          repo.SshUser,
		SshPassword:      repo.SshPassword,
		SshKnownHosts:    repo.SshKnownHosts,
		BackupFolderPath: repo.BackupFolderPath,
	}))
	assert.Nil(t, client.Settings.SaveSshConfigs(repo))
}

func TestDeletionOfTwoBackupsAtOnce(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	_, err := InstallAndStartSample(t, client, "2.0")
	assert.Nil(t, err)
	configureBackupRepo(t, client)

	assert.Nil(t, CreateSampleBackup(t, client))
	assert.Nil(t, CreateSampleBackup(t, client))

	appBackups, err := client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(appBackups))

	var backupIds []string
	for _, backup := range appBackups {
		backupIds = append(backupIds, backup.BackupId)
	}

	assert.Nil(t, client.Backups.Delete(backupIds))

	appBackups, err = client.Backups.ListByApp(tools.SampleMaintainer, tools.SampleApp)
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appBackups))
}

func TestCantUpdateAppWithoutVolumes(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	sampleApp, err := InstallSample(t, client, "0.0")
	assert.Nil(t, err)
	configureBackupRepo(t, client)

	err = client.Backups.Create(sampleApp.AppId)
	u.AssertDeepStackErrorFromRequest(t, err, backup_server.CantBackupAppWithoutVolumes)
}
