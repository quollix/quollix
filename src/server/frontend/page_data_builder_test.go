package frontend

import (
	"testing"
	"time"

	"server/alerts"
	"server/app_store"
	"server/apps_basic"
	"server/backup_server"
	"server/configs"
	"server/maintenance/retention"
	"server/oidc_client"
	"server/oidc_provider"
	"server/tools"
	"server/users"

	"github.com/quollix/common/assert"
	api "github.com/quollix/common/quollix/api"
	"github.com/quollix/common/store"
	u "github.com/quollix/common/utils"
)

type frontendBuilderTestObjects struct {
	ObservabilityRepo          *configs.ObservabilityRepositoryMock
	Builder                    *FrontendPageDataBuilderImpl
	AppService                 *apps_basic.AppServiceMock
	AppRepo                    *apps_basic.AppRepositoryMock
	ComposeSecretExtractor     *apps_basic.ComposeSecretExtractorMock
	UserRepo                   *users.UserRepositoryMock
	ConfigsRepo                *configs.ConfigsRepositoryMock
	ConfigsService             *configs.ConfigsServiceMock
	SshRepositoryConfigService *backup_server.SshRepositoryServiceMock
	AppStoreClient             *app_store.AppStoreClientLeanMock
	SshRepo                    *backup_server.SshRepositoryMock
	MaintenanceRepo            *configs.MaintenanceRepositoryMock
	RetentionRepo              *retention.RetentionPolicyRepositoryMock
	OsWrapper                  *tools.CommonOsWrapperMock
	TimezoneProvider           *tools.TimezoneProviderMock
	EmailRepo                  *configs.EmailRepositoryMock
	OidcAuthProviderRepo       *oidc_client.OidcAuthProviderRepositoryMock
	OidcRelyingPartyRepo       *oidc_provider.OidcRelyingPartyRepositoryMock
}

func getTestObjects(t *testing.T) frontendBuilderTestObjects {
	appService := apps_basic.NewAppServiceMock(t)
	appRepo := apps_basic.NewAppRepositoryMock(t)
	composeSecretExtractor := apps_basic.NewComposeSecretExtractorMock(t)
	userRepo := users.NewUserRepositoryMock(t)
	configsRepo := configs.NewConfigsRepositoryMock(t)
	configsService := configs.NewConfigsServiceMock(t)
	sshRepositoryConfigService := backup_server.NewSshRepositoryServiceMock(t)
	appStoreClient := app_store.NewAppStoreClientLeanMock(t)
	sshRepo := backup_server.NewSshRepositoryMock(t)
	maintenanceRepo := configs.NewMaintenanceRepositoryMock(t)
	observabilityRepo := configs.NewObservabilityRepositoryMock(t)
	retentionRepo := retention.NewRetentionPolicyRepositoryMock(t)
	osWrapper := tools.NewCommonOsWrapperMock(t)
	timezoneProvider := tools.NewTimezoneProviderMock(t)
	emailRepo := configs.NewEmailRepositoryMock(t)
	oidcAuthProviderRepo := oidc_client.NewOidcAuthProviderRepositoryMock(t)
	oidcRelyingPartyRepo := oidc_provider.NewOidcRelyingPartyRepositoryMock(t)
	oidcEmailService := &configs.OidcEmailExposureServiceImpl{ConfigsRepo: configsRepo}

	builder := &FrontendPageDataBuilderImpl{
		ObservabilityRepository:    observabilityRepo,
		AppService:                 appService,
		AppRepo:                    appRepo,
		ComposeSecretExtractor:     composeSecretExtractor,
		UserRepo:                   userRepo,
		ConfigsRepo:                configsRepo,
		ConfigsService:             configsService,
		OidcEmailService:           oidcEmailService,
		SshRepositoryConfigService: sshRepositoryConfigService,
		AppStoreClient:             appStoreClient,
		SshRepository:              sshRepo,
		MaintenanceRepo:            maintenanceRepo,
		RetentionPolicyRepo:        retentionRepo,
		OsWrapper:                  osWrapper,
		TimezoneProvider:           timezoneProvider,
		EmailRepository:            emailRepo,
		OidcAuthProviderRepo:       oidcAuthProviderRepo,
		OidcRelyingPartyRepo:       oidcRelyingPartyRepo,
		GlobalConfig:               tools.NewGlobalConfigFromEnv(),
	}

	return frontendBuilderTestObjects{
		ObservabilityRepo:          observabilityRepo,
		Builder:                    builder,
		AppService:                 appService,
		AppRepo:                    appRepo,
		ComposeSecretExtractor:     composeSecretExtractor,
		UserRepo:                   userRepo,
		ConfigsRepo:                configsRepo,
		ConfigsService:             configsService,
		SshRepositoryConfigService: sshRepositoryConfigService,
		AppStoreClient:             appStoreClient,
		SshRepo:                    sshRepo,
		MaintenanceRepo:            maintenanceRepo,
		RetentionRepo:              retentionRepo,
		OsWrapper:                  osWrapper,
		TimezoneProvider:           timezoneProvider,
		EmailRepo:                  emailRepo,
		OidcAuthProviderRepo:       oidcAuthProviderRepo,
		OidcRelyingPartyRepo:       oidcRelyingPartyRepo,
	}
}

