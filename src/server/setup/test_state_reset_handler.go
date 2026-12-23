package setup

import (
	"net/http"
	"os"
	"os/exec"
	"sync"

	"server/alerts"
	"server/app_store"
	"server/apps_basic"
	"server/backups"
	"server/configs"
	"server/tools"

	u "github.com/quollix/common/utils"
)

var (
	testContainersToRemove = []string{
		tools.SampleAppContainerName,
		tools.SampleAppEditorContainerName,
		tools.SamplePostgresAppContainerName,
		tools.SampleRabbitMQAppContainerName,
		"quollix_grafana_grafana",
		"quollix_grafana_victorialogs",
		"quollix_grafana_victoriametrics",
	}
	testVolumesToRemove = []string{
		tools.SampleAppDockerVolume,
		tools.SamplePostgresAppDockerVolume,
		tools.SampleRabbitMQAppDockerVolume,
		"quollix_grafana_victorialogs",
		"quollix_grafana_victoriametrics",
	}
)

type TestStateResetHandler struct {
	DevelopmentStateRepository *alerts.DevelopmentStateRepository
	ContainerMetricsMonitor    apps_basic.ContainerMetricsMonitor
	VolumeMetricsMonitor       apps_basic.VolumeMetricsMonitor
	ContainerLogMonitor        apps_basic.ContainerLogMonitor
	DirectoryProvider          tools.DirectoryProvider
	DatabaseSnapshotRepository u.DatabaseSnapshotRepository
	ConfigsService             configs.ConfigsService
	DatabaseCacheService       backups.DatabaseCacheService
	MaintainerRepository       *app_store.MaintainerRepositoryImpl
}

func (d *TestStateResetHandler) ResetTestStateHandler(w http.ResponseWriter, r *http.Request) {
	if err := d.resetTestState(); err != nil {
		u.WriteResponseError(w, nil, err)
	}
}

func (d *TestStateResetHandler) resetTestState() error {
	d.DevelopmentStateRepository.Reset()
	d.ContainerMetricsMonitor.StopMonitoring()
	d.VolumeMetricsMonitor.StopMonitoring()
	d.ContainerLogMonitor.StopMonitoring()

	var waitGroup sync.WaitGroup
	waitGroup.Go(func() {
		err := runDockerCmd(d.DirectoryProvider.GetDockerDir(), "exec", tools.TestSshServerHost, "rm", "-rf", tools.TestSshServerBackupsDirectory, "/config/backups", "/config/backups1", "/config/backups2")
		if err != nil {
			u.Logger.Error(err.Error())
		}
	})

	waitGroup.Go(func() {
		err := runDockerCmd(".", append([]string{"rm", "-f"}, testContainersToRemove...)...)
		if err != nil {
			u.Logger.Error(err.Error())
		}
		err = runDockerCmd(".", append([]string{"volume", "rm", "-f"}, testVolumesToRemove...)...)
		if err != nil {
			u.Logger.Error(err.Error())
		}
	})

	defer d.ConfigsService.ResetBaseDomainCacheToLocalhost()
	defer waitGroup.Wait()
	if err := d.DatabaseSnapshotRepository.ResetDatabaseToSnapshot(); err != nil {
		return u.Logger.NewError(err.Error())
	}
	return d.DatabaseCacheService.Reload()
}

func runDockerCmd(dir string, args ...string) error {
	cmd := exec.Command("docker", args...) // #nosec G204: setup cleanup intentionally invokes the trusted docker CLI with structured args
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return u.Logger.NewError(err.Error(), "command", "docker", "args", args, "dir", dir)
	}
	return nil
}
