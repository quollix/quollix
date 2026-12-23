package apps_basic

import (
	"testing"

	"github.com/quollix/common/assert"
)

func TestAppService_SetEnabledProfilesSkipsUpdateAndRestartWhenUnchanged(t *testing.T) {
	service := AppServiceImpl{
		AppRegistry: NewAppRegistryMock(t),
		AppRepo:     NewAppRepositoryMock(t),
	}
	app := &RepoApp{
		ShouldBeRunning: true,
		VersionContent:  []byte("services: {sample: {profiles: [editor, office]}}"),
		EnabledProfiles: []string{"editor", "office"},
	}

	assert.Nil(t, service.SetEnabledProfiles(app, []string{"office", "editor", "editor"}))
	app.EnabledProfiles = nil
	assert.Nil(t, service.SetEnabledProfiles(app, []string{}))
}