func TestBuildSignInPage_ReturnsOidcAuthProvidersWithoutSecrets(t *testing.T) {
	testObjects := getTestObjects(t)
	testObjects.OidcAuthProviderRepo.EXPECT().ListProviders().Return([]api.OidcAuthProviderDto{
		{Id: 2, Name: "Keycloak", IssuerDomainPath: "issuer.example", ClientId: "client-id", ClientSecret: "secret"},
	}, nil)

	pageContent, err := testObjects.Builder.BuildSignInPage()

	assert.Nil(t, err)
	assert.Equal(t, []SignInOidcProviderDto{{Id: 2, Name: "Keycloak"}}, pageContent.OidcAuthProviders)
}

func TestBuildInstalledAppsPage_ForAdmin_ReturnsAdminFieldsAndSortsByMaintainerThenAppName(t *testing.T) {
	testObjects := getTestObjects(t)
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return([]api.AdminAppDto{
			{AppId: "3", Maintainer: "b-maintainer", AppName: "a-app", VersionCreationTimestamp: now.Add(-3 * time.Hour)},
			{AppId: "2", Maintainer: "a-maintainer", AppName: "z-app", VersionCreationTimestamp: now.Add(-2 * time.Hour)},
			{
				AppId:                    "1",
				Maintainer:               "a-maintainer",
				AppName:                  "a-app",
				VersionName:              "1.0.0",
				AccessPolicy:             api.Policies.PublicAccessPolicy,
				DocsUrl:                  "https://docs.example/app",
				VersionCreationTimestamp: now.Add(-1 * time.Hour),
				IsRunning:                true,
				IsOfficialDatabaseApp:    false,
				IsOfficial:               true,
				ClientSecret:             "must-not-be-renderable",
				AppSecret:                "must-not-be-renderable",
			},
		}, nil)
	testObjects.SshRepo.EXPECT().IsRemoteBackupEnabled().Return(false, nil)
	testObjects.OsWrapper.EXPECT().Now().Return(now)

	pageContent, err := testObjects.Builder.BuildInstalledAppsPage(123, tools.AdminLevel)
	assert.Nil(t, err)

	assert.Equal(t, "a-maintainer", pageContent.Apps[0].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[0].AppName)
	assert.Equal(t, "1", pageContent.Apps[0].AppId)
	assert.Equal(t, "1.0.0", pageContent.Apps[0].VersionName)
	assert.Equal(t, api.Policies.PublicAccessPolicy, pageContent.Apps[0].AccessPolicy)
	assert.Equal(t, "https://docs.example/app", pageContent.Apps[0].DocsUrl)
	assert.Equal(t, "1h ago", pageContent.Apps[0].VersionCreationTimestampFormatted)
	assert.Equal(t, "2025-12-31 23:00:00", pageContent.Apps[0].VersionCreationTimestampTooltip)
	assert.True(t, pageContent.Apps[0].IsRunning)
	assert.True(t, pageContent.Apps[0].IsOfficial)
	assert.True(t, pageContent.Apps[0].IsPublic)

	assert.Equal(t, "a-maintainer", pageContent.Apps[1].Maintainer)
	assert.Equal(t, "z-app", pageContent.Apps[1].AppName)

	assert.Equal(t, "b-maintainer", pageContent.Apps[2].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[2].AppName)

	assert.False(t, pageContent.IsBackupEnabled)
}

func TestBuildInstalledAppsPage_ForNonAdmin_ReturnsLeanFieldsAndSortsByMaintainerThenAppName(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().
		ListAppsForNonAdmin(123, tools.UserLevel).
		Return([]api.NonAdminAppDto{
			{Maintainer: "b-maintainer", AppName: "a-app", IsPublic: true},
			{Maintainer: "a-maintainer", AppName: "z-app"},
			{Maintainer: "a-maintainer", AppName: "a-app"},
		}, nil)
	testObjects.SshRepo.EXPECT().IsRemoteBackupEnabled().Return(false, nil)

	pageContent, err := testObjects.Builder.BuildInstalledAppsPage(123, tools.UserLevel)
	assert.Nil(t, err)

	assert.Equal(t, []InstalledAppPageDto{
		{Maintainer: "a-maintainer", AppName: "a-app", IsRunning: true, IsOpenable: true},
		{Maintainer: "a-maintainer", AppName: "z-app", IsRunning: true, IsOpenable: true},
		{Maintainer: "b-maintainer", AppName: "a-app", IsRunning: true, IsOpenable: true, IsPublic: true},
	}, pageContent.Apps)
	assert.False(t, pageContent.IsBackupEnabled)
}

func TestIsInstalledAppOpenable(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		appName string
		want    bool
	}{
		{name: "regular app", appName: "webapp", want: true},
		{name: "Postgres app", appName: u.OfficialDatabaseAppName, want: false},
		{name: "Docker registry app", appName: tools.DockerRegistryAppName, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, isInstalledAppOpenable(testCase.appName))
		})
	}
}

