//go:build frontend

package frontend

import (
	"testing"

	"server/tests/component"
	"server/tests/frontend_pages"
	"server/tools"

	"github.com/quollix/common/assert"
)

func TestAppExtensions(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	_, err := component.InstallAndStartSample(t, frame.Client, tools.SampleAppVersion2Name)
	assert.Nil(t, err)

	page := frame.Pages.OpenAppExtensionsPage(tools.SampleApp)
	page.AssertEnabled("editor", false)
	page.AssertEnabled("office", false)

	page.Toggle("editor")
	page.Apply()
	page.AssertEnabled("editor", true)
	page.AssertEnabled("office", false)

	page.Toggle("editor")
	page.Apply()
	page.AssertEnabled("editor", false)
	page.AssertEnabled("office", false)
}
