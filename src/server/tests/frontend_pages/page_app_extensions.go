package frontend_pages

import (
	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
)

type AppExtensionsPage struct {
	Frame *FrameType
}

func (p *FramePages) OpenAppExtensionsPage(appName string) *AppExtensionsPage {
	p.Visit(api.Paths.FrontendAppsWithExtensions)
	selector := `tr[data-app-name="` + appName + `"] .configure-extensions`
	p.Frame.Browser.DoAndWaitDOMContentLoaded(func() {
		assert.Nil(p.Frame.T, p.Frame.Page.ClickElementWithin(selector, browserTimeout))
	})
	p.Frame.Assert.PagePath(api.Paths.FrontendAppExtensions)
	return &AppExtensionsPage{Frame: p.Frame}
}

func (p *AppExtensionsPage) Toggle(name string) {
	assert.Nil(p.Frame.T, p.Frame.Page.ClickElementWithin("#extension-"+name, browserTimeout))
}

func (p *AppExtensionsPage) Apply() {
	p.Frame.Browser.DoAndWaitDOMContentLoaded(func() {
		assert.Nil(p.Frame.T, p.Frame.Page.ClickElementWithin("#apply-extensions", browserTimeout))
	})
}

func (p *AppExtensionsPage) AssertEnabled(name string, enabled bool) {
	state := ":not(:checked)"
	if enabled {
		state = ":checked"
	}
	p.Frame.Assert.ElementPresent("#extension-" + name + state)
}
