package backups

import (
	"maps"

	"server/apps_basic"
	"server/backup_server"
	"server/tools"

	"github.com/quollix/common/quollix/api"
)

type RestoreFinalizer interface {
	FinalizeRestore(info *api.BackupInfo, snapshot *AppSnapshot) (*api.RestoredVersionInfo, error)
}

type RestoreFinalizerImpl struct {
	ResticService        backup_server.ResticService
	AppService           apps_basic.AppService
	DatabaseCacheService DatabaseCacheService
	AppRepo              apps_basic.AppRepository
	DatabaseConnector    tools.DatabaseConnector
	AppDetector          apps_basic.AppDetector
}

func (f *RestoreFinalizerImpl) FinalizeRestore(info *api.BackupInfo, snapshot *AppSnapshot) (*api.RestoredVersionInfo, error) {
	restoredVersionInfo := &api.RestoredVersionInfo{
		Maintainer:     info.Maintainer,
		AppName:        info.AppName,
		VersionName:    info.VersionName,
		VersionContent: snapshot.DockerComposeYamlContent,
	}

	app := apps_basic.NewRepoApp(
		info.Maintainer,
		info.AppName,
		info.VersionName,
		snapshot.Meta.AccessPolicy,
		snapshot.Meta.Port,
		snapshot.Meta.ClientId,
		snapshot.Meta.ClientSecret,
		snapshot.Meta.AppSecret,
		snapshot.Meta.VersionCreationTimestamp,
		snapshot.DockerComposeYamlContent,
		true,
		snapshot.Meta.AutomaticUpdatesEnabled,
		snapshot.Meta.AutomaticBackupsEnabled,
	)
	app.EnabledProfiles = snapshot.Meta.EnabledProfiles
	app.Secrets = maps.Clone(snapshot.Meta.Secrets)
	if app.Secrets == nil {
		app.Secrets = map[string]string{}
	}

	if f.AppDetector.IsOfficialDatabaseApp(app.AppName) {
		if err := f.DatabaseConnector.StartDatabaseAndConnect(); err != nil {
			return nil, err
		}
		if err := f.DatabaseCacheService.Reload(); err != nil {
			return nil, err
		}
		if err := f.AppService.UpsertAppInDatabase(app); err != nil {
			return nil, err
		}
		return restoredVersionInfo, nil
	}

	if err := f.AppService.UpsertAppInDatabase(app); err != nil {
		return nil, err
	}

	updatedApp, err := f.AppRepo.GetAppByName(info.AppName)
	if err != nil {
		return nil, err
	}

	if err = f.AppService.StartApp(updatedApp.AppId); err != nil {
		return nil, err
	}

	return restoredVersionInfo, nil
}
