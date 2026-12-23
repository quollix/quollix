package tools

import (
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/quollix/common/assert"
	"github.com/stretchr/testify/mock"
)

func TestContainerInventoryListsContainersAndCachesPorts(t *testing.T) {
	dockerClient := new(DockerContainerListAPIMock)
	service := NewContainerInventoryService(dockerClient)
	dockerClient.EXPECT().ContainerList(mock.Anything, client.ContainerListOptions{}).Return(client.ContainerListResult{Items: []containertypes.Summary{
		{ID: "web-id", Names: []string{"/quollix_web_web"}, Labels: map[string]string{AppContainerPortLabel: "8080"}},
		{ID: "brand-id", Names: []string{"/" + BrandAppContainerName}},
		{ID: "postgres-id", Names: []string{"/" + OfficialDatabaseAppContainerName}},
		{ID: "invalid-id", Names: []string{"unrelated"}},
	}}, nil)
	defer mock.AssertExpectationsForObjects(t, dockerClient)

	containers, err := service.ListRunningContainers()
	assert.Nil(t, err)
	assert.Equal(t, []RunningAppContainer{
		{ID: "postgres-id", Name: OfficialDatabaseAppContainerName, Identity: ContainerIdentity{Maintainer: "quollix", App: "postgres", Service: "postgres"}},
		{ID: "brand-id", Name: BrandAppContainerName, Identity: ContainerIdentity{Maintainer: "quollix", App: "quollix", Service: "quollix"}},
		{ID: "web-id", Name: "quollix_web_web", Identity: ContainerIdentity{Maintainer: "quollix", App: "web", Service: "web"}, Port: "8080"},
	}, containers)
	port, found := service.LookupPort("quollix_web_web")
	assert.True(t, found)
	assert.Equal(t, "8080", port)
}

func TestContainerInventoryRefreshReplacesCachedPorts(t *testing.T) {
	dockerClient := new(DockerContainerListAPIMock)
	service := NewContainerInventoryService(dockerClient)
	dockerClient.EXPECT().ContainerList(mock.Anything, client.ContainerListOptions{}).Return(client.ContainerListResult{Items: []containertypes.Summary{{
		Names: []string{"quollix_web_web"}, Labels: map[string]string{AppContainerPortLabel: "8080"},
	}}}, nil).Once()
	dockerClient.EXPECT().ContainerList(mock.Anything, client.ContainerListOptions{}).Return(client.ContainerListResult{}, nil).Once()
	defer mock.AssertExpectationsForObjects(t, dockerClient)

	_, err := service.ListRunningContainers()
	assert.Nil(t, err)
	_, err = service.ListRunningContainers()
	assert.Nil(t, err)
	_, found := service.LookupPort("quollix_web_web")
	assert.False(t, found)
}
