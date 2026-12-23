package ingress

import (
	"net/http"
	"server/apps_basic"
	"server/configs"
	"server/networking"

	"github.com/go-chi/chi/v5"
	u "github.com/quollix/common/utils"
)

type SetupHandler struct {
	AppManager       apps_basic.AppService
	ConfigsRepo      configs.ConfigsRepository
	Router           chi.Router
	AppRequestProxy  *apps_basic.AppRequestProxy
	AuthService      AuthService
	RedirectService  networking.RedirectService
	AppDomainService networking.AppDomainService
}

func (s *SetupHandler) ProxyMiddleware(w http.ResponseWriter, r *http.Request) {
	requestHost := apps_basic.NormalizeRequestHost(r.Host)
	originHeaderValue := r.Header.Get("Origin")
	isAddressedToApp, err := s.AuthService.IsRequestAddressedToAnApp(requestHost, originHeaderValue)
	if err != nil {
		u.WriteResponseError(w, u.MapOf(CrossRequestsToBrandAppNotAllowedErrorMessage, InvalidOriginHeader), err)
		return
	}

	if targetDomain, found := s.RedirectService.Lookup(requestHost); found {
		http.Redirect(w, r, "https://"+targetDomain, http.StatusFound) // #nosec G710: cross-domain redirects use administrator-configured destinations.
		return
	}
	containerName, mapped := s.AppDomainService.Lookup(requestHost)
	if mapped || isAddressedToApp {
		s.AppRequestProxy.ProxyAppRequest(w, r, containerName)
	} else {
		// request is not proxied to an app, and instead passed to Quollix frontend or backend routes
		s.Router.ServeHTTP(w, r)
	}
}

type AuthService interface {
	IsRequestAddressedToAnApp(requestHost, originHeaderValue string) (bool, error)
}

type AuthServiceImpl struct {
	ConfigsService   configs.ConfigsService
	AppRequestPolicy AppRequestPolicy
	CertificateTools CertificateTools
}

func (a *AuthServiceImpl) IsRequestAddressedToAnApp(requestHost, originHeaderValue string) (bool, error) {
	baseDomain, err := a.ConfigsService.GetBaseDomain()
	if err != nil {
		return false, err
	}
	requestOriginHost, err := a.CertificateTools.GetHostFromOriginHeaderValue(originHeaderValue)
	if err != nil {
		return false, err
	}

	err = a.AppRequestPolicy.ValidateRequestOrigin(requestHost, requestOriginHost, baseDomain)
	if err != nil {
		return false, err
	}

	isAppRequest := a.AppRequestPolicy.IsRequestAddressedToAnApp(requestHost, baseDomain)
	return isAppRequest, nil
}
