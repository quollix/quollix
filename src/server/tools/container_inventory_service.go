package tools

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/moby/moby/client"
	u "github.com/quollix/common/utils"
)

const (
	AppContainerPortLabel = "quollix.port"
	containerListTimeout  = 10 * time.Second
)

type RunningAppContainer struct {
	ID       string
	Name     string
	Identity ContainerIdentity
	Port     string
}

type ContainerInventoryService interface {
	ListRunningContainers() ([]RunningAppContainer, error)
	LookupPort(containerName string) (string, bool)
}

type DockerContainerListAPI interface {
	ContainerList(context.Context, client.ContainerListOptions) (client.ContainerListResult, error)
}

type ContainerInventoryServiceImpl struct {
	DockerClient DockerContainerListAPI
	mutex        sync.RWMutex
	portsByName  map[string]string
}

func NewContainerInventoryService(dockerClient DockerContainerListAPI) *ContainerInventoryServiceImpl {
	return &ContainerInventoryServiceImpl{
		DockerClient: dockerClient,
		portsByName:  make(map[string]string),
	}
}

func (s *ContainerInventoryServiceImpl) ListRunningContainers() ([]RunningAppContainer, error) {
	requestContext, cancel := context.WithTimeout(context.Background(), containerListTimeout)
	defer cancel()
	result, err := s.DockerClient.ContainerList(requestContext, client.ContainerListOptions{})
	if err != nil {
		return nil, u.Logger.NewError(err.Error())
	}

	containers := make([]RunningAppContainer, 0, len(result.Items))
	portsByName := make(map[string]string)
	for _, container := range result.Items {
		for _, rawName := range container.Names {
			identity, valid := ParseContainerName(rawName)
			if !valid {
				continue
			}
			name := BuildContainerName(identity.Maintainer, identity.App, identity.Service)
			port := container.Labels[AppContainerPortLabel]
			if port != "" {
				portsByName[name] = port
			}
			containers = append(containers, RunningAppContainer{ID: container.ID, Name: name, Identity: *identity, Port: port})
			break
		}
	}
	sort.Slice(containers, func(i, j int) bool { return containers[i].Name < containers[j].Name })
	s.mutex.Lock()
	s.portsByName = portsByName
	s.mutex.Unlock()
	return containers, nil
}

func (s *ContainerInventoryServiceImpl) LookupPort(containerName string) (string, bool) {
	s.mutex.RLock()
	port, found := s.portsByName[containerName]
	s.mutex.RUnlock()
	return port, found
}
