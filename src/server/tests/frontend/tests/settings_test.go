//go:build frontend

package frontend

import (
	"testing"

	"server/backup_server"
	"server/certificates"
	"server/configs"
	"server/tests/component"
	"server/tests/frontend_pages"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
	"github.com/quollix/common/validation"
)

func TestSettingsBaseDomain(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.GoToSettingsPage().
		AssertBaseDomainValue("localhost").
		ChangeBaseDomain("localhost2").
		SaveBaseDomainAndAssertSuccessSnackbar()

	host, err := frame.Client.Settings.GetBaseDomainValue()
	assert.Nil(t, err)
	assert.Equal(t, "localhost2", host)
}

func TestSettingsCertificateDnsChallenge(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.GoToSettingsPage().
		StartDnsChallenge().
		AssertCertificateOperationText("finished sample base and wildcard certificate generation successfully").
		AssertDnsChallengeResult("_acme-challenge.localhost", certificates.SampleBaseKeyAuth+"\n"+certificates.SampleWildcardKeyAuth)
}

func TestSettingsCertificateReset(t *testing.T) {
	frame := frontend_pages.Setup(t)
	assert.Nil(t, frame.Client.Certificates.Reset())
	defer frame.Client.Test.ResetTestState()

	beforeResetBundleBytes, err := frame.Client.Certificates.DownloadCertificateBundleBytes()
	assert.Nil(t, err)
	beforeResetDownloadedLeafDerBytes := component.ExtractLeafCertificateDerBytesFromBundle(t, beforeResetBundleBytes)
	component.AssertServerUsesCertificateBundle(t, beforeResetBundleBytes)

	frame.Pages.GoToSettingsPage().
		ResetCertificateAndAssertSuccessSnackbar()

	afterResetBundleBytes, err := frame.Client.Certificates.DownloadCertificateBundleBytes()
	assert.Nil(t, err)
	afterResetDownloadedLeafDerBytes := component.ExtractLeafCertificateDerBytesFromBundle(t, afterResetBundleBytes)
	component.AssertServerUsesCertificateBundle(t, afterResetBundleBytes)

	assert.NotEqual(t, beforeResetBundleBytes, afterResetBundleBytes)
	assert.NotEqual(t, beforeResetDownloadedLeafDerBytes, afterResetDownloadedLeafDerBytes)
}

func TestSettingsBackupServerFlow(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()
	expected := backup_server.GetSampleRemoteRepo()
	expected.BackupFolderPath = "backups2"

	page := frame.Pages.GoToSettingsPage().
		AssertBackupServerFormValues(&api.BackupServerConfigs{}).
		EnterBackupServerFolderPath(expected.BackupFolderPath).
		EnterBackupServerHostAndPortAndGetKnownHostsAndAssertValid(expected.Host, expected.SshPort)

	expected.SshKnownHosts = page.GetBackupServerKnownHosts()
	err := validation.Validate("SshKnownHosts", validation.FieldKnownHosts, expected.SshKnownHosts)
	assert.Nil(t, err)

	page.
		EnterBackupServerSshUserAndPassword(expected.SshUser, expected.SshPassword).
		TestBackupServerConnectionAndAssertSuccess().
		EnterBackupServerEncryptionPassword(expected.EncryptionPassword).
		SetBackupServerEnabled(true).
		SaveBackupServerAndAssertSuccessSnackbar()

	frame.Assert.AppOperationFinished()
	page.WaitUntilBackupServerConfigMatches(expected)

	frame.Browser.ReloadPage()
	page.AssertBackupServerFormValues(expected)

	emptyConfig := &api.BackupServerConfigs{}
	frame.Pages.SettingsPage.
		ResetBackupServerAndAssertSuccessSnackbar().
		AssertBackupServerFormValues(emptyConfig)

	frame.Browser.ReloadPage()
	page.AssertBackupServerFormValues(emptyConfig)
}

