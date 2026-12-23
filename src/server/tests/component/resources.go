package component

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"server/apps_basic"
	"server/certificates"
	"server/tools"

	"github.com/quollix/common/quollix/api"
	"github.com/quollix/common/quollix/api_client"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/store"
	u "github.com/quollix/common/utils"
)

const (
	SampleUsername             = "user"
	SampleUserPassword         = "userpassword"
	SampleUserEmail            = "user@example.invalid"
	installedAppsURLForTesting = "https://quollix.localhost/installed-apps"
)

type AccessPolicyTestCase struct {
	AccessPolicy              string
	ShouldAdminHaveAccess     bool
	ShouldUserHaveAccess      bool
	ShouldAnonymousHaveAccess bool
}

func hasVisibleSampleApp(apps []api.AdminAppDto) bool {
	_, exists := findAppByName(apps, tools.SampleApp)
	return exists
}

func hasVisibleSampleAppForNonAdmin(apps []api.NonAdminAppDto) bool {
	_, exists := findNonAdminAppByName(apps, tools.SampleApp)
	return exists
}

func findAppByName(apps []api.AdminAppDto, appName string) (api.AdminAppDto, bool) {
	for _, app := range apps {
		if app.AppName == appName {
			return app, true
		}
	}
	return api.AdminAppDto{}, false
}

func findNonAdminAppByName(apps []api.NonAdminAppDto, appName string) (api.NonAdminAppDto, bool) {
	for _, app := range apps {
		if app.AppName == appName {
			return app, true
		}
	}
	return api.NonAdminAppDto{}, false
}

func GetClientAndLogin(t *testing.T) *api_client.QuollixClient {
	client := api_client.NewQuollixClient()
	assert.Nil(t, client.Auth.SignIn(tools.DefaultAdminName, tools.DefaultAdminPassword))
	return client
}

func InviteUserAndSetPassword(t *testing.T, adminClient *api_client.QuollixClient, username, password, email string) {
	assert.Nil(t, adminClient.Users.Invite(username, email))
	user := GetRequiredUserByUsername(t, adminClient, username)
	assert.Equal(t, 64, len(user.SetPasswordToken))

	anonymousClient := api_client.NewQuollixClient()
	assert.Nil(t, anonymousClient.Users.SetPasswordViaToken(password, user.SetPasswordToken))
}

func inviteAndSignInSampleUser(t *testing.T, admin *api_client.QuollixClient) *api_client.QuollixClient {
	InviteUserAndSetPassword(t, admin, SampleUsername, SampleUserPassword, SampleUserEmail)
	user := api_client.NewQuollixClient()
	assert.Nil(t, user.Auth.SignIn(SampleUsername, SampleUserPassword))
	return user
}

func GetSampleAppClient(t *testing.T, quollixClient *api_client.QuollixClient) *api_client.QuollixClient {
	return GetAppClientForApp(t, quollixClient, tools.SampleApp, sampleAppHttpsUrl)
}

func GetAppClientForApp(t *testing.T, quollixClient *api_client.QuollixClient, appName, appUrl string) *api_client.QuollixClient {
	appClient := api_client.NewQuollixClient()
	quollixCookie := *quollixClient.Parent.Cookie
	appClient.Parent.Cookie = &quollixCookie
	secret, err := quollixClient.AppAccess.GetSecret(appName)
	assert.Nil(t, err)
	assert.Nil(t, ExchangeAppAccessSecretForCookieWithUrl(appClient, secret, appUrl))
	return appClient
}

