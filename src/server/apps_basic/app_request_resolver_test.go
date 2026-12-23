package apps_basic

import (
	"net/http"
	"net/http/httptest"
	"server/configs"
	"testing"

	"github.com/quollix/common/assert"
)

type appRequestResolverTestDependencies struct {
	configsService   *configs.ConfigsServiceMock
	appRegistry      *AppRegistryMock
	appRequestParser *AppRequestParserMock
	resolver         *AppRequestResolverImpl
	request          *http.Request
}

func newAppRequestResolverTestDependencies(t *testing.T, rawURL string) *appRequestResolverTestDependencies {
	configsService := configs.NewConfigsServiceMock(t)
	appRegistry := NewAppRegistryMock(t)
	appRequestParser := NewAppRequestParserMock(t)
	return &appRequestResolverTestDependencies{
		configsService:   configsService,
		appRegistry:      appRegistry,
		appRequestParser: appRequestParser,
		resolver: &AppRequestResolverImpl{
			ConfigsService:   configsService,
			AppRegistry:      appRegistry,
			AppRequestParser: appRequestParser,
		},
		request: httptest.NewRequest(http.MethodGet, rawURL, nil),
	}
}

func TestAppRequestResolver_ResolveAppRequestReturnsKnownApp(t *testing.T) {
	deps := newAppRequestResolverTestDependencies(t, "https://sample-app.example.com/docs/view")
	deps.configsService.EXPECT().GetBaseDomain().Return("example.com", nil)
	deps.appRequestParser.EXPECT().GetAppNameFromRequestHost("sample-app.example.com", "example.com").Return("sample-app", nil)
	app := getSampleAppRequestData()
	deps.appRegistry.EXPECT().Lookup("sample-app").Return(app, true)

	resolvedAppRequest, err := deps.resolver.ResolveAppRequest(deps.request, "")

	assert.Nil(t, err)
	assert.Equal(t, "example.com", resolvedAppRequest.BaseDomain)
	assert.Equal(t, "sample-app", resolvedAppRequest.App.AppName)
	assert.Equal(t, true, resolvedAppRequest.AppExists)
	assert.Equal(t, getSampleAppRequestData(), resolvedAppRequest.App)
}

func TestAppRequestResolver_ResolveAppRequestReturnsUnknownApp(t *testing.T) {
	deps := newAppRequestResolverTestDependencies(t, "https://unknown-app.example.com/docs/view")
	deps.configsService.EXPECT().GetBaseDomain().Return("example.com", nil)
	deps.appRequestParser.EXPECT().GetAppNameFromRequestHost("unknown-app.example.com", "example.com").Return("unknown-app", nil)
	deps.appRegistry.EXPECT().Lookup("unknown-app").Return(&AppRequestData{}, false)

	resolvedAppRequest, err := deps.resolver.ResolveAppRequest(deps.request, "")

	assert.Nil(t, err)
	assert.Equal(t, "example.com", resolvedAppRequest.BaseDomain)
	assert.Equal(t, false, resolvedAppRequest.AppExists)
	assert.Equal(t, &AppRequestData{}, resolvedAppRequest.App)
}
