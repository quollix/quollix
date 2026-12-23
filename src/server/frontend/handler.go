package frontend

import (
	"bytes"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"server/apps_basic"
	"server/configs"
	frontendpages "server/frontend/pages"
	"server/networking"
	"server/tools"
	"server/users"

	"github.com/quollix/common/frontend"
	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
	"github.com/quollix/common/validation"
)

type TemplateHandlerImpl struct {
	FrontendEngine            frontend.EngineService
	PageRenderer              frontendpages.PageRenderer
	PageDataBuilder           FrontendPageDataBuilder
	AppRegistry               apps_basic.AppRegistry
	UserService               users.UserService
	AppDomainService          networking.AppDomainService
	ContainerInventoryService tools.ContainerInventoryService
	RedirectService           networking.RedirectService
	ConfigsService            configs.ConfigsService
	AppSessionService         apps_basic.AppSessionService
	BackedUpAppsLoaderHandler *BackedUpAppsLoaderHandler
}

func (t *TemplateHandlerImpl) SignInHandler(w http.ResponseWriter, r *http.Request) {
	nextURL := r.URL.Query().Get(tools.SignInQueryNext)
	if !hasValidNextURL(nextURL) {
		u.Logger.Error(u.Logger.NewError("invalid next URL", "next", nextURL))
		http.Redirect(w, r, api.Paths.FrontendSignIn, http.StatusFound)
		return
	}

	content, err := t.PageDataBuilder.BuildSignInPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "sign-in",
		Content:  content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func hasValidNextURL(nextURL string) bool {
	if nextURL == "" {
		return true
	}
	if containsSpaceOrControlCharacter(nextURL) {
		return false
	}
	if !strings.HasPrefix(nextURL, "/") || strings.HasPrefix(nextURL, "//") {
		return false
	}
	parsedURL, err := url.ParseRequestURI(nextURL)
	if err != nil {
		return false
	}
	return !parsedURL.IsAbs() && parsedURL.Host == ""
}

func containsSpaceOrControlCharacter(value string) bool {
	for _, currentRune := range value {
		if unicode.IsSpace(currentRune) || unicode.IsControl(currentRune) {
			return true
		}
	}
	return false
}

func (t *TemplateHandlerImpl) SettingsHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildSettingsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "settings",
		InfoIconRedirectPath: tools.Links.UsageDocs.Settings,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) RedirectsHandler(w http.ResponseWriter, r *http.Request) {
	redirects, err := t.RedirectService.ListRedirects()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	t.renderPage(w, r, frontendpages.PageRenderRequest{
		PageName:             "redirects",
		PageTitle:            "Redirects",
		InfoIconRedirectPath: tools.Links.UsageDocs.Redirects,
		Content:              &RedirectsPageContent{Redirects: redirects},
	})
}

func (t *TemplateHandlerImpl) AppDomainsHandler(w http.ResponseWriter, r *http.Request) {
	appDomains, err := t.AppDomainService.ListAppDomains()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	runningContainers, err := t.ContainerInventoryService.ListRunningContainers()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	containers := filterAppDomainContainerNames(runningContainers)
	t.renderPage(w, r, frontendpages.PageRenderRequest{
		PageName:             "app-domains",
		PageTitle:            "App domains",
		InfoIconRedirectPath: tools.Links.UsageDocs.AppDomains,
		Content:              &AppDomainsPageContent{AppDomains: appDomains, Containers: containers},
	})
}

func filterAppDomainContainerNames(containers []tools.RunningAppContainer) []string {
	appNames := make([]string, 0, len(containers))
	for _, container := range containers {
		if container.Port != "" && container.Name != tools.BrandAppContainerName && container.Name != tools.OfficialDatabaseAppContainerName {
			appNames = append(appNames, container.Name)
		}
	}
	return appNames
}

