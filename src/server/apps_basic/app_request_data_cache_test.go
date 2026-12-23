package apps_basic

import (
	"testing"

	"github.com/quollix/common/assert"
)

func TestAppRequestDataCacheTracksAppUpdatesAndDeletion(t *testing.T) {
	cache := NewAppRequestDataCache()
	cache.Replace([]AppRequestData{{AppId: 7, AppName: "sampleapp", Port: "3000"}})

	app, found := cache.Lookup("sampleapp")
	assert.True(t, found)
	assert.Equal(t, "3000", app.Port)

	cache.Update(AppRequestData{AppId: 7, AppName: "sampleapp", Port: "3001"})
	app, found = cache.Lookup("sampleapp")
	assert.True(t, found)
	assert.Equal(t, "3001", app.Port)

	cache.Update(AppRequestData{AppId: 7, AppName: "renamed-app", Port: "8080"})
	_, found = cache.Lookup("sampleapp")
	assert.False(t, found)
	app, found = cache.Lookup("renamed-app")
	assert.True(t, found)
	assert.Equal(t, "8080", app.Port)

	cache.Delete(7)
	_, found = cache.Lookup("renamed-app")
	assert.False(t, found)
}

func TestAppRequestDataCacheReusesOldIdWithoutRemovingRestoredApp(t *testing.T) {
	cache := NewAppRequestDataCache()
	cache.Replace([]AppRequestData{{AppId: 7, AppName: "sampleapp", Port: "3000"}})

	cache.Update(AppRequestData{AppId: 12, AppName: "sampleapp", Port: "8080"})
	assert.Equal(t, 1, len(cache.byName))
	assert.Equal(t, 1, len(cache.nameByAppId))

	app, found := cache.Lookup("sampleapp")
	assert.True(t, found)
	assert.Equal(t, "8080", app.Port)
	assert.Equal(t, 12, app.AppId)
}
