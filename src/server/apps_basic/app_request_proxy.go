package apps_basic

import (
	"net/http"
	"net/url"
	"server/tools"
	"server/users"
	"time"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type AppRequestProxy struct {
	AppRequestResolver     AppRequestResolver
	AppSessionService      AppSessionService
	AppRequestParser       AppRequestParser
	AppReverseProxyFactory AppReverseProxyFactory
}

var expectedSecretDoesNotExistErrors = u.MapOf(users.SecretDoesNotExistError)

func (a *AppRequestProxy) ProxyAppRequest(w http.ResponseWriter, r *http.Request, containerName string) {
	resolvedAppRequest, err := a.AppRequestResolver.ResolveAppRequest(r, containerName)
	if err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}
	if !resolvedAppRequest.AppExists {
		tools.WriteAppUnavailablePage(w, resolvedAppRequest.BaseDomain)
		return
	}
	app := resolvedAppRequest.App

	if a.handleSecretQuery(w, r, app) {
		return
	}

	authorizationStatus, err := a.AppSessionService.AuthorizeAppRequest(r, app)
	if err != nil {
		u.WriteResponseError(w, nil, err, "path", r.URL.String())
		return
	}
	switch authorizationStatus {
	case AppRequestAuthorized:
		if resolvedAppRequest.Port == "" {
			http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
			return
		}
		considerAllowingLongLivedConnection(w, app)
		a.AppReverseProxyFactory.CreateProxyToContainer(r, resolvedAppRequest.ContainerName, resolvedAppRequest.Port).ServeHTTP(w, r)
		return
	case AppRequestMissingSession:
		a.redirectToBrandAppOpen(w, r, resolvedAppRequest.BaseDomain, app.AppName, resolvedAppRequest.MappedDomain)
		return
	case AppRequestAccessDenied:
		tools.WriteAppUnavailablePage(w, resolvedAppRequest.BaseDomain)
		return
	default:
		u.WriteResponseErrorAlways(w, u.Logger.NewError("unknown app request authorization status"))
		return
	}
}

func (a *AppRequestProxy) handleSecretQuery(w http.ResponseWriter, r *http.Request, app *AppRequestData) bool {
	secret, isPresent, isValidValue := a.AppRequestParser.GetQuerySecret(r)
	if !isValidValue {
		u.WriteResponseErrorAlways(w, u.Logger.NewError("invalid input"))
		return true
	}
	if !isPresent {
		return false
	}
	if err := a.exchangeSecretAgainstAuthenticationCookieAndInstructBrowserToRepeatThatRequest(w, r, secret, app); err != nil {
		u.Logger.Error(err)
	}
	return true
}

func (a *AppRequestProxy) redirectToBrandAppOpen(w http.ResponseWriter, r *http.Request, baseDomain, appName, mappedDomain string) {
	openURL := url.URL{
		Scheme: "https",
		Host:   tools.BrandAppDomainPrefix + baseDomain,
		Path:   api.Paths.FrontendAppOpen,
	}
	query := openURL.Query()
	query.Set(tools.AppOpenQueryApp, appName)
	if mappedDomain != "" {
		query.Set(tools.AppOpenQueryMappedDomain, mappedDomain)
	}
	query.Set(tools.AppOpenQueryPath, r.URL.RequestURI())
	openURL.RawQuery = query.Encode()

	http.Redirect(w, r, openURL.String(), http.StatusFound)
}

// Jitsi keeps XMPP WebSocket connections open for the whole call. The server deadlines are useful for normal requests, but would close those calls.
func considerAllowingLongLivedConnection(w http.ResponseWriter, app *AppRequestData) {
	if app.AppName != "jitsi" {
		return
	}

	responseController := http.NewResponseController(w)
	if err := responseController.SetReadDeadline(time.Time{}); err != nil {
		u.Logger.Error(err, "app", app.AppName)
	}
	if err := responseController.SetWriteDeadline(time.Time{}); err != nil {
		u.Logger.Error(err, "app", app.AppName)
	}
}

func (a *AppRequestProxy) exchangeSecretAgainstAuthenticationCookieAndInstructBrowserToRepeatThatRequest(w http.ResponseWriter, r *http.Request, urlSecret string, app *AppRequestData) error {
	cookie, err := a.AppSessionService.CreateAppSessionCookieFromSecret(urlSecret, app)
	if err != nil {
		u.WriteResponseError(w, expectedSecretDoesNotExistErrors, err)
		return err
	}

	http.SetCookie(w, cookie)

	redirectURL := *r.URL
	query := redirectURL.Query()
	query.Del(api.BrandAppQuerySecretName)
	redirectURL.RawQuery = query.Encode()
	http.Redirect(w, r, redirectURL.String(), http.StatusFound) // #nosec G710: redirect intentionally returns the browser to the same request URL without the exchanged secret
	return nil
}
