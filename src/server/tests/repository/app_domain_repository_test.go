//go:build integration

package repository

import (
	"testing"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
)

func TestAppDomainRepository_CRUD(t *testing.T) {
	InitDeps()
	appDomain := api.AppDomainDto{SourceDomain: "app-source.example.test", ContainerName: "quollix_persisted_app"}
	defer AppDomainRepo.DeleteAppDomain(appDomain.SourceDomain)

	assert.Nil(t, AppDomainRepo.AddAppDomain(appDomain))
	duplicateAppDomain := api.AppDomainDto{SourceDomain: appDomain.SourceDomain, ContainerName: "quollix_other_app"}
	assert.NotNil(t, AppDomainRepo.AddAppDomain(duplicateAppDomain))

	appDomains, err := AppDomainRepo.ListAppDomains()
	assert.Nil(t, err)
	assert.Equal(t, []api.AppDomainDto{appDomain}, appDomains)

	assert.Nil(t, AppDomainRepo.DeleteAppDomain(appDomain.SourceDomain))
	appDomains, err = AppDomainRepo.ListAppDomains()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(appDomains))
}
