//go:build frontend

package frontend

import (
	"testing"

	"server/tests/component"
	"server/tests/frontend_pages"
	"server/tools"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
)

func TestRedirectsPageCanAddAndDeleteRedirects(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()

	page := frame.Pages.OpenRedirectsPage()
	page.Add("old.example.org", "new.example.org")

	redirects, err := frame.Client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, []api.RedirectDto{{SourceDomain: "old.example.org", TargetDomain: "new.example.org"}}, redirects)

	page.Delete("old.example.org")
	redirects, err = frame.Client.Redirects.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(redirects))
}

func TestAppDomainsPageCanAddAndDeleteAppDomains(t *testing.T) {
	frame := frontend_pages.Setup(t)
	defer frame.Client.Test.ResetTestState()
	app, err := component.InstallSample(t, frame.Client, "2.0")
	assert.Nil(t, err)

	page := frame.Pages.OpenAppDomainsPage()
	containerName := tools.BuildContainerName(tools.SampleMaintainer, app.AppName, app.AppName)
	page.Add("learning.example.org", containerName)

	appDomains, err := frame.Client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, []api.AppDomainDto{{SourceDomain: "learning.example.org", ContainerName: containerName}}, appDomains)

	page.Delete("learning.example.org")
	appDomains, err = frame.Client.AppDomains.List()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appDomains))
}