func RunAccessPoliciesTest(t *testing.T, adminClient *api_client.QuollixClient, testCases []AccessPolicyTestCase) {
	t.Cleanup(func() {
		assert.Nil(t, adminClient.Test.ResetTestState())
	})

	anonymousClient := api_client.NewQuollixClient()
	userClient := inviteAndSignInSampleUser(t, adminClient)

	app, err := InstallSample(t, adminClient, "2.0")
	assert.Nil(t, err)
	assert.Nil(t, adminClient.Apps.Start(app.AppId))

	type actor struct {
		name        string
		client      *api_client.QuollixClient
		isAnonymous bool
	}

	actors := []actor{
		{"admin", adminClient, false},
		{"user", userClient, false},
		{"anonymous", anonymousClient, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.AccessPolicy, func(t *testing.T) {
			assert.Nil(t, adminClient.Apps.SetAccessPolicy(app.AppId, testCase.AccessPolicy))
			app = GetInstalledSample(t, adminClient)
			assert.Equal(t, testCase.AccessPolicy, app.AccessPolicy)

			expectedAccessByActorName := map[string]bool{
				"admin":     testCase.ShouldAdminHaveAccess,
				"user":      testCase.ShouldUserHaveAccess,
				"anonymous": testCase.ShouldAnonymousHaveAccess,
			}

			for _, currentActor := range actors {
				expectedAccess := expectedAccessByActorName[currentActor.name]
				if currentActor.name == "admin" {
					assert.Equal(t, expectedAccess, hasVisibleSampleApp(ListInstalledApps(t, currentActor.client)))
				} else {
					assert.Equal(t, expectedAccess, hasVisibleSampleAppForNonAdmin(ListInstalledAppsForNonAdmin(t, currentActor.client)))
				}

				var appCookie *http.Cookie
				if !currentActor.isAnonymous && expectedAccess {
					appCookie = GetSampleAppClient(t, currentActor.client).Parent.Cookie
				}
				if !currentActor.isAnonymous && !expectedAccess {
					_, err := currentActor.client.AppAccess.GetSecret(tools.SampleApp)
					assert.NotNil(t, err)
					u.AssertDeepStackErrorFromRequest(t, err, apps_basic.AccessDeniedError)
				}
				assertAppAccessPolicyResponse(t, appCookie, expectedAccess)
			}
		})
	}
}

func assertAppAccessPolicyResponse(t *testing.T, appCookie *http.Cookie, expectedAccess bool) {
	statusCode, headers, body, err := requestSampleAppWithUrlNoRedirect(sampleAppHttpsUrl+sampleEndpoint, appCookie)
	assert.Nil(t, err)
	if expectedAccess {
		assert.Equal(t, http.StatusOK, statusCode)
		assert.Equal(t, sampleBodyV20, body)
		return
	}
	if appCookie == nil {
		assert.Equal(t, http.StatusFound, statusCode)
		assertAppOpenRedirect(t, headers.Get("Location"), tools.SampleApp, sampleEndpoint)
		return
	}
	assertAppUnavailablePage(t, statusCode, body)
}

func AssertSampleAppUnavailablePage(t *testing.T, appCookie *http.Cookie) {
	statusCode, _, body, err := requestSampleAppWithUrlNoRedirect(sampleAppHttpsUrl+sampleEndpoint, appCookie)
	assert.Nil(t, err)
	assertAppUnavailablePage(t, statusCode, body)
}

func AssertSampleAppOpenRedirect(t *testing.T, appCookie *http.Cookie) {
	statusCode, headers, _, err := requestSampleAppWithUrlNoRedirect(sampleAppHttpsUrl+sampleEndpoint, appCookie)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusFound, statusCode)
	assertAppOpenRedirect(t, headers.Get("Location"), tools.SampleApp, sampleEndpoint)
}

func assertAppUnavailablePage(t *testing.T, statusCode int, body string) {
	assert.Equal(t, http.StatusForbidden, statusCode)
	assert.True(t, strings.Contains(body, tools.AppUnavailableTitle))
	assert.True(t, strings.Contains(body, tools.AppUnavailableMessage))
	assert.True(t, strings.Contains(body, installedAppsURLForTesting))
}

func assertAppOpenRedirect(t *testing.T, location, appName, path string) {
	redirectURL, err := url.Parse(location)
	assert.Nil(t, err)
	assert.Equal(t, "https", redirectURL.Scheme)
	assert.Equal(t, "quollix.localhost", redirectURL.Host)
	assert.Equal(t, api.Paths.FrontendAppOpen, redirectURL.Path)
	assert.Equal(t, appName, redirectURL.Query().Get("app"))
	assert.Equal(t, path, redirectURL.Query().Get("path"))
}

