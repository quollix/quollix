package apps_basic

import (
	"net/http"
	"server/configs"
	"server/tools"
)

type AppRequestResolver interface {
	ResolveAppRequest(r *http.Request, containerName string) (*ResolvedAppRequest, error)
}

type ResolvedAppRequest struct {
	BaseDomain    string
	App           *AppRequestData
	ContainerName string
	Port          string
	MappedDomain  string // Only mapped requests need a return domain override after login.
	AppExists     bool
}

type AppRequestResolverImpl struct {
	ConfigsService            configs.ConfigsService
	ContainerInventoryService tools.ContainerInventoryService
	AppRegistry               AppRegistry
	AppRequestParser          AppRequestParser
}

func (a *AppRequestResolverImpl) ResolveAppRequest(r *http.Request, containerName string) (*ResolvedAppRequest, error) {
	requestHost := NormalizeRequestHost(r.Host)
	baseDomain, err := a.ConfigsService.GetBaseDomain()
	if err != nil {
		return nil, err
	}

	if containerName == "" {
		return a.resolveRegularAppRequest(requestHost, baseDomain)
	}
	return a.resolveAppDomainRequest(requestHost, baseDomain, containerName), nil
}

func (a *AppRequestResolverImpl) resolveRegularAppRequest(requestHost, baseDomain string) (*ResolvedAppRequest, error) {
	appName, err := a.AppRequestParser.GetAppNameFromRequestHost(requestHost, baseDomain)
	if err != nil {
		return nil, err
	}
	app, found := a.AppRegistry.Lookup(appName)
	if !found {
		return unavailableAppRequest(baseDomain), nil
	}
	return &ResolvedAppRequest{
		BaseDomain:    baseDomain,
		App:           app,
		AppExists:     true,
		ContainerName: tools.BuildContainerName(app.Maintainer, app.AppName, app.AppName),
		Port:          app.Port,
	}, nil
}

func (a *AppRequestResolverImpl) resolveAppDomainRequest(requestHost, baseDomain, containerName string) *ResolvedAppRequest {
	identity, valid := tools.ParseContainerName(containerName)
	if !valid {
		return unavailableAppRequest(baseDomain)
	}
	app, found := a.AppRegistry.Lookup(identity.App)
	if !found || !app.OwnsContainer(*identity) {
		return unavailableAppRequest(baseDomain)
	}
	port, _ := a.ContainerInventoryService.LookupPort(containerName)
	return &ResolvedAppRequest{
		BaseDomain:    baseDomain,
		App:           app,
		AppExists:     true,
		ContainerName: containerName,
		Port:          port,
		MappedDomain:  requestHost,
	}
}

func unavailableAppRequest(baseDomain string) *ResolvedAppRequest {
	return &ResolvedAppRequest{BaseDomain: baseDomain, App: &AppRequestData{}}
}
