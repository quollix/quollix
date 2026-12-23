//go:build component

package component

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"server/networking"
	"server/tools"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
	"github.com/quollix/common/quollix/api_client"
	u "github.com/quollix/common/utils"
)

const (
	sampleDomain               = "example.com"
	learningDomain             = "learning.localhost"
	learningHttpsUrl           = "https://" + learningDomain
	sampleAppServerUrlEndpoint = "/env/SERVER_URL"
	// Encode the underscore so a redirect that loses RawPath changes the URL.
	editorRequestURL = learningHttpsUrl + "/env/SERVER%5FURL?id=123"
)

func containerNameForApp(appName string) string {
	return tools.BuildContainerName(tools.SampleMaintainer, appName, appName)
}

func TestAppDomainsCRUDViaHTTP(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	appDomains, err := client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appDomains))

	containerName := "quollix_sampleapp_sampleapp"
	assert.Nil(t, client.AppDomains.Add(sampleDomain, containerName))

	appDomains, err = client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, []api.AppDomainDto{{SourceDomain: sampleDomain, ContainerName: containerName}}, appDomains)

	assert.Nil(t, client.AppDomains.Delete(sampleDomain))

	appDomains, err = client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appDomains))
}

func TestAppDomainRejectsQuollixSourceDomain(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	err := client.AppDomains.Add("quollix.localhost", "quollix_sampleapp_sampleapp")
	u.AssertDeepStackErrorFromRequest(t, err, networking.ReservedSourceDomainError)

	entries, err := client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(entries))
}

func TestAppDomainSourceDomainMustBeUnique(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	containerName := "quollix_sampleapp_sampleapp"
	assert.Nil(t, client.AppDomains.Add(sampleDomain, containerName))
	err := client.AppDomains.Add(sampleDomain, containerNameForApp(sampleApp2Name))
	u.AssertDeepStackErrorFromRequest(t, err, networking.SourceDomainAlreadyExistsError)

	appDomains, err := client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, []api.AppDomainDto{{SourceDomain: sampleDomain, ContainerName: containerName}}, appDomains)
}

func TestAppDomainSecondServiceFollowsAppPolicy(t *testing.T) {
	admin := GetClientAndLogin(t)
	defer admin.Test.ResetTestState()

	app := installSampleAppWithEditorDomain(t, admin)
	assert.Nil(t, admin.Apps.SetEnabledProfiles(app.AppId, []string{"editor"}))
	user := inviteAndSignInSampleUser(t, admin)
	userClient := newAuthenticatedHTTPClient(t, user)
	adminClient := newAuthenticatedHTTPClient(t, admin)

	assert.Nil(t, admin.Apps.SetAccessPolicy(app.AppId, api.Policies.AdminOnlyAccessPolicy))
	assertEditorAccessDenied(t, userClient)
	assertEditorAccessible(t, adminClient)

	assert.Nil(t, admin.Apps.SetAccessPolicy(app.AppId, api.Policies.AuthenticatedAccessPolicy))
	assertEditorAccessible(t, userClient)

	assert.Nil(t, admin.Apps.SetAccessPolicy(app.AppId, api.Policies.AdminOnlyAccessPolicy))
	userClient.CheckRedirect = sampleAppNoRedirectHttpClient.CheckRedirect
	assertEditorAccessDenied(t, userClient)
}

func installSampleAppWithEditorDomain(t *testing.T, admin *api_client.QuollixClient) *api.AdminAppDto {
	app, err := InstallAndStartSample(t, admin, tools.SampleAppVersion2Name)
	assert.Nil(t, err)
	assert.Nil(t, admin.AppDomains.Add(learningDomain, tools.SampleAppEditorContainerName))
	return app
}

func assertEditorAccessible(t *testing.T, client *http.Client) {
	response, body := getSampleAppResponse(t, client, editorRequestURL)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, editorRequestURL, response.Request.URL.String())
	assert.Equal(t, learningHttpsUrl, body)
}

func assertEditorAccessDenied(t *testing.T, client *http.Client) {
	response, body := getSampleAppResponse(t, client, editorRequestURL)
	assertAppUnavailablePage(t, response.StatusCode, body)
}

func TestAppOpenRejectsDomainNotMappedToRequestedApp(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	sampleApp, err := InstallSample(t, client, tools.SampleAppVersion2Name)
	assert.Nil(t, err)

	openURL := api.Paths.FrontendAppOpen + "?app=" + sampleApp.AppName + "&mapped_domain=" + learningDomain
	response, err := client.Frontend.GetPage(openURL)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)

	otherApp := uploadRenamedSampleApp(t, client, sampleApp2Name)
	assert.Nil(t, client.AppDomains.Add(learningDomain, containerNameForApp(otherApp.AppName)))

	response, err = client.Frontend.GetPage(openURL)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)
}

func TestAppDomainMappingUsesAppOriginRules(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	sampleApp, sampleApp2 := prepareTwoRunningSampleApps(t, client)
	assert.Nil(t, client.Apps.SetAccessPolicy(sampleApp.AppId, api.Policies.PublicAccessPolicy))
	assert.Nil(t, client.Apps.SetAccessPolicy(sampleApp2.AppId, api.Policies.PublicAccessPolicy))
	assert.Nil(t, client.AppDomains.Add(sampleAppDomain, containerNameForApp(sampleApp2.AppName)))

	testCases := []struct {
		name           string
		origin         string
		expectedStatus int
	}{
		{"same origin is allowed", sampleAppHttpsUrl, http.StatusOK},
		{"Quollix app origin is allowed", "https://quollix.localhost", http.StatusOK},
		{"base domain origin is rejected", "https://localhost", http.StatusBadRequest},
		{"sibling app origin is rejected", sampleApp2HttpsUrl, http.StatusBadRequest},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, sampleAppHttpsUrl+sampleAppServerUrlEndpoint, nil)
			assert.Nil(t, err)
			req.Header.Set("Origin", testCase.origin)

			resp, err := sampleAppNoRedirectHttpClient.Do(req)
			assert.Nil(t, err)
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			assert.Nil(t, err)
			assert.Equal(t, testCase.expectedStatus, resp.StatusCode)
			if testCase.expectedStatus == http.StatusOK {
				assert.Equal(t, "", resp.Header.Get("Location"))
				assert.Equal(t, sampleApp2HttpsUrl, strings.TrimSuffix(string(body), "\n"))
			}
		})
	}

	assert.Nil(t, client.AppDomains.Delete(sampleAppDomain))
	status, _, body, err := requestSampleAppWithUrlNoRedirect(sampleAppHttpsUrl+sampleAppServerUrlEndpoint, nil)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, sampleAppHttpsUrl, body)
}
