package apps_basic

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"

	"server/tools"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type AppReverseProxyFactory interface {
	CreateProxyToContainer(originalRequest *http.Request, containerName, port string) *httputil.ReverseProxy
}

type AppReverseProxyFactoryImpl struct {
	Config *tools.GlobalConfig
}

func (a *AppReverseProxyFactoryImpl) CreateProxyToContainer(originalRequest *http.Request, containerName, port string) *httputil.ReverseProxy {
	upstream := fmt.Sprintf("%s:%s", containerName, port)
	errorHandler := appProxyErrorHandler{containerName: containerName, upstream: upstream}
	proxy := &httputil.ReverseProxy{
		ErrorHandler: errorHandler.ServeHTTPError,
		ErrorLog:     log.New(errorHandler, "", 0),
	}
	proxy.Rewrite = func(proxyRequest *httputil.ProxyRequest) {
		newProxyRequest := proxyRequest.Out
		newProxyRequest.Header.Set("X-Forwarded-Host", originalRequest.Host)
		newProxyRequest.Header.Set("X-Forwarded-Proto", a.Config.AppForwardedProto)
		newProxyRequest.Host = originalRequest.Host
		newProxyRequest.URL.Scheme = "http"
		newProxyRequest.URL.Host = upstream
		query := newProxyRequest.URL.Query()
		query.Del(api.BrandAppQuerySecretName)
		newProxyRequest.URL.RawQuery = query.Encode()
		newProxyRequest.Header.Del(api.BrandAppAuthCookieName)

		removeAuthCookie(newProxyRequest, originalRequest)
	}
	return proxy
}

type appProxyErrorHandler struct {
	containerName string
	upstream      string
}

func (h appProxyErrorHandler) ServeHTTPError(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		return
	}
	h.logProxyFailure(err.Error())
	w.WriteHeader(http.StatusBadGateway)
}

func (h appProxyErrorHandler) Write(p []byte) (int, error) {
	h.logProxyFailure(strings.TrimSpace(string(p)))
	return len(p), nil
}

func (h appProxyErrorHandler) logProxyFailure(message string) {
	lowerMessage := strings.ToLower(message)
	if strings.Contains(lowerMessage, "connection refused") || strings.Contains(lowerMessage, "no such host") {
		// These transient startup and DNS failures can occur during normal operation and should not trigger error alerts.
		u.Logger.Warn(message, "container", h.containerName, "upstream", h.upstream)
	} else {
		u.Logger.Error(message, "container", h.containerName, "upstream", h.upstream)
	}
}

func removeAuthCookie(proxyRequest *http.Request, originalRequest *http.Request) {
	var newCookies []string
	for _, cookie := range originalRequest.Cookies() {
		if cookie.Name != api.BrandAppAuthCookieName {
			newCookies = append(newCookies, cookie.String())
		}
	}
	if len(newCookies) > 0 {
		proxyRequest.Header.Set("Cookie", strings.Join(newCookies, "; "))
	} else {
		proxyRequest.Header.Del("Cookie")
	}
}