func TestSettingsBackupServerPurgeFlow(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	expected := backup_server.GetSampleRemoteRepo()
	var err error
	expected.SshKnownHosts, err = frame.Client.Settings.GetKnownHosts(expected)
	assert.Nil(t, err)
	assert.Nil(t, frame.Client.Settings.SaveSshConfigs(expected))

	page := frame.Pages.GoToSettingsPage()
	page.AssertBackupServerFormValues(expected).
		EnterBackupServerEncryptionPassword("newpassword").
		SetBackupServerEnabled(true).
		SaveBackupServerAndAssertErrorSnackbar(backup_server.WrongEncryptionPasswordErr)

	_, err = frame.Client.Parent.DoRequest(api.Paths.BackendSettingsSshConfigsReset, nil)
	assert.Nil(t, err)

	frame.Browser.ReloadPage()
	emptyConfig := &api.BackupServerConfigs{}
	frame.Pages.SettingsPage.AssertBackupServerFormValues(emptyConfig)

	frame.Pages.SettingsPage.
		EnterBackupServerHostAndPortAndGetKnownHostsAndAssertValid(expected.Host, expected.SshPort)
	frame.Pages.SettingsPage.EnterBackupServerFolderPath(expected.BackupFolderPath)

	expected.SshKnownHosts = frame.Pages.SettingsPage.GetBackupServerKnownHosts()
	err = validation.Validate("SshKnownHosts", validation.FieldKnownHosts, expected.SshKnownHosts)
	assert.Nil(t, err)

	page.EnterBackupServerSshUserAndPassword(expected.SshUser, expected.SshPassword).
		PurgeBackupServerAndAssertSuccessSnackbar().
		WaitUntilBackupServerConfigMatches(emptyConfig).
		EnterBackupServerEncryptionPassword("newpassword").
		SetBackupServerEnabled(true).
		SaveBackupServerAndAssertSuccessSnackbar()

	// Due to the known 'NETWORK_CHANGED' case, the success snackbar appears while the underlying request is still ongoing. This makes deferred cleanup run before that tail work has finished, the SSH settings is written back after cleanup and leave dirty state, making subsequent tests potentially fail. For this reason, we have to wait until the operation is finished.
	frame.Assert.AppOperationFinished()

	savedConfig, err := frame.Client.Settings.ReadSshConfigs()
	assert.Nil(t, err)
	expected.EncryptionPassword = "newpassword"
	assert.Equal(t, *expected, *savedConfig)
}

func TestSettingsBackupServerPasswordVisibility(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.GoToSettingsPage().
		EnterBackupServerSshPassword("sshpassword").
		AssertBackupServerSshPasswordVisibility(false).
		AssertBackupServerSshPasswordValue("sshpassword").
		ToggleBackupServerSshPasswordVisibility().
		AssertBackupServerSshPasswordVisibility(true).
		AssertBackupServerSshPasswordValue("sshpassword").
		ToggleBackupServerSshPasswordVisibility().
		AssertBackupServerSshPasswordVisibility(false).
		AssertBackupServerSshPasswordValue("sshpassword").
		EnterBackupServerEncryptionPassword("restic-password").
		AssertBackupServerEncryptionPasswordVisibility(false).
		AssertBackupServerEncryptionPasswordValue("restic-password").
		ToggleBackupServerEncryptionPasswordVisibility().
		AssertBackupServerEncryptionPasswordVisibility(true).
		AssertBackupServerEncryptionPasswordValue("restic-password").
		ToggleBackupServerEncryptionPasswordVisibility().
		AssertBackupServerEncryptionPasswordVisibility(false).
		AssertBackupServerEncryptionPasswordValue("restic-password")
}

func TestSettingsMaintenanceScheduleFlow(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.GoToSettingsPage().
		EnterMaintenanceTimezone("Europe/").
		AssertMaintenanceTimezoneValue("Europe/").
		AssertMaintenanceTimezoneOptionPresent("Europe/London").
		AssertMaintenanceTimezoneOptionPresent("Europe/Berlin").
		EnterMaintenanceTimezone("Europe/London").
		AssertMaintenanceTimezoneValue("Europe/London").
		AssertMaintenanceWindowOptionCount(24).
		SelectMaintenanceWindow("10:00-11:00").
		AssertSelectedMaintenanceWindow("10:00-11:00").
		SaveMaintenanceConfigAndAssertSuccessSnackbar().
		AssertNextMaintenanceExecutionHour(10)

	frame.Browser.ReloadPage()
	frame.Pages.SettingsPage.
		AssertMaintenanceTimezoneValue("Europe/London").
		AssertSelectedMaintenanceWindow("10:00-11:00").
		AssertNextMaintenanceExecutionHour(10)
}

func TestSettingsRetentionPolicyFlow(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	expected := &api.RetentionPolicy{
		KeepPreUpdate: 10,
		KeepDaily:     11,
		KeepWeekly:    12,
		KeepMonthly:   13,
		KeepYearly:    14,
	}

	frame.Pages.GoToSettingsPage().
		EnterRetentionPolicyValues(expected).
		SaveRetentionPolicyAndAssertSuccessSnackbar()

	frame.Browser.ReloadPage()
	frame.Pages.SettingsPage.AssertRetentionPolicyValues(expected)
}

func TestSettingsObservability(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()
	expected := configs.NewObservabilitySettings(14, 10, 60, 420, 660, 5400)
	frame.Pages.GoToSettingsPage().
		AssertObservabilitySettings(configs.NewObservabilitySettings(30, 5, 30, 300, 300, 3600)).
		EnterObservabilitySettings(expected).
		SaveObservabilitySettingsAndAssertSuccessSnackbar()
	frame.Browser.ReloadPage()
	frame.Pages.SettingsPage.AssertObservabilitySettings(expected)
}
