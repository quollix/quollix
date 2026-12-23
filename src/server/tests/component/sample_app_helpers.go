package component

import (
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/quollix/common/quollix/api_client"

	u "github.com/quollix/common/utils"
)

const (
	sampleEndpoint       = "/"
	sampleAppDomain      = "sampleapp.localhost"
	sampleAppHttpsUrl    = "https://" + sampleAppDomain
	sampleBodyV20        = "this is version 2.0"
	contentRetryTimeout  = 3 * time.Second
	contentRetryInterval = 50 * time.Millisecond
)

var sampleAppHttpClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // #nosec G402: tests intentionally connect to the local test certificate
		},
	},
}

var sampleAppNoRedirectHttpClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // #nosec G402: tests intentionally connect to the local test certificate
		},
	},
	CheckRedirect: func(request *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
}

func AssertSampleAppDefaultContent(client *api_client.QuollixClient, anonymousCall bool) error {
	if anonymousCall {
		return assertSampleAppEndpoint(sampleBodyV20, nil)
	}
	return assertSampleAppEndpoint(sampleBodyV20, client.Parent.Cookie)
}

func ExchangeAppAccessSecretForCookieWithUrl(client *api_client.QuollixClient, secret string, appUrl string) error {
	return u.EventuallyWithTimeout(contentRetryTimeout, contentRetryInterval, func() error {
		cookie, err := client.AppAccess.ExchangeSecretForAppAccessCookie(secret, appUrl)
		if err != nil {
			return err
		}
		client.Parent.Cookie = cookie
		return nil
	})
}

func ReadSampleAppHeaderValue(client *api_client.QuollixClient, baseUrl string, name string) (string, error) {
	return readSampleAppUrl(client, strings.TrimSuffix(baseUrl, "/")+"/header/"+name)
}

func readSampleAppUrl(client *api_client.QuollixClient, appUrl string) (string, error) {
	var body string
	err := u.EventuallyWithTimeout(contentRetryTimeout, contentRetryInterval, func() error {
		status, responseBody, requestErr := requestSampleAppWithClientUrl(client, appUrl)
		if requestErr != nil {
			return requestErr
		}
		if status != http.StatusOK {
			return u.Logger.NewError("request failed", "status_code", status, "response_body", responseBody)
		}
		body = responseBody
		return nil
	})
	if err != nil {
		return "", err
	}
	return body, nil
}

func requestSampleAppWithClientUrl(client *api_client.QuollixClient, appUrl string) (int, string, error) {
	resp, err := client.AppAccess.DoAppRequest(client.Parent.Cookie, http.MethodPost, appUrl, nil)
	if err != nil {
		return 0, "", err
	}
	defer u.Close(resp.Body)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", err
	}
	return resp.StatusCode, strings.TrimSuffix(string(body), "\n"), nil
}

func assertSampleAppEndpoint(expected string, cookie *http.Cookie) error {
	return u.EventuallyWithTimeout(contentRetryTimeout, contentRetryInterval, func() error {
		status, body, err := requestSampleApp(sampleEndpoint, cookie)
		if err != nil {
			return err
		}
		return assertResponse(status, body, expected)
	})
}

func requestSampleApp(endpoint string, cookie *http.Cookie) (int, string, error) {
	return requestSampleAppWithUrl(sampleAppHttpsUrl+endpoint, cookie)
}

func requestSampleAppWithUrl(appUrl string, cookie *http.Cookie) (int, string, error) {
	return requestSampleAppWithHttpClient(sampleAppHttpClient, appUrl, cookie)
}

func requestSampleAppWithUrlNoRedirect(appUrl string, cookie *http.Cookie) (int, http.Header, string, error) {
	statusCode, headers, body, err := requestSampleAppWithHttpClientAndHeaders(sampleAppNoRedirectHttpClient, appUrl, cookie)
	return statusCode, headers, body, err
}

func requestSampleAppWithHttpClient(client *http.Client, appUrl string, cookie *http.Cookie) (int, string, error) {
	statusCode, _, body, err := requestSampleAppWithHttpClientAndHeaders(client, appUrl, cookie)
	return statusCode, body, err
}

func requestSampleAppWithHttpClientAndHeaders(client *http.Client, appUrl string, cookie *http.Cookie) (int, http.Header, string, error) {
	req, err := http.NewRequest("POST", appUrl, nil)
	if err != nil {
		return 0, nil, "", err
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, "", err
	}
	defer u.Close(resp.Body)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, "", err
	}
	return resp.StatusCode, resp.Header, strings.TrimSuffix(string(body), "\n"), nil
}

func assertResponse(actualStatusCode int, actualResponseBody string, expectedResponseBody string) error {
	if actualStatusCode != http.StatusOK || actualResponseBody != expectedResponseBody {
		return u.Logger.NewError("request failed", "status_code", actualStatusCode, "response_body", actualResponseBody)
	}
	return nil
}
