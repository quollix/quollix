package apps_basic

import (
	"testing"

	"server/tools"

	"github.com/quollix/common/assert"
	api "github.com/quollix/common/quollix/api"
)

type appRegistryTestDependencies struct {
	appRepo *AppRepositoryMock
	cache   *AppRequestDataCacheMock
	service *AppRegistryImpl
}

func newAppRegistryTestDependencies(t *testing.T) *appRegistryTestDependencies {
	appRepo := NewAppRepositoryMock(t)
	cache := NewAppRequestDataCacheMock(t)
	return &appRegistryTestDependencies{
		appRepo: appRepo,
		cache:   cache,
		service: NewAppRegistry(appRepo, cache),
	}
}

func getSampleAppRequestDataForCache() AppRequestData {
	return AppRequestData{
		AppId:        7,
		Maintainer:   "quollix",
		AppName:      tools.SampleApp,
		AccessPolicy: api.Policies.PublicAccessPolicy,
		Port:         "80",
	}
}

func getSampleAppWithId() *RepoApp {
	app := GetSampleApp()
	app.AppId = 7
	return app
}

func TestAppRegistry_InitializeLoadsCacheFromRepository(t *testing.T) {
	deps := newAppRegistryTestDependencies(t)
	deps.appRepo.EXPECT().ListApps().Return([]RepoApp{*getSampleAppWithId()}, nil)
	deps.cache.EXPECT().Replace([]AppRequestData{getSampleAppRequestDataForCache()})

	assert.Nil(t, deps.service.Initialize())
}

func TestAppRegistry_LookupUsesCache(t *testing.T) {
	deps := newAppRegistryTestDependencies(t)
	deps.cache.EXPECT().Lookup(getSampleAppRequestData().AppName).Return(getSampleAppRequestData(), true)

	actual, found := deps.service.Lookup(getSampleAppRequestData().AppName)

	assert.True(t, found)
	assert.Equal(t, getSampleAppRequestData(), actual)
}

func TestAppRegistry_CreateAppUpdatesCache(t *testing.T) {
	deps := newAppRegistryTestDependencies(t)
	app := getSampleAppWithId()
	deps.appRepo.EXPECT().CreateApp(app).Return(7, nil)
	deps.cache.EXPECT().Update(getSampleAppRequestDataForCache())

	appId, err := deps.service.CreateApp(app)

	assert.Nil(t, err)
	assert.Equal(t, 7, appId)
}

func TestAppRegistry_UpdateAppUpdatesCache(t *testing.T) {
	deps := newAppRegistryTestDependencies(t)
	app := getSampleAppWithId()
	deps.appRepo.EXPECT().UpdateApp(app).Return(nil)
	deps.cache.EXPECT().Update(getSampleAppRequestDataForCache())

	assert.Nil(t, deps.service.UpdateApp(app))
}

func TestAppRegistry_DeleteAppRemovesFromCache(t *testing.T) {
	deps := newAppRegistryTestDependencies(t)
	deps.appRepo.EXPECT().DeleteApp(7).Return(nil)
	deps.cache.EXPECT().Delete(7)

	assert.Nil(t, deps.service.DeleteApp(7))
}
