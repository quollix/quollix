//go:build component

package component

import (
	"net/http"
	"testing"

	"server/networking"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

const (
	sampleRedirectSourceDomain = "redirect-source.localhost"
	sampleRedirectTargetDomain = "redirect-target.localhost"
	sampleRedirectSourceURL    = "https://" + sampleRedirectSourceDomain
	sampleRedirectTargetURL    = "https://" + sampleRedirectTargetDomain
	sampleRedirectPathAndQuery = "/redirect-path?value=sample"
)

func TestRedirectsCRUDViaHTTP(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	redirects, err := client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(redirects))

	assert.Nil(t, client.Redirects.Add(sampleRedirectSourceDomain, sampleRedirectTargetDomain))
	defer client.Redirects.Delete(sampleRedirectSourceDomain)

	redirects, err = client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 1, len(redirects))
	assert.Equal(t, sampleRedirectSourceDomain, redirects[0].SourceDomain)
	assert.Equal(t, sampleRedirectTargetDomain, redirects[0].TargetDomain)

	assert.Nil(t, client.Redirects.Delete(sampleRedirectSourceDomain))

	redirects, err = client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(redirects))
}

func TestRedirectRejectsQuollixSourceDomain(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	err := client.Redirects.Add("quollix.localhost", sampleRedirectTargetDomain)
	u.AssertDeepStackErrorFromRequest(t, err, networking.ReservedSourceDomainError)

	entries, err := client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(entries))
}

func TestRedirectRejectsSelfRedirect(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	err := client.Redirects.Add(sampleRedirectSourceDomain, sampleRedirectSourceDomain)
	u.AssertDeepStackErrorFromRequest(t, err, networking.SelfRedirectError)

	redirects, err := client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(redirects))
}

func TestRedirectSourceDomainMustBeUnique(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	assert.Nil(t, client.Redirects.Add(sampleRedirectSourceDomain, sampleRedirectTargetDomain))
	err := client.Redirects.Add(sampleRedirectSourceDomain, "another-target.localhost")
	u.AssertDeepStackErrorFromRequest(t, err, networking.SourceDomainAlreadyExistsError)

	redirects, err := client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, []api.RedirectDto{{SourceDomain: sampleRedirectSourceDomain, TargetDomain: sampleRedirectTargetDomain}}, redirects)
}

func TestRedirectDropsPathAndQueryViaHTTPS(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	requestURL := sampleRedirectSourceURL + sampleRedirectPathAndQuery
	statusCode, headers, body, err := requestSampleAppWithUrlNoRedirect(requestURL, nil)
	assert.Nil(t, err)
	assertAppUnavailablePage(t, statusCode, body)
	assert.Equal(t, "", headers.Get("Location"))

	assert.Nil(t, client.Redirects.Add(sampleRedirectSourceDomain, sampleRedirectTargetDomain))

	statusCode, headers, _, err = requestSampleAppWithUrlNoRedirect(requestURL, nil)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusFound, statusCode)
	assert.Equal(t, sampleRedirectTargetURL, headers.Get("Location"))

	assert.Nil(t, client.Redirects.Delete(sampleRedirectSourceDomain))

	statusCode, headers, body, err = requestSampleAppWithUrlNoRedirect(requestURL, nil)
	assert.Nil(t, err)
	assertAppUnavailablePage(t, statusCode, body)
	assert.Equal(t, "", headers.Get("Location"))
}

func TestRedirectTakesPrecedenceOverAppDomainMapping(t *testing.T) {
	client := GetClientAndLogin(t)
	defer client.Test.ResetTestState()

	sampleApp, _ := prepareTwoRunningSampleApps(t, client)
	sampleAppClient := GetAppClientForApp(t, client, sampleApp.AppName, sampleAppHttpsUrl)
	requestURL := sampleAppHttpsUrl + "/env/SERVER_URL"
	statusCode, _, body, err := requestSampleAppWithUrlNoRedirect(requestURL, sampleAppClient.Parent.Cookie)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, statusCode)
	assert.Equal(t, sampleAppHttpsUrl, body)

	assert.Nil(t, client.AppDomains.Add(sampleAppDomain, containerNameForApp(sampleApp2Name)))
	defer client.AppDomains.Delete(sampleAppDomain)
	assert.Nil(t, client.Redirects.Add(sampleAppDomain, sampleRedirectTargetDomain))
	defer client.Redirects.Delete(sampleAppDomain)

	statusCode, headers, _, err := requestSampleAppWithUrlNoRedirect(requestURL, sampleAppClient.Parent.Cookie)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusFound, statusCode)

	assert.Equal(t, sampleRedirectTargetURL, headers.Get("Location"))
}