func TestBuildInstalledAppsPage_ForNonAdmin_MapsIsPublic(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().
		ListAppsForNonAdmin(123, tools.UserLevel).
		Return([]api.NonAdminAppDto{{Maintainer: "a-maintainer", AppName: "a-app", IsPublic: true}}, nil)
	testObjects.SshRepo.EXPECT().IsRemoteBackupEnabled().Return(false, nil)

	pageContent, err := testObjects.Builder.BuildInstalledAppsPage(123, tools.UserLevel)
	assert.Nil(t, err)

	assert.True(t, pageContent.Apps[0].IsPublic)
}

func TestBuildInstalledAppsPage_WhenBackupEnabled_SetsFlag(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().ListAppsForNonAdmin(123, tools.UserLevel).Return([]api.NonAdminAppDto{}, nil)
	testObjects.SshRepo.EXPECT().IsRemoteBackupEnabled().Return(true, nil)

	pageContent, err := testObjects.Builder.BuildInstalledAppsPage(123, tools.UserLevel)
	assert.Nil(t, err)
	assert.True(t, pageContent.IsBackupEnabled)
}

func TestBuildUsersPage_SortsAndBuildsSetPasswordLink(t *testing.T) {
	testObjects := getTestObjects(t)

	tokenExpiration := time.Date(2026, 1, 17, 10, 0, 0, 0, time.UTC)

	testObjects.UserRepo.EXPECT().
		ListUsers().
		Return([]api.User{
			{
				Id:                             2,
				Username:                       "zara",
				Email:                          "zara@sample.com",
				IsAdmin:                        false,
				IsEnabled:                      false,
				SetPasswordToken:               "",
				SetPasswordTokenExpirationDate: tools.DefaultTime,
				CreationDate:                   time.Date(2026, 1, 16, 8, 30, 0, 0, time.UTC),
			},
			{
				Id:                             1,
				Username:                       "alice",
				Email:                          "alice@sample.com",
				IsAdmin:                        true,
				IsEnabled:                      true,
				SetPasswordToken:               "token-123",
				SetPasswordTokenExpirationDate: tokenExpiration,
				CreationDate:                   time.Date(2026, 1, 15, 9, 45, 0, 0, time.UTC),
			},
		}, nil)

	testObjects.ConfigsService.EXPECT().GetBaseDomain().Return("example.com", nil)
	testObjects.EmailRepo.EXPECT().ReadEmailConfig().Return(&u.EmailConfig{IsEnabled: true}, nil)

	pageContent, err := testObjects.Builder.BuildUsersPage()
	assert.Nil(t, err)
	assert.True(t, pageContent.IsEmailEnabled)

	assert.Equal(t, 1, pageContent.Users[0].Id)
	assert.Equal(t, "alice", pageContent.Users[0].Username)
	assert.Equal(t, "alice@sample.com", pageContent.Users[0].Email)
	assert.True(t, pageContent.Users[0].IsAdmin)
	assert.True(t, pageContent.Users[0].IsEnabled)
	assert.Equal(t, "https://quollix.example.com/set-password?token=token-123", pageContent.Users[0].SetPasswordLink)
	assert.Equal(t, "2026-01-17 10:00:00", pageContent.Users[0].SetPasswordTokenExpirationDate)
	assert.Equal(t, "2026-01-15 09:45:00", pageContent.Users[0].CreatedAt)

	assert.Equal(t, 2, pageContent.Users[1].Id)
	assert.Equal(t, "zara", pageContent.Users[1].Username)
	assert.Equal(t, "zara@sample.com", pageContent.Users[1].Email)
	assert.False(t, pageContent.Users[1].IsAdmin)
	assert.False(t, pageContent.Users[1].IsEnabled)
	assert.True(t, pageContent.Users[1].SetPasswordLink == "")
	assert.True(t, pageContent.Users[1].SetPasswordTokenExpirationDate == "")
	assert.Equal(t, "2026-01-16 08:30:00", pageContent.Users[1].CreatedAt)
}

func TestBuildBackedUpAppsPage_WhenBackupDisabled_ReturnsDisabledPage(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.SshRepo.EXPECT().
		IsRemoteBackupEnabled().
		Return(false, nil)

	pageContent, err := testObjects.Builder.BuildBackedUpAppsPage()
	assert.Nil(t, err)
	assert.True(t, pageContent.IsBackupEnabled == false)
	assert.True(t, pageContent.Apps == nil)
}