func (t *TemplateHandlerImpl) InstalledAppsHandler(w http.ResponseWriter, r *http.Request) {
	usersId, role, err := t.UserService.GetUserIdAndRoleFromQuollixRequest(r)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildInstalledAppsPage(usersId, role)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "installed-apps",
		InfoIconRedirectPath: tools.Links.UsageDocs.InstalledApps,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AppsWithExtensionsHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildAppsWithExtensionsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "apps-with-extensions",
		InfoIconRedirectPath: tools.Links.UsageDocs.Extensions,
		PageTitle:            "Apps with extensions",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AppExtensionsHandler(w http.ResponseWriter, r *http.Request) {
	appId, err := strconv.Atoi(r.URL.Query().Get("app_id"))
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildAppExtensionsPage(appId)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:  "app-extensions",
		PageTitle: "App extensions",
		Content:   content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AppsWithSecretsHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildAppsWithSecretsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "apps-with-secrets",
		InfoIconRedirectPath: tools.Links.UsageDocs.AppSecrets,
		PageTitle:            "Apps with secrets",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AppSecretHandler(w http.ResponseWriter, r *http.Request) {
	appId, err := strconv.Atoi(r.URL.Query().Get("appId"))
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildAppSecretPage(appId)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "app-secrets",
		InfoIconRedirectPath: tools.Links.UsageDocs.AppSecrets,
		PageTitle:            "App secrets",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) OpenInstalledAppHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	appName := query.Get(tools.AppOpenQueryApp)
	if err := validation.Validate("app", validation.FieldDefault, appName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	baseDomain, err := t.ConfigsService.GetBaseDomain()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	app, found := t.AppRegistry.Lookup(appName)
	if !found {
		tools.WriteAppUnavailablePage(w, baseDomain)
		return
	}

	domain, valid := t.resolveAppOpenDomain(app, baseDomain, query.Get(tools.AppOpenQueryMappedDomain))
	if !valid {
		http.Error(w, "invalid app domain", http.StatusBadRequest)
		return
	}
	appURL, err := buildAppOpenURL(query.Get(tools.AppOpenQueryPath), domain)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	status, err := t.AppSessionService.AuthorizeAppOpen(r, app)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	switch status {
	case apps_basic.AppRequestMissingSession:
		http.Redirect(w, r, users.BuildSignInURLForRequest(r), http.StatusFound) // #nosec G710: local sign-in URL with encoded return path.
	case apps_basic.AppRequestAccessDenied:
		tools.WriteAppUnavailablePage(w, baseDomain)
	case apps_basic.AppRequestAuthorized:
		if app.AccessPolicy != api.Policies.PublicAccessPolicy {
			secret, err := t.AppSessionService.GenerateAppOpenSecret(r, app)
			if err != nil {
				t.pageCreationFailed(w, err)
				return
			}
			addAppOpenSecret(appURL, secret)
		}
		http.Redirect(w, r, appURL.String(), http.StatusFound) // #nosec G710: validated app domain and relative path.
	default:
		t.pageCreationFailed(w, u.Logger.NewError("unknown app request authorization status"))
	}
}

func (t *TemplateHandlerImpl) resolveAppOpenDomain(app *apps_basic.AppRequestData, baseDomain, mappedDomain string) (string, bool) {
	if mappedDomain == "" {
		return app.AppName + "." + baseDomain, true
	}

	containerName, mapped := t.AppDomainService.Lookup(mappedDomain)
	if !mapped {
		return "", false
	}
	identity, valid := tools.ParseContainerName(containerName)
	if !valid || !app.OwnsContainer(*identity) {
		return "", false
	}
	return mappedDomain, true
}

func addAppOpenSecret(appURL *url.URL, secret string) {
	query := appURL.Query()
	query.Set(api.BrandAppQuerySecretName, secret)
	appURL.RawQuery = query.Encode()
}

func buildAppOpenURL(rawPath, targetDomain string) (*url.URL, error) {
	appPath, err := parseAppOpenPath(rawPath)
	if err != nil {
		return nil, err
	}

	return &url.URL{
		Scheme:   "https",
		Host:     targetDomain,
		Path:     appPath.Path,
		RawPath:  appPath.RawPath,
		RawQuery: appPath.RawQuery,
	}, nil
}

func parseAppOpenPath(rawPath string) (*url.URL, error) {
	if rawPath == "" {
		rawPath = "/"
	}
	if !strings.HasPrefix(rawPath, "/") {
		return nil, u.Logger.NewError("app path must start with /", "path", rawPath)
	}

	appPath, err := url.ParseRequestURI(rawPath)
	if err != nil {
		return nil, err
	}
	if appPath.IsAbs() || appPath.Host != "" || !strings.HasPrefix(appPath.Path, "/") {
		return nil, u.Logger.NewError("app path must be relative", "path", rawPath)
	}
	return appPath, nil
}

func (t *TemplateHandlerImpl) UsersHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildUsersPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "users",
		InfoIconRedirectPath: tools.Links.UsageDocs.Users,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) StoreHandler(w http.ResponseWriter, r *http.Request) {
	maintainerName, appName, showUnofficial, isSearch := parseStorePageQuery(r.URL.Query())

	if err := validation.Validate(frontendpages.QueryParams.Store.MaintainerName, validation.FieldSearchTerm, maintainerName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if err := validation.Validate(frontendpages.QueryParams.Store.AppName, validation.FieldSearchTerm, appName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildStorePage(maintainerName, appName, showUnofficial, isSearch)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "app-store",
		InfoIconRedirectPath: tools.Links.UsageDocs.AppStore,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func parseStorePageQuery(query url.Values) (string, string, bool, bool) {
	maintainerName := query.Get(frontendpages.QueryParams.Store.MaintainerName)
	appName := query.Get(frontendpages.QueryParams.Store.AppName)
	showUnofficial := query.Get(frontendpages.QueryParams.Store.ShowUnofficial) == "true"
	if !showUnofficial {
		maintainerName = ""
	}
	return maintainerName, appName, showUnofficial, query.Get(frontendpages.QueryParams.Store.IsSearch) == "true"
}

func (t *TemplateHandlerImpl) VersionsHandler(w http.ResponseWriter, r *http.Request) {
	maintainer := r.URL.Query().Get("maintainer")
	app := r.URL.Query().Get("app")

	if err := validation.Validate("maintainer", validation.FieldDefault, maintainer); err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}
	if err := validation.Validate("app", validation.FieldDefault, app); err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}

	content, err := t.PageDataBuilder.BuildVersionsPage(maintainer, app)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "versions",
		InfoIconRedirectPath: tools.Links.UsageDocs.StoreVersions,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) BackedUpAppsHandler(w http.ResponseWriter, r *http.Request) {
	// Backup pages intentionally render an empty SSR shell and load data with page-local JavaScript.
	//
	// Facts:
	// - Quollix runs inside Docker and normally keeps the browser request open until SSR has built the full page.
	// - Reading backup repository data starts helper containers that connect to the backup server.
	//
	// Issue:
	// - If SSR waits for the backup lookup, the browser connection stays open while Docker starts or stops helper containers.
	// - Those container lifecycle changes can refresh Docker networking and interrupt the open browser connection, which shows up as a network changed error.
	//
	// Solution:
	// - First return a stable page shell without backup data.
	// - Then start the backup lookup asynchronously and let the frontend poll a JSON endpoint until the data is ready.
	content, err := t.PageDataBuilder.BuildBackedUpAppsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if content.IsBackupEnabled {
		t.BackedUpAppsLoaderHandler.StartLoading()
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "backed-up-apps",
		InfoIconRedirectPath: tools.Links.UsageDocs.Backups,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) EmailPageHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildEmailPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "email",
		InfoIconRedirectPath: tools.Links.UsageDocs.Email,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) TerminalAppsPageHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildTerminalAppsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "terminal-apps",
		InfoIconRedirectPath: tools.Links.UsageDocs.Terminal,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) TerminalServicesPageHandler(w http.ResponseWriter, r *http.Request) {
	selectedMaintainer := r.URL.Query().Get("maintainer")
	selectedAppName := r.URL.Query().Get("appName")

	if err := validation.Validate("selected_maintainer", validation.FieldDefaultOrEmpty, selectedMaintainer); err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if err := validation.Validate("selected_app_name", validation.FieldDefaultOrEmpty, selectedAppName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildTerminalServicesPage(selectedMaintainer, selectedAppName)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "terminal-services",
		InfoIconRedirectPath: tools.Links.UsageDocs.Terminal,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) TerminalViewPageHandler(w http.ResponseWriter, r *http.Request) {
	selectedMaintainer := r.URL.Query().Get("maintainer")
	selectedAppName := r.URL.Query().Get("appName")
	selectedServiceName := r.URL.Query().Get("serviceName")

	if err := validation.Validate("selected_maintainer", validation.FieldDefaultOrEmpty, selectedMaintainer); err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if err := validation.Validate("selected_app_name", validation.FieldDefaultOrEmpty, selectedAppName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if err := validation.Validate("selected_service_name", validation.FieldDefaultOrEmpty, selectedServiceName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildTerminalViewPage(selectedMaintainer, selectedAppName, selectedServiceName)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "terminal-view",
		InfoIconRedirectPath: tools.Links.UsageDocs.Terminal,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) GroupsPageHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildGroupsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "groups",
		InfoIconRedirectPath: tools.Links.UsageDocs.Groups,
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) GroupMembersPageHandler(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.URL.Query().Get("group-id"))
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildGroupMembersPage(groupId)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "group-members",
		Content:  content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) GroupAppsPageHandler(w http.ResponseWriter, r *http.Request) {
	groupId, err := strconv.Atoi(r.URL.Query().Get("group-id"))
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildGroupAppsPage(groupId)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "group-apps",
		Content:  content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) pageCreationFailed(w http.ResponseWriter, err error) {
	t.PageRenderer.PageCreationFailed(w, err)
}

func (t *TemplateHandlerImpl) renderPage(w http.ResponseWriter, r *http.Request, request frontendpages.PageRenderRequest) {
	request.ResponseWriter = w
	request.Request = r
	t.PageRenderer.RenderPage(request)
}

func (t *TemplateHandlerImpl) ListBackupsHandler(w http.ResponseWriter, r *http.Request) {
	request := api.MaintainerAndApp{
		Maintainer: r.URL.Query().Get("maintainer"),
		AppName:    r.URL.Query().Get("app"),
	}
	if err := validation.Validate("Maintainer", validation.FieldDefault, request.Maintainer); err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	if err := validation.Validate("AppName", validation.FieldDefault, request.AppName); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildBackupsPage(request)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "backups",
		Content:  content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) SetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	if err := validation.Validate("token", validation.FieldSecret, token); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	content, err := t.PageDataBuilder.BuildSetPasswordPage(token)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "set-password",
		Content:  content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AppSsoHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildAppSsoPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "sso",
		InfoIconRedirectPath: tools.Links.UsageDocs.AppSso,
		PageTitle:            "Single sign-on for apps",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) ProvidersHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildProvidersPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "providers",
		InfoIconRedirectPath: tools.Links.UsageDocs.OidcProviders,
		PageTitle:            "OIDC providers",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) OidcClientsHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildOidcClientsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "clients",
		InfoIconRedirectPath: tools.Links.UsageDocs.OidcClients,
		PageTitle:            "OIDC clients",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) ReloadFrontendTemplatesFromFileSystemHandler(w http.ResponseWriter, r *http.Request) {
	err := t.FrontendEngine.Reload()
	if err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}
}

