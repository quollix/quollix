package apps_basic

import (
	"net"
	"net/http"
	"server/tools"
	"strings"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
	"github.com/quollix/common/validation"
)

type AppRequestParser interface {
	GetAppNameFromRequestHost(requestHost, baseDomain string) (string, error)
	GetQuerySecret(r *http.Request) (string, bool, bool)
}

const HostDoesNotEndWithBaseDomainError = "host in HTTP request does not end with base domain, but it should have"

type AppRequestParserImpl struct{}

func NormalizeRequestHost(rawHost string) string {
	if host, _, err := net.SplitHostPort(rawHost); err == nil {
		rawHost = host
	}
	return strings.TrimSuffix(strings.ToLower(rawHost), ".")
}

func (a *AppRequestParserImpl) GetAppNameFromRequestHost(requestHost, baseDomain string) (string, error) {
	if !strings.HasSuffix(requestHost, baseDomain) {
		return "", u.Logger.NewError(HostDoesNotEndWithBaseDomainError, tools.RequestHostField, requestHost, tools.BaseDomainField, baseDomain)
	}

	return strings.TrimSuffix(requestHost, "."+baseDomain), nil
}

func (a *AppRequestParserImpl) GetQuerySecret(r *http.Request) (secret string, isPresent bool, isValidValue bool) {
	secret = r.URL.Query().Get(api.BrandAppQuerySecretName)
	if secret == "" {
		return "", false, true
	}

	err := validation.Validate("secret", validation.FieldSecret, secret)
	if err != nil {
		return "", false, false
	}
	return secret, true, true
}