func TestBuildSettingsPage(t *testing.T) {
	testObjects := getTestObjects(t)

	expectedRemoteRepository := &api.BackupServerConfigs{}
	expectedMaintenanceConfig := &api.MaintenanceConfig{
		IanaTimezone:               "Europe/Berlin",
		MaintenanceWindowStartHour: 7,
		NextMaintenanceAt:          time.Date(2026, time.January, 15, 12, 30, 0, 0, time.UTC),
	}
	expectedRetentionPolicy := &api.RetentionPolicy{}
	testObjects.ObservabilityRepo.EXPECT().Read().Return(&api.ObservabilitySettings{}, nil)
	expectedIanaTimezones := []string{"UTC", "Europe/Berlin"}

	testObjects.SshRepositoryConfigService.EXPECT().GetRemoteBackupRepository().Return(expectedRemoteRepository, nil)
	testObjects.MaintenanceRepo.EXPECT().GetMaintenanceConfig().Return(expectedMaintenanceConfig, nil)
	testObjects.RetentionRepo.EXPECT().GetRetentionPolicy().Return(expectedRetentionPolicy, nil)
	testObjects.TimezoneProvider.EXPECT().ListIanaTimezones().Return(expectedIanaTimezones)

	pageContent, err := testObjects.Builder.BuildSettingsPage()
	assert.Nil(t, err)
	assert.Equal(t, expectedRemoteRepository, pageContent.BackupServer)
	assert.Equal(t, expectedMaintenanceConfig, pageContent.MaintenanceConfig)
	assert.Equal(t, expectedRetentionPolicy, pageContent.RetentionPolicy)
	assert.Equal(t, expectedIanaTimezones, pageContent.IanaTimezoneOptions)
	assert.Equal(t, "Thu, 15 Jan 2026 13:30", pageContent.NextMaintenanceAt)

	assert.Equal(t, 24, len(pageContent.MaintenanceWindowOptions))
	assert.Equal(t, 0, pageContent.MaintenanceWindowOptions[0].Value)
	assert.Equal(t, "00:00-01:00", pageContent.MaintenanceWindowOptions[0].Label)
	assert.Equal(t, 1, pageContent.MaintenanceWindowOptions[1].Value)
	assert.Equal(t, "01:00-02:00", pageContent.MaintenanceWindowOptions[1].Label)
	assert.Equal(t, 23, pageContent.MaintenanceWindowOptions[23].Value)
	assert.Equal(t, "23:00-00:00", pageContent.MaintenanceWindowOptions[23].Label)
}

func TestBuildVersionsPage_SortsByCreationTimestampDesc(t *testing.T) {
	testObjects := getTestObjects(t)

	olderTimestamp := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	newerTimestamp := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

	testObjects.AppStoreClient.EXPECT().
		ListVersions("maintainer", "app").
		Return([]store.LeanVersionDto{
			{VersionId: 1, Name: "older", CreationTimestamp: olderTimestamp, IsMigrationCheckpoint: false},
			{VersionId: 2, Name: "newer", CreationTimestamp: newerTimestamp, IsMigrationCheckpoint: true},
		}, nil)
	testObjects.AppRepo.EXPECT().DoesAppExist("app").Return(false, nil)

	pageContent, err := testObjects.Builder.BuildVersionsPage("maintainer", "app")
	assert.Nil(t, err)

	assert.Equal(t, "maintainer", pageContent.Maintainer)
	assert.Equal(t, "app", pageContent.App)

	assert.Equal(t, "newer", pageContent.Versions[0].Name)
	assert.Equal(t, "older", pageContent.Versions[1].Name)
	assert.Equal(t, 2, pageContent.Versions[0].VersionId)
	assert.Equal(t, 1, pageContent.Versions[1].VersionId)
	assert.Equal(t, "2026-01-02 10:00:00", pageContent.Versions[0].CreationTimestampFormatted)
	assert.Equal(t, "2026-01-01 10:00:00", pageContent.Versions[1].CreationTimestampFormatted)
	assert.True(t, pageContent.Versions[0].IsMigrationCheckpoint)
	assert.False(t, pageContent.Versions[1].IsMigrationCheckpoint)
	assert.True(t, pageContent.Versions[0].CanInstall)
	assert.True(t, pageContent.Versions[1].CanInstall)
}

func TestBuildVersionsPage_DisablesVersionsNotNewerThanInstalledApp(t *testing.T) {
	testObjects := getTestObjects(t)

	installedTimestamp := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	newerTimestamp := time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC)

	testObjects.AppStoreClient.EXPECT().
		ListVersions("maintainer", "app").
		Return([]store.LeanVersionDto{
			{VersionId: 1, Name: "same", CreationTimestamp: installedTimestamp},
			{VersionId: 2, Name: "newer", CreationTimestamp: newerTimestamp},
		}, nil)
	testObjects.AppRepo.EXPECT().DoesAppExist("app").Return(true, nil)
	testObjects.AppRepo.EXPECT().GetAppByName("app").Return(&apps_basic.RepoApp{
		Maintainer:               "maintainer",
		AppName:                  "app",
		VersionCreationTimestamp: installedTimestamp,
	}, nil)

	pageContent, err := testObjects.Builder.BuildVersionsPage("maintainer", "app")
	assert.Nil(t, err)

	assert.True(t, pageContent.IsInstalled)
	assert.Equal(t, "newer", pageContent.Versions[0].Name)
	assert.True(t, pageContent.Versions[0].CanInstall)
	assert.Equal(t, "same", pageContent.Versions[1].Name)
	assert.False(t, pageContent.Versions[1].CanInstall)
}

