//go:build frontend

package frontend

import (
	"server/tests/frontend_pages"
	"testing"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
)

func TestAlertsPage_ShowsDefaultSettings(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	page := frame.Pages.OpenAlertsPage()
	frame.Assert.PagePath(api.Paths.FrontendAlerts)

	alerts := page.ListAlerts()
	assert.Equal(t, 5, len(alerts))
	assert.Equal(t, frontend_pages.AlertEntry{
		Id: "cpu", Enabled: true, Status: "healthy",
		StatusIndicatorClass: "alert-status-indicator alert-status-indicator-healthy",
	}, *page.GetRequiredAlert("cpu"))
	assert.Equal(t, frontend_pages.AlertEntry{
		Id: "memory", Enabled: true, Status: "pending",
		StatusIndicatorClass: "alert-status-indicator alert-status-indicator-pending",
	}, *page.GetRequiredAlert("memory"))
	assert.Equal(t, frontend_pages.AlertEntry{
		Id: "disk", Enabled: true, Status: "healthy",
		StatusIndicatorClass: "alert-status-indicator alert-status-indicator-healthy",
	}, *page.GetRequiredAlert("disk"))
	assert.Equal(t, frontend_pages.AlertEntry{
		Id: "certificate", Enabled: true, Status: "healthy",
		StatusIndicatorClass: "alert-status-indicator alert-status-indicator-healthy",
	}, *page.GetRequiredAlert("certificate"))
	assert.Equal(t, frontend_pages.AlertEntry{
		Id: "quollix-errors", Enabled: true, Status: "healthy",
		StatusIndicatorClass: "alert-status-indicator alert-status-indicator-healthy",
	}, *page.GetRequiredAlert("quollix-errors"))

	expectedEnabled := map[string]bool{
		"cpu":            false,
		"memory":         false,
		"disk":           false,
		"certificate":    false,
		"quollix-errors": false,
	}
	for alertId, enabled := range expectedEnabled {
		page.SetAlertEnabled(alertId, enabled)
	}
	page.SaveAndAssertSuccessSnackbar()
	frame.Browser.ReloadPage()
	for alertId, enabled := range expectedEnabled {
		assert.Equal(t, enabled, page.GetRequiredAlert(alertId).Enabled)
		assert.Equal(t, "unknown", page.GetRequiredAlert(alertId).Status)
		assert.Equal(t, "alert-status-indicator alert-status-indicator-unknown", page.GetRequiredAlert(alertId).StatusIndicatorClass)
	}
}

func TestFiringAlertToggle_ShowsAndHidesSidebarIndicators(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	frame.Pages.GoToInstalledAppsPage()
	frame.Assert.AlertIndicatorsNotVisible()

	frame.Browser.ClickDevelopmentFiringAlertToggle()
	frame.Assert.AlertIndicatorsVisible()
	page := frame.Pages.OpenAlertsPage()
	assert.Equal(t, "firing", page.GetRequiredAlert("cpu").Status)
	assert.Equal(t, "alert-status-indicator alert-status-indicator-firing", page.GetRequiredAlert("cpu").StatusIndicatorClass)

	frame.Browser.ClickDevelopmentFiringAlertToggle()
	frame.Assert.AlertIndicatorsNotVisible()
	assert.Equal(t, "healthy", page.GetRequiredAlert("cpu").Status)

	frame.Browser.ClickDevelopmentFiringAlertToggle()
	frame.Assert.AlertIndicatorsVisible()
	page.SetAlertEnabled("cpu", false).SaveAndAssertSuccessSnackbar()
	assert.Equal(t, "unknown", page.GetRequiredAlert("cpu").Status)
	assert.Equal(t, "alert-status-indicator alert-status-indicator-unknown", page.GetRequiredAlert("cpu").StatusIndicatorClass)
	frame.Assert.AlertIndicatorsNotVisible()
}
