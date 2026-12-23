//go:build frontend

package frontend

import (
	"testing"
	"time"

	"server/tests/component"
	"server/tests/frontend_pages"

	"github.com/quollix/common/quollix/api"
)

const (
	sidebarGroupApps         = "sidebar-group-apps"
	sidebarGroupIdentity     = "sidebar-group-identity"
	sidebarGroupFederation   = "sidebar-group-federation"
	sidebarGroupSystem       = "sidebar-group-system"
	sidebarGroupNetworking   = "sidebar-group-networking"
	sidebarLinkInstalledApps = "sidebar-link-installed-apps"
	sidebarLinkStore         = "sidebar-link-store"
	sidebarLinkMaintenance   = "sidebar-link-maintenance"
	sidebarLinkAppSso        = "sidebar-link-app-sso"
	sidebarLinkAppExtensions = "sidebar-link-app-extensions"
	sidebarLinkAppSecrets    = "sidebar-link-app-secrets"
	sidebarLinkProviders     = "sidebar-link-providers"
	sidebarLinkClients       = "sidebar-link-clients"
	sidebarLinkUsers         = "sidebar-link-users"
	sidebarLinkGroups        = "sidebar-link-groups"
	sidebarLinkBackups       = "sidebar-link-backups"
	sidebarLinkTerminal      = "sidebar-link-terminal"
	sidebarLinkEmail         = "sidebar-link-email"
	sidebarLinkFeedback      = "sidebar-link-feedback"
	sidebarLinkSettings      = "sidebar-link-settings"
	sidebarLinkRedirects     = "sidebar-link-redirects"
	sidebarLinkAppDomains    = "sidebar-link-app-domains"
	sidebarUserLink          = "sidebar-user-link"
)

func TestSidebarNavigationAsAdmin(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.OpenInstalledAppsPage()
	frame.Assert.PagePath(api.Paths.FrontendInstalledApps)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkStore)
	frame.Assert.PagePath(api.Paths.FrontendStore)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkMaintenance)
	frame.Assert.PagePath(api.Paths.FrontendMaintenance)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkAppSso)
	frame.Assert.PagePath(api.Paths.FrontendAppSso)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkAppExtensions)
	frame.Assert.PagePath(api.Paths.FrontendAppsWithExtensions)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkAppSecrets)
	frame.Assert.PagePath(api.Paths.FrontendAppsWithSecrets)

	frame.Browser.ClickSidebarLink(sidebarGroupIdentity, sidebarLinkUsers)
	frame.Assert.PagePath(api.Paths.FrontendUsers)

	frame.Browser.ClickSidebarLink(sidebarGroupFederation, sidebarLinkProviders)
	frame.Assert.PagePath(api.Paths.FrontendProviders)

	frame.Browser.ClickSidebarLink(sidebarGroupFederation, sidebarLinkClients)
	frame.Assert.PagePath(api.Paths.FrontendClients)

	frame.Browser.ClickSidebarLink(sidebarGroupNetworking, sidebarLinkRedirects)
	frame.Assert.PagePath(api.Paths.FrontendRedirects)

	frame.Browser.ClickSidebarLink(sidebarGroupNetworking, sidebarLinkAppDomains)
	frame.Assert.PagePath(api.Paths.FrontendAppDomains)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkBackups)
	frame.Assert.PagePath(api.Paths.FrontendBackedUpApps)

	frame.Browser.ClickSidebarLink(sidebarGroupSystem, sidebarLinkSettings)
	frame.Assert.PagePath(api.Paths.FrontendSettings)

	frame.Browser.ClickSidebarLink(sidebarGroupIdentity, sidebarLinkGroups)
	frame.Assert.PagePath(api.Paths.FrontendGroups)

	frame.Browser.ClickSidebarLink(sidebarGroupSystem, sidebarLinkTerminal)
	frame.Assert.PagePath(api.Paths.FrontendTerminalApps)

	frame.Browser.ClickSidebarLink(sidebarGroupSystem, sidebarLinkEmail)
	frame.Assert.PagePath(api.Paths.FrontendEmail)

	frame.Browser.ClickSidebarUserLink()
	frame.Assert.PagePath(api.Paths.FrontendAccount)

	frame.Browser.ClickSidebarLink(sidebarGroupApps, sidebarLinkInstalledApps)
	frame.Assert.PagePath(api.Paths.FrontendInstalledApps)
}

func TestFrameFlushLogsAndCollectMetrics(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()
	component.InstallGrafana(t, frame.Client)
	component.WaitForMonitoringReady(t, frame.Client)

	frame.Pages.OpenInstalledAppsPage()
	frame.Browser.FlushLogs().Assert.SnackbarVisibleWithTextEventually("Logs flushed successfully.")
	frame.Browser.CollectMetrics().Assert.SnackbarVisibleWithTextEventuallyWithin("Metrics collected successfully.", 30*time.Second)
}

func TestAccountTabVisibilityForAnonymousAndAuthenticated(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Browser.ClickSidebarUserLink()
	frame.Assert.PagePath(api.Paths.FrontendAccount)

	frame.Session.SignOutViaClient()
	frame.Pages.GoToInstalledAppsPage().Frame.Assert.PagePath(api.Paths.FrontendInstalledApps)
	frame.Assert.ElementNotPresent("#" + sidebarUserLink)
	frame.Assert.ElementNotPresent("#" + sidebarLinkFeedback)
}

func TestFrameWipeLogsAndMetrics(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()
	component.InstallGrafana(t, frame.Client)
	component.WaitForMonitoringReady(t, frame.Client)

	frame.Pages.OpenInstalledAppsPage()
	frame.Browser.WipeLogs()
	frame.Browser.WipeMetrics()
}