func TestBuildAppSsoPage_FiltersOfficialDatabaseApp_AndSortsByMaintainerThenAppName(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return([]api.AdminAppDto{
			{Maintainer: "b-maintainer", AppName: "a-app"},
			{Maintainer: "a-maintainer", AppName: u.OfficialDatabaseAppName},
			{Maintainer: "a-maintainer", AppName: "z-app"},
			{Maintainer: "a-maintainer", AppName: "a-app"},
		}, nil)

	pageContent, err := testObjects.Builder.BuildAppSsoPage()
	assert.Nil(t, err)

	assert.Equal(t, 3, len(pageContent.Apps))
	assert.Equal(t, "a-maintainer", pageContent.Apps[0].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[0].AppName)
	assert.Equal(t, "a-maintainer", pageContent.Apps[1].Maintainer)
	assert.Equal(t, "z-app", pageContent.Apps[1].AppName)
	assert.Equal(t, "b-maintainer", pageContent.Apps[2].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[2].AppName)
}

func TestBuildBackupsPage_ReturnsLoadingShell(t *testing.T) {
	testObjects := getTestObjects(t)

	request := api.MaintainerAndApp{Maintainer: "maintainer", AppName: "app"}

	pageContent, err := testObjects.Builder.BuildBackupsPage(request)
	assert.Nil(t, err)

	assert.Equal(t, "maintainer", pageContent.Maintainer)
	assert.Equal(t, "app", pageContent.AppName)
	assert.True(t, pageContent.IsLoading)
	assert.Equal(t, 0, len(pageContent.Backups))
}

func TestBuildAppSsoPage_ReturnsAppsForAdmin(t *testing.T) {
	testObjects := getTestObjects(t)

	expectedAppDtos := []api.AdminAppDto{
		{Maintainer: "m1", AppName: "a1"},
		{Maintainer: "m2", AppName: "a2"},
	}
	appDtosReturnedByMock := expectedAppDtos
	appDtosReturnedByMock = append(appDtosReturnedByMock, api.AdminAppDto{Maintainer: u.OfficialMaintainer, AppName: u.OfficialDatabaseAppName})

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return(appDtosReturnedByMock, nil)

	pageContent, err := testObjects.Builder.BuildAppSsoPage()
	assert.Nil(t, err)
	assert.Equal(t, 2, len(pageContent.Apps))
	assert.Equal(t, expectedAppDtos, pageContent.Apps)
}

func TestBuildAppsWithExtensionsPage(t *testing.T) {
	objects := getTestObjects(t)
	app := api.AdminAppDto{AppName: "sampleapp", AvailableProfiles: []string{"editor"}}
	objects.AppService.EXPECT().ListAppsForAdmin().Return([]api.AdminAppDto{
		{AppName: "plain"},
		{IsOfficialDatabaseApp: true, AvailableProfiles: []string{"extra"}},
		app,
	}, nil)

	apps, err := objects.Builder.BuildAppsWithExtensionsPage()
	assert.Nil(t, err)
	assert.Equal(t, []api.AdminAppDto{app}, apps)
}

func TestBuildAppExtensionsPage(t *testing.T) {
	objects := getTestObjects(t)
	objects.AppService.EXPECT().ListAppsForAdmin().Return([]api.AdminAppDto{
		{AppId: "2", AvailableProfiles: []string{"editor", "office"}, EnabledProfiles: []string{"office", "legacy"}},
	}, nil)

	page, err := objects.Builder.BuildAppExtensionsPage(2)
	assert.Nil(t, err)
	assert.Equal(t, []string{"editor", "office"}, page.App.AvailableProfiles)
	assert.Equal(t, 2, len(page.Enabled))
	assert.False(t, page.Enabled["editor"])
	assert.True(t, page.Enabled["office"])
}

func TestBuildAppsWithSecretsPage_FiltersAppsWithoutSecretsAndSortsByMaintainerThenAppName(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return([]api.AdminAppDto{
			{Maintainer: "b-maintainer", AppName: "a-app", Secrets: map[string]string{"SECRET_SHARED": "one"}},
			{Maintainer: "a-maintainer", AppName: "without-secrets"},
			{Maintainer: "a-maintainer", AppName: "z-app", Secrets: map[string]string{"SECRET_SHARED": "two"}},
			{Maintainer: "a-maintainer", AppName: "a-app", Secrets: map[string]string{"SECRET_SHARED": "three"}},
		}, nil)

	pageContent, err := testObjects.Builder.BuildAppsWithSecretsPage()
	assert.Nil(t, err)

	assert.Equal(t, 3, len(pageContent.Apps))

	assert.Equal(t, "a-maintainer", pageContent.Apps[0].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[0].AppName)

	assert.Equal(t, "a-maintainer", pageContent.Apps[1].Maintainer)
	assert.Equal(t, "z-app", pageContent.Apps[1].AppName)

	assert.Equal(t, "b-maintainer", pageContent.Apps[2].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[2].AppName)
}

