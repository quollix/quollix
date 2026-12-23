package metrics

import (
	"testing"

	"server/tools"

	"github.com/quollix/common/assert"
	u "github.com/quollix/common/utils"
	"github.com/stretchr/testify/mock"
)

type concurrentMetricsCollectorTestObjects struct {
	Collector *ConcurrentMetricsCollectorImpl
	Service   *ContainerMetricsServiceMock
	Inventory *tools.ContainerInventoryServiceMock
}

func setupConcurrentMetricsCollectorTest() concurrentMetricsCollectorTestObjects {
	service := &ContainerMetricsServiceMock{}
	inventory := &tools.ContainerInventoryServiceMock{}
	return concurrentMetricsCollectorTestObjects{
		Collector: NewConcurrentMetricsCollector(inventory, service),
		Service:   service,
		Inventory: inventory,
	}
}

func TestConcurrentMetricsCollector_ExcludesFailedContainerSamples(t *testing.T) {
	objects := setupConcurrentMetricsCollectorTest()
	defer mock.AssertExpectationsForObjects(t, objects.Service, objects.Inventory)
	failed := tools.RunningAppContainer{ID: "failed"}
	healthy := tools.RunningAppContainer{ID: "healthy"}
	healthySample := ContainerMetricsSample{Service: "healthy", Usage: ResourceUsage{MemoryUsageBytes: 1024}}
	objects.Inventory.EXPECT().ListRunningContainers().Return([]tools.RunningAppContainer{failed, healthy}, nil)
	objects.Service.EXPECT().CollectContainer(failed).Return(nil, u.Logger.NewError("container disappeared"))
	objects.Service.EXPECT().CollectContainer(healthy).Return(&healthySample, nil)

	samples, err := objects.Collector.Collect()
	assert.Nil(t, err)
	assert.Equal(t, []ContainerMetricsSample{healthySample}, samples)
}

func TestConcurrentMetricsCollector_CollectsAllContainerSamples(t *testing.T) {
	objects := setupConcurrentMetricsCollectorTest()
	defer mock.AssertExpectationsForObjects(t, objects.Service, objects.Inventory)
	web := tools.RunningAppContainer{ID: "web"}
	database := tools.RunningAppContainer{ID: "database"}
	webSample := ContainerMetricsSample{Service: "web", Usage: ResourceUsage{MemoryUsageBytes: 1024}}
	databaseSample := ContainerMetricsSample{Service: "database", Usage: ResourceUsage{MemoryUsageBytes: 2048}}
	objects.Inventory.EXPECT().ListRunningContainers().Return([]tools.RunningAppContainer{web, database}, nil)
	objects.Service.EXPECT().CollectContainer(web).Return(&webSample, nil)
	objects.Service.EXPECT().CollectContainer(database).Return(&databaseSample, nil)

	samples, err := objects.Collector.Collect()
	assert.Nil(t, err)
	assert.Equal(t, []ContainerMetricsSample{webSample, databaseSample}, samples)
}
