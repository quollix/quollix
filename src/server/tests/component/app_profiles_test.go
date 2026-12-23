//go:build component

package component

import (
	"net/http"
	"testing"

	"server/apps_basic"

	"github.com/quollix/common/assert"
	u "github.com/quollix/common/utils"
)

func TestAppProfiles(t *testing.T) {
	admin := GetClientAndLogin(t)
	defer admin.Test.ResetTestState()

	app := installSampleAppWithEditorDomain(t, admin)
	assert.Equal(t, []string{"editor", "office"}, app.AvailableProfiles)
	assert.Equal(t, 0, len(app.EnabledProfiles))
	client := newAuthenticatedHTTPClient(t, admin)
	response, _ := getSampleAppResponse(t, client, editorRequestURL)
	assert.Equal(t, http.StatusBadGateway, response.StatusCode)

	err := admin.Apps.SetEnabledProfiles(app.AppId, []string{"unknown"})
	u.AssertDeepStackErrorFromRequest(t, err, apps_basic.UnknownProfileError)

	for _, profiles := range [][]string{{"editor"}, {"office"}, {"editor", "office"}} {
		assert.Nil(t, admin.Apps.SetEnabledProfiles(app.AppId, profiles))
		assert.Equal(t, profiles, GetInstalledSample(t, admin).EnabledProfiles)
		assertEditorAccessible(t, client)
	}

	assert.Nil(t, admin.Apps.SetEnabledProfiles(app.AppId, []string{}))
	response, _ = getSampleAppResponse(t, client, editorRequestURL)
	assert.Equal(t, http.StatusBadGateway, response.StatusCode)
	assert.Equal(t, 0, len(GetInstalledSample(t, admin).EnabledProfiles))
}