func TestBuildAppSecretPage_ReturnsAppAndSortedSecretRows(t *testing.T) {
	testObjects := getTestObjects(t)
	versionContent := []byte("compose-content")

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return([]api.AdminAppDto{
			{AppId: "1", Maintainer: "other-maintainer", AppName: "other-app", Secrets: map[string]string{"SECRET_OTHER": "other"}},
			{
				AppId:          "2",
				Maintainer:     "maintainer",
				AppName:        "app",
				VersionName:    "1.0",
				VersionContent: versionContent,
				Secrets: map[string]string{
					"SECRET_Z": "z-value",
					"SECRET_A": "a-value",
				},
			},
		}, nil)
	testObjects.ComposeSecretExtractor.EXPECT().ExtractSecretSet(versionContent).Return(map[string]bool{"SECRET_A": true}, nil)

	pageContent, err := testObjects.Builder.BuildAppSecretPage(2)
	assert.Nil(t, err)

	assert.Equal(t, "2", pageContent.App.AppId)
	assert.Equal(t, "maintainer", pageContent.App.Maintainer)
	assert.Equal(t, "app", pageContent.App.AppName)
	assert.Equal(t, "1.0", pageContent.App.VersionName)

	assert.Equal(t, []AppSecretRow{
		{Name: "SECRET_A", Value: "a-value", Used: true},
		{Name: "SECRET_Z", Value: "z-value", Used: false},
	}, pageContent.Secrets)
}

func TestBuildProvidersPage_ReturnsAuthProviders(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.OidcAuthProviderRepo.EXPECT().ListProviders().Return([]api.OidcAuthProviderDto{
		{Id: 3, Name: "Keycloak"},
	}, nil)

	pageContent, err := testObjects.Builder.BuildProvidersPage()

	assert.Nil(t, err)
	assert.Equal(t, []api.OidcAuthProviderDto{{Id: 3, Name: "Keycloak"}}, pageContent.AuthProviders)
}

func TestBuildOidcClientsPage_ReturnsClients(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.OidcRelyingPartyRepo.EXPECT().ListClients().Return([]api.OidcRelyingPartyDto{
		{Id: 4, Name: "Client"},
	}, nil)

	pageContent, err := testObjects.Builder.BuildOidcClientsPage()

	assert.Nil(t, err)
	assert.Equal(t, []api.OidcRelyingPartyDto{{Id: 4, Name: "Client"}}, pageContent.Clients)
}

func TestBuildStorePage_WhenNotSearch_ReturnsEmptyAppsAndEchoesInputs(t *testing.T) {
	testObjects := getTestObjects(t)

	pageContent, err := testObjects.Builder.BuildStorePage("maintainer", "app", false, false)
	assert.Nil(t, err)

	assert.Equal(t, "maintainer", pageContent.MaintainerSearchTerm)
	assert.Equal(t, "app", pageContent.AppSearchTerm)
	assert.False(t, pageContent.ShowUnofficialApps)
	assert.Equal(t, 0, len(pageContent.Apps))
}

func TestBuildStorePage_WhenSearch_ForwardsMaintainerForSearch(t *testing.T) {
	testCases := []struct {
		name               string
		showUnofficialApps bool
	}{
		{
			name:               "showUnofficialApps=true",
			showUnofficialApps: true,
		},
		{
			name:               "showUnofficialApps=false",
			showUnofficialApps: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			testObjects := getTestObjects(t)

			creationTimestamp := time.Date(2026, time.January, 2, 10, 0, 0, 0, time.UTC)
			appsToDisplay := []store.AppWithLatestVersion{
				{
					Maintainer:                     "m1",
					AppName:                        "a1",
					LatestVersionId:                123,
					LatestVersionName:              "1.2.3",
					LatestVersionCreationTimestamp: creationTimestamp,
				},
			}

			testObjects.AppStoreClient.EXPECT().
				SearchForApps("maintainer", "app", testCase.showUnofficialApps).
				Return(appsToDisplay, nil)
			testObjects.AppRepo.EXPECT().
				ListApps().
				Return(nil, nil)

			pageContent, err := testObjects.Builder.BuildStorePage("maintainer", "app", testCase.showUnofficialApps, true)
			assert.Nil(t, err)

			assert.Equal(t, "maintainer", pageContent.MaintainerSearchTerm)
			assert.Equal(t, "app", pageContent.AppSearchTerm)
			assert.Equal(t, testCase.showUnofficialApps, pageContent.ShowUnofficialApps)
			assert.Equal(t, 1, len(pageContent.Apps))
			assert.Equal(t, "m1", pageContent.Apps[0].Maintainer)
			assert.Equal(t, "a1", pageContent.Apps[0].AppName)
			assert.Equal(t, 123, pageContent.Apps[0].LatestVersionId)
			assert.Equal(t, "1.2.3", pageContent.Apps[0].LatestVersionName)
			assert.Equal(t, "2026-01-02 10:00:00", pageContent.Apps[0].LatestVersionCreationTimestamp)
			assert.True(t, pageContent.Apps[0].CanInstall)
		})
	}
}

