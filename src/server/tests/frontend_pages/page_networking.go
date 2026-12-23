package frontend_pages

import (
	"github.com/quollix/common/assert"
	"github.com/quollix/common/utils"
)

type RedirectsPage struct{ Frame *FrameType }

func (p *RedirectsPage) Add(source, target string) *RedirectsPage {
	p.Frame.Controls.SetInputValue("#redirect-source-domain", source)
	p.Frame.Controls.SetInputValue("#redirect-target-domain", target)
	p.Frame.Controls.GetRequiredElement("#redirect-add-button").MustClick()
	p.Frame.Assert.SnackbarVisibleWithTextEventually("Redirect added.")
	p.AssertPresent(source, target)
	return p
}

func (p *RedirectsPage) AssertPresent(source, target string) *RedirectsPage {
	err := utils.Eventually(func() error {
		rows := p.Frame.Page.MustElements(".redirect-row")
		for _, row := range rows {
			value, err := row.Attribute("data-source-domain")
			if err != nil {
				return err
			}
			if value != nil && *value == source {
				return nil
			}
		}
		return utils.Logger.NewError("redirect row not found", "source_domain", source, "target_domain", target)
	})
	assert.Nil(p.Frame.T, err)
	return p
}

func (p *RedirectsPage) Delete(source string) *RedirectsPage {
	row := p.Frame.Page.MustElement(`.redirect-row[data-source-domain="` + source + `"]`)
	button, err := row.Element(".redirect-delete-button")
	assert.Nil(p.Frame.T, err)
	button.MustClick()
	p.Frame.Browser.ConfirmDialog()
	p.Frame.Assert.SnackbarVisibleWithTextEventually("Redirect deleted.")
	p.Frame.Assert.ElementNotPresent(`.redirect-row[data-source-domain="` + source + `"]`)
	return p
}

type AppDomainsPage struct{ Frame *FrameType }

func (p *AppDomainsPage) Add(source, containerName string) *AppDomainsPage {
	p.Frame.Controls.SetInputValue("#app-domain-source-domain", source)
	err := utils.Eventually(func() error {
		options := p.Frame.Page.MustElements("#app-domain-container-name option")
		for _, option := range options {
			value, err := option.Attribute("value")
			if err != nil {
				return err
			}
			if value != nil && *value == containerName {
				return nil
			}
		}
		return utils.Logger.NewError("container option not found", "container_name", containerName)
	})
	assert.Nil(p.Frame.T, err)
	p.Frame.Page.MustElement("#app-domain-container-name").MustSelect(containerName)
	p.Frame.Controls.GetRequiredElement("#app-domain-add-button").MustClick()
	p.Frame.Assert.SnackbarVisibleWithTextEventually("App domain added.")
	p.AssertPresent(source)
	return p
}

func (p *AppDomainsPage) AssertPresent(source string) *AppDomainsPage {
	err := utils.Eventually(func() error {
		rows := p.Frame.Page.MustElements(".app-domain-row")
		for _, row := range rows {
			value, err := row.Attribute("data-source-domain")
			if err != nil {
				return err
			}
			if value != nil && *value == source {
				return nil
			}
		}
		return utils.Logger.NewError("app domain row not found", "source_domain", source)
	})
	assert.Nil(p.Frame.T, err)
	return p
}

func (p *AppDomainsPage) Delete(source string) *AppDomainsPage {
	row := p.Frame.Page.MustElement(`.app-domain-row[data-source-domain="` + source + `"]`)
	button, err := row.Element(".app-domain-delete-button")
	assert.Nil(p.Frame.T, err)
	button.MustClick()
	p.Frame.Browser.ConfirmDialog()
	p.Frame.Assert.SnackbarVisibleWithTextEventually("App domain deleted.")
	p.Frame.Assert.ElementNotPresent(`.app-domain-row[data-source-domain="` + source + `"]`)
	return p
}