func ListUsers(t *testing.T, client *api_client.QuollixClient) []api.User {
	users, err := client.Users.List()
	assert.Nil(t, err)
	return users
}

func GetRequiredUserByUsername(t *testing.T, client *api_client.QuollixClient, username string) api.User {
	user, exists, err := client.Users.GetByUsername(username)
	assert.Nil(t, err)
	assert.True(t, exists)
	return user
}

func ListInstalledApps(t *testing.T, client *api_client.QuollixClient) []api.AdminAppDto {
	apps, err := client.Apps.ListInstalledForAdmin()
	assert.Nil(t, err)
	return apps
}

func ListInstalledAppsForNonAdmin(t *testing.T, client *api_client.QuollixClient) []api.NonAdminAppDto {
	apps, err := client.Apps.ListInstalledForNonAdmin()
	assert.Nil(t, err)
	return apps
}

func InstallGrafana(t *testing.T, client *api_client.QuollixClient) *api.AdminAppDto {
	assert.Nil(t, client.Apps.UploadVersionFile(api.BinaryFile{FileName: "grafana.yml", Content: []byte(grafanaTestCompose)}))
	for _, app := range ListInstalledApps(t, client) {
		if app.Maintainer == u.OfficialMaintainer && app.AppName == tools.GrafanaAppName {
			return &app
		}
	}
	assert.Nil(t, u.Logger.NewError("grafana app not found"))
	return nil
}

func InstallSample(t *testing.T, client *api_client.QuollixClient, version string) (*api.AdminAppDto, error) {
	storeVersion, err := FindVersion(t, client, tools.SampleMaintainer, tools.SampleApp, version)
	if err != nil {
		return nil, err
	}
	if err := client.Apps.InstallFromStoreVersion(storeVersion.VersionId); err != nil {
		return nil, err
	}
	return GetInstalledSample(t, client), nil
}

func InstallAndStartSample(t *testing.T, client *api_client.QuollixClient, version string) (*api.AdminAppDto, error) {
	app, err := InstallSample(t, client, version)
	if err != nil {
		return nil, err
	}
	if err := client.Apps.Start(app.AppId); err != nil {
		return nil, err
	}
	return GetInstalledSample(t, client), nil
}

func GetInstalledSample(t *testing.T, client *api_client.QuollixClient) *api.AdminAppDto {
	for _, app := range ListInstalledApps(t, client) {
		if app.AppName == tools.SampleApp {
			return &app
		}
	}
	assert.Nil(t, u.Logger.NewError("sample app not found"))
	return nil
}

func FindVersion(t *testing.T, client *api_client.QuollixClient, userName, appName, versionName string) (*store.LeanVersionDto, error) {
	versions, err := client.Apps.ListVersions(userName, appName)
	assert.Nil(t, err)
	for _, version := range versions {
		if version.Name == versionName {
			return &version, nil
		}
	}
	return nil, u.Logger.NewError("version not found")
}

func CreateSampleBackup(t *testing.T, client *api_client.QuollixClient) error {
	return client.Backups.Create(GetInstalledSample(t, client).AppId)
}

func GetOnlyOidcAuthProvider(t *testing.T, client *api_client.QuollixClient) api.OidcAuthProviderDto {
	providers, err := client.OidcProviders.List()
	assert.Nil(t, err)
	assert.Equal(t, 1, len(providers))
	return providers[0]
}

func GetOnlyOidcRelyingParty(t *testing.T, client *api_client.QuollixClient) api.OidcRelyingPartyDto {
	clients, err := client.OidcClients.List()
	assert.Nil(t, err)
	assert.Equal(t, 1, len(clients))
	return clients[0]
}

func AssertBundleParsesAsTlsKeyPair(t *testing.T, pemBundleBytes []byte) {
	certPem, keyPem, err := certificates.SplitPemBundle(pemBundleBytes)
	assert.Nil(t, err)

	_, err = tls.X509KeyPair(certPem, keyPem)
	assert.Nil(t, err)
}