func TestBuildStorePage_WhenSearch_BuildsInstallButtonState(t *testing.T) {
	testObjects := getTestObjects(t)
	installedTimestamp := time.Date(2026, time.January, 2, 10, 0, 0, 0, time.UTC)
	newerTimestamp := time.Date(2026, time.January, 3, 10, 0, 0, 0, time.UTC)

	testObjects.AppStoreClient.EXPECT().
		SearchForApps("maintainer", "app", true).
		Return([]store.AppWithLatestVersion{
			{
				Maintainer:                     "m1",
				AppName:                        "not-installed-app",
				LatestVersionName:              "1.2.3",
				LatestVersionCreationTimestamp: installedTimestamp,
			},
			{
				Maintainer:                     "m2",
				AppName:                        "same-maintainer-newer-app",
				LatestVersionName:              "2.3.4",
				LatestVersionCreationTimestamp: newerTimestamp,
			},
			{
				Maintainer:                     "m3",
				AppName:                        "same-maintainer-same-app",
				LatestVersionName:              "3.4.5",
				LatestVersionCreationTimestamp: installedTimestamp,
			},
			{
				Maintainer:                     "m4",
				AppName:                        "other-maintainer-app",
				LatestVersionName:              "4.5.6",
				LatestVersionCreationTimestamp: newerTimestamp,
			},
		}, nil)
	testObjects.AppRepo.EXPECT().
		ListApps().
		Return([]apps_basic.RepoApp{
			{Maintainer: "m2", AppName: "same-maintainer-newer-app", VersionCreationTimestamp: installedTimestamp},
			{Maintainer: "m3", AppName: "same-maintainer-same-app", VersionCreationTimestamp: installedTimestamp},
			{Maintainer: "other-maintainer", AppName: "other-maintainer-app", VersionCreationTimestamp: installedTimestamp},
		}, nil)

	pageContent, err := testObjects.Builder.BuildStorePage("maintainer", "app", true, true)
	assert.Nil(t, err)

	assert.Equal(t, 4, len(pageContent.Apps))
	assert.True(t, pageContent.Apps[0].CanInstall)
	assert.True(t, pageContent.Apps[1].CanInstall)
	assert.False(t, pageContent.Apps[2].CanInstall)
	assert.False(t, pageContent.Apps[3].CanInstall)
}

func TestBuildStorePage_WhenSearchFails_ReturnsError(t *testing.T) {
	testObjects := getTestObjects(t)
	expectedErr := u.Logger.NewError("search failed")

	testObjects.AppStoreClient.EXPECT().
		SearchForApps("maintainer", "app", false).
		Return(nil, expectedErr)

	pageContent, err := testObjects.Builder.BuildStorePage("maintainer", "app", false, true)
	assert.Equal(t, expectedErr, err)
	assert.Nil(t, pageContent)
}

func TestBuildSetPasswordPage_ReturnsUsername(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.UserRepo.EXPECT().
		GetUserByToken("token-123").
		Return(&api.User{Username: "alice"}, nil)

	pageContent, err := testObjects.Builder.BuildSetPasswordPage("token-123")
	assert.Nil(t, err)
	assert.Equal(t, "alice", pageContent.Username)
}

func TestBuildBackedUpAppsPage_WhenBackupEnabled_ReturnsLoadingShell(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.SshRepo.EXPECT().IsRemoteBackupEnabled().Return(true, nil)

	pageContent, err := testObjects.Builder.BuildBackedUpAppsPage()
	assert.Nil(t, err)
	assert.True(t, pageContent.IsBackupEnabled)
	assert.True(t, pageContent.IsLoading)
	assert.Equal(t, 0, len(pageContent.Apps))
}

func TestBuildMaintenancePage_SortsByMaintainerThenAppName(t *testing.T) {
	testObjects := getTestObjects(t)

	testObjects.AppService.EXPECT().
		ListAppsForAdmin().
		Return([]api.AdminAppDto{
			{Maintainer: "b-maintainer", AppName: "a-app"},
			{Maintainer: "a-maintainer", AppName: "z-app"},
			{Maintainer: "a-maintainer", AppName: "a-app"},
		}, nil)

	pageContent, err := testObjects.Builder.BuildMaintenancePage()
	assert.Nil(t, err)

	assert.Equal(t, 3, len(pageContent.Apps))

	assert.Equal(t, "a-maintainer", pageContent.Apps[0].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[0].AppName)

	assert.Equal(t, "a-maintainer", pageContent.Apps[1].Maintainer)
	assert.Equal(t, "z-app", pageContent.Apps[1].AppName)

	assert.Equal(t, "b-maintainer", pageContent.Apps[2].Maintainer)
	assert.Equal(t, "a-app", pageContent.Apps[2].AppName)
}

