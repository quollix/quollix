package main

import (
	"os"
	"runtime/debug"

	"server/apps_basic"
	"server/di"

	u "github.com/quollix/common/utils"
)

func main() {
	runMain(func() error {
		deps, err := di.WireDependencies()
		if err != nil {
			return err
		}
		u.Logger = deps.Logger
		if err := prepareServer(deps); err != nil {
			return err
		}
		if err := deps.HandlerRegisterer.RegisterApplicationHandlers(); err != nil {
			return err
		}
		return runServer(deps)
	})
}

func runMain(run func() error) {
	defer func() {
		if recoveredValue := recover(); recoveredValue != nil {
			u.Logger.Error("application panicked", "panic_cause", recoveredValue, "stack", string(debug.Stack()))
			os.Exit(1)
		}
	}()
	if err := run(); err != nil {
		u.Logger.Error(err, "error", "application failed to start")
		os.Exit(1)
	}
}

func prepareServer(deps *di.Dependencies) error {
	if err := deps.CliToolInstallationVerifier.Verify(); err != nil {
		return err
	}
	if err := deps.DirectoryProvider.InitializeDirectories(); err != nil {
		return err
	}
	if err := deps.DatabaseConnector.StartDatabaseAndConnect(); err != nil {
		return err
	}
	if err := deps.RedirectService.Initialize(); err != nil {
		return err
	}
	if err := deps.AppDomainService.Initialize(); err != nil {
		return err
	}
	if err := deps.AppStoreClientLean.InitializeOnStartup(); err != nil {
		return err
	}
	if err := deps.SystemConfigMigrator.Run(); err != nil {
		return err
	}
	if err := deps.OfficialDatabaseUpgrader.UpgradeIfNeeded(); err != nil {
		return err
	}
	if err := deps.AppRegistry.Initialize(); err != nil {
		return err
	}
	if deps.Config.CreateDatabaseSnapshotOnStartup {
		if err := deps.DatabaseSnapshotRepository.CreateDatabaseSnapshot(); err != nil {
			return err
		}
	}
	if err := deps.AcmeClient.LoadAcmeAccountClient(); err != nil {
		return err
	}
	if err := deps.ResticDockerImageService.UpdateResticDockerImage(); err != nil {
		u.Logger.Error(err)
	}
	return nil
}

func runServer(deps *di.Dependencies) error {
	if err := deps.FrontendEngine.Reload(); err != nil {
		return err
	}
	defer deps.ContainerLogMonitor.StopMonitoring()
	defer deps.ContainerMetricsMonitor.StopMonitoring()
	defer deps.VolumeMetricsMonitor.StopMonitoring()
	deps.AppManager.EnsureNetworksForAppsThatShouldBeRunning()
	if _, err := deps.ContainerInventoryService.ListRunningContainers(); err != nil {
		u.Logger.Error(err)
	}
	if err := startMonitoringWhenGrafanaAppIsRunning(deps); err != nil {
		return err
	}
	if err := deps.OidcService.InitializeOidcService(); err != nil {
		return err
	}
	deps.MaintenanceAgent.StartMaintenanceAgentDaemon()
	if deps.Config.ShouldRunAlertAgent {
		deps.AlertAgent.StartAlertAgentDaemon()
	} else {
		u.Logger.Warn("alert agent is not started because it is disabled by the current profile")
	}
	deps.BlogAgent.StartBlogAgentDaemon()
	if err := deps.TimezoneProvider.InitializeIanaTimezones(); err != nil {
		return err
	}

	servers, err := deps.ServerListener.OpenPortsAndListen()
	if err != nil {
		return err
	}

	deps.ShutdownHandler.WaitAndShutdown(servers)
	return nil
}

func startMonitoringWhenGrafanaAppIsRunning(deps *di.Dependencies) error {
	apps, err := deps.Repos.AppsRepo.ListApps()
	if err != nil {
		return err
	}
	for _, app := range apps {
		if !apps_basic.IsOfficialGrafanaApp(&app) || !app.ShouldBeRunning {
			continue
		}

		deps.ContainerLogMonitor.StartMonitoring()
		deps.ContainerMetricsMonitor.StartMonitoring()
		deps.VolumeMetricsMonitor.StartMonitoring()
		break
	}
	return nil
}