func (t *TemplateHandlerImpl) MaintenancePageHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildMaintenancePage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName:             "maintenance",
		InfoIconRedirectPath: tools.Links.UsageDocs.Maintenance,
		PageTitle:            "Maintenance policy",
		Content:              content,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) AlertsPageHandler(w http.ResponseWriter, r *http.Request) {
	content, err := t.PageDataBuilder.BuildAlertsPage()
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	t.renderPage(w, r, frontendpages.PageRenderRequest{
		PageName:             "alerts",
		PageTitle:            "Alerts",
		InfoIconRedirectPath: tools.Links.UsageDocs.Alerts,
		Content:              content,
	})
}

func (t *TemplateHandlerImpl) PageNotFoundHandler(w http.ResponseWriter, r *http.Request) {
	t.pageCreationFailed(w, u.Logger.NewError("page creation failed", "path", r.URL.Path))
}

func (t *TemplateHandlerImpl) WebResourcesProviderHandler(w http.ResponseWriter, r *http.Request) {
	if contentType := mime.TypeByExtension(path.Ext(r.URL.Path)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}

	if contentBytes, ok := t.FrontendEngine.Asset(r.URL.Path); ok {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(contentBytes))
		return
	}

	contentBytes, ok, err := t.FrontendEngine.RawAsset(r.URL.Path)
	if err != nil {
		u.Logger.Error(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(contentBytes))
}

func (t *TemplateHandlerImpl) AccountPageHandler(w http.ResponseWriter, r *http.Request) {
	user, err := users.GetAuthFromContext(r)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	accountPageData := t.PageDataBuilder.BuildAccountPageData(user)
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "account",
		Content:  accountPageData,
	}
	t.renderPage(w, r, pageRenderRequest)
}

func (t *TemplateHandlerImpl) UserEditPageHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("user-id")
	if _, err := strconv.Atoi(userId); err != nil {
		t.pageCreationFailed(w, err)
		return
	}

	page, err := t.PageDataBuilder.BuildUserEditPageData(userId)
	if err != nil {
		t.pageCreationFailed(w, err)
		return
	}
	pageRenderRequest := frontendpages.PageRenderRequest{
		PageName: "edit-user",
		Content:  page,
	}
	t.renderPage(w, r, pageRenderRequest)
}