func TestBuildAlertsPage_ReturnsSettingsAndAlertRows(t *testing.T) {
	testObjects := getTestObjects(t)
	settingsRepo := alerts.NewAlertSettingsRepositoryMock(t)
	stateRepo := alerts.NewStateRepositoryMock(t)
	testObjects.Builder.AlertSettingsRepository = settingsRepo
	testObjects.Builder.AlertStateRepository = stateRepo

	settings := &api.AlertSettings{
		CPUUsageEnabled:          true,
		MemoryUsageEnabled:       false,
		DiskUsageEnabled:         true,
		CertificateExpiryEnabled: false,
		QuollixErrorsEnabled:     true,
	}
	state := &alerts.RuntimeState{
		CPUUsage:          alerts.AlertRuntimeState{Status: alerts.AlertStatusFiring},
		MemoryUsage:       alerts.AlertRuntimeState{Status: alerts.AlertStatusPending},
		DiskUsage:         alerts.AlertRuntimeState{Status: alerts.AlertStatusHealthy},
		CertificateExpiry: alerts.AlertRuntimeState{Status: alerts.AlertStatusHealthy},
		QuollixErrors:     alerts.AlertRuntimeState{Status: alerts.AlertStatusPending},
	}
	settingsRepo.EXPECT().Read().Return(settings, nil)
	stateRepo.EXPECT().Read().Return(state, nil)

	pageContent, err := testObjects.Builder.BuildAlertsPage()
	assert.Nil(t, err)
	assert.Equal(t, settings, pageContent.Settings)
	assert.True(t, pageContent.HasFiringAlerts)
	assert.Equal(t, []AlertRow{
		{Id: "cpu", Name: "Host CPU usage", Enabled: true, Status: "firing"},
		{Id: "memory", Name: "Host memory usage", Enabled: false, Status: "unknown"},
		{Id: "disk", Name: "Host disk usage", Enabled: true, Status: "healthy"},
		{Id: "certificate", Name: "Certificate expiration", Enabled: false, Status: "unknown"},
		{Id: "quollix-errors", Name: "Quollix errors", Enabled: true, Status: "pending"},
	}, pageContent.Alerts)
}

func TestBuildAlertsPage_PendingAlertsDoNotSetFiringIndicator(t *testing.T) {
	testObjects := getTestObjects(t)
	settingsRepo := alerts.NewAlertSettingsRepositoryMock(t)
	stateRepo := alerts.NewStateRepositoryMock(t)
	testObjects.Builder.AlertSettingsRepository = settingsRepo
	testObjects.Builder.AlertStateRepository = stateRepo

	settingsRepo.EXPECT().Read().Return(&api.AlertSettings{CPUUsageEnabled: true}, nil)
	stateRepo.EXPECT().Read().Return(&alerts.RuntimeState{
		CPUUsage: alerts.AlertRuntimeState{Status: alerts.AlertStatusPending},
	}, nil)

	pageContent, err := testObjects.Builder.BuildAlertsPage()
	assert.Nil(t, err)
	assert.False(t, pageContent.HasFiringAlerts)
}

func TestBuildAlertsPage_DisabledFiringAlertsDoNotSetFiringIndicator(t *testing.T) {
	testObjects := getTestObjects(t)
	settingsRepo := alerts.NewAlertSettingsRepositoryMock(t)
	stateRepo := alerts.NewStateRepositoryMock(t)
	testObjects.Builder.AlertSettingsRepository = settingsRepo
	testObjects.Builder.AlertStateRepository = stateRepo

	settingsRepo.EXPECT().Read().Return(&api.AlertSettings{CPUUsageEnabled: false}, nil)
	stateRepo.EXPECT().Read().Return(&alerts.RuntimeState{
		CPUUsage: alerts.AlertRuntimeState{Status: alerts.AlertStatusFiring},
	}, nil)

	pageContent, err := testObjects.Builder.BuildAlertsPage()
	assert.Nil(t, err)
	assert.False(t, pageContent.HasFiringAlerts)
}

func TestBuildUserEditPageData(t *testing.T) {
	testObjects := getTestObjects(t)
	expectedUser := &api.User{Id: 42, Username: "alice", Email: "alice@example.com"}

	testObjects.UserRepo.EXPECT().GetUserById(42).Return(expectedUser, nil)

	pageContent, err := testObjects.Builder.BuildUserEditPageData("42")
	assert.Nil(t, err)
	assert.Equal(t, "42", pageContent.UserId)
	assert.Equal(t, expectedUser, pageContent.User)
}

func TestBuildUserEditPageData_WhenUserIdIsInvalid_ReturnsError(t *testing.T) {
	testObjects := getTestObjects(t)

	pageContent, err := testObjects.Builder.BuildUserEditPageData("not-a-number")
	assert.NotNil(t, err)
	assert.Nil(t, pageContent)
}

func TestBuildAccountPageData(t *testing.T) {
	testObjects := getTestObjects(t)

	adminPage := testObjects.Builder.BuildAccountPageData(&api.User{
		Username:       "admin-user",
		Email:          "admin@example.com",
		IsAdmin:        true,
		HashedPassword: "hashed-password",
	})
	assert.Equal(t, "admin-user", adminPage.Username)
	assert.Equal(t, "admin@example.com", adminPage.Email)
	assert.Equal(t, "admin", adminPage.Role)
	assert.True(t, adminPage.IsPasswordSet)

	userPage := testObjects.Builder.BuildAccountPageData(&api.User{
		Username:       "normal-user",
		Email:          "user@example.com",
		IsAdmin:        false,
		HashedPassword: "",
	})
	assert.Equal(t, "normal-user", userPage.Username)
	assert.Equal(t, "user@example.com", userPage.Email)
	assert.Equal(t, "user", userPage.Role)
	assert.False(t, userPage.IsPasswordSet)
}
