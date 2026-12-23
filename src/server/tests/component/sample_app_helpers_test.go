//go:build component

package component

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api_client"

	u "github.com/quollix/common/utils"
)

func newAuthenticatedHTTPClient(t *testing.T, client *api_client.QuollixClient) *http.Client {
	jar, err := cookiejar.New(nil)
	assert.Nil(t, err)
	jar.SetCookies(&url.URL{Scheme: "https", Host: "quollix.localhost"}, []*http.Cookie{client.Parent.Cookie})
	return &http.Client{Transport: sampleAppHttpClient.Transport, Jar: jar}
}

func getSampleAppResponse(t *testing.T, client *http.Client, requestURL string) (*http.Response, string) {
	response, err := client.Get(requestURL)
	assert.Nil(t, err)
	defer u.Close(response.Body)
	body, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	return response, strings.TrimSpace(string(body))
}

func assertSampleAppContent(client *api_client.QuollixClient, expected string) error {
	return assertSampleAppEndpoint(expected, client.Parent.Cookie)
}

func assertSampleAppContentWithCookie(cookie *http.Cookie) error {
	return assertSampleAppEndpoint(sampleBodyV20, cookie)
}

func assertSampleAppContentUsingSecret(client *api_client.QuollixClient, secret string) error {
	if err := exchangeAppAccessSecretForCookie(client, secret); err != nil {
		return err
	}
	return assertSampleAppContent(client, sampleBodyV20)
}

func exchangeAppAccessSecretForCookie(client *api_client.QuollixClient, secret string) error {
	return ExchangeAppAccessSecretForCookieWithUrl(client, secret, sampleAppHttpsUrl+sampleEndpoint)
}

func readSampleAppEnvValue(client *api_client.QuollixClient, name string) (string, error) {
	return readSampleAppUrl(client, sampleAppHttpsUrl+"/env/"+name)
}

func readRequiredSampleAppEnvValue(t *testing.T, client *api_client.QuollixClient, name string) string {
	value, err := readSampleAppEnvValue(client, name)
	assert.Nil(t, err)
	assert.Equal(t, 64, len(value))
	return value
}

func storeStringInSampleApp(client *api_client.QuollixClient, stringToStore string) error {
	resp, err := client.AppAccess.DoAppRequest(client.Parent.Cookie, http.MethodPost, "http://sampleapp.localhost/save-string", strings.NewReader(stringToStore))
	if resp != nil {
		defer u.Close(resp.Body)
	}
	return err
}

func readStringFromSampleApp(client *api_client.QuollixClient) (string, error) {
	resp, err := client.AppAccess.DoAppRequest(client.Parent.Cookie, http.MethodPost, "http://sampleapp.localhost/read-string", nil)
	if err != nil {
		return "", err
	}
	defer u.Close(resp.Body)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
