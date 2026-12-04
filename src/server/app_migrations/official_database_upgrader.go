package app_migrations

import (
	"bytes"
	"path/filepath"

	"server/apps_basic"
	"server/tools"

	u "github.com/quollix/common/utils"
)

type OfficialDatabaseUpgrader interface {
	UpgradeIfNeeded() error
}

type OfficialDatabaseUpgraderImpl struct {
	Config            *tools.GlobalConfig
	AppRepository     apps_basic.AppRepository
	DatabaseConnector tools.DatabaseConnector
	DatabaseMigrator  AppDatabaseMigrator
	ComposeExtractor  ComposeDatabaseExtractor
	DockerService     tools.DockerService
	DirectoryProvider tools.DirectoryProvider
	OsWrapper         u.OsWrapper
}

func (o *OfficialDatabaseUpgraderImpl) UpgradeIfNeeded() error {
	if !o.Config.UseQuollixManagedDatabase {
		return nil
	}

	app, err := o.AppRepository.GetAppByName(u.OfficialDatabaseAppName)
	if err != nil {
		return err
	}
	newComposeFilePath := filepath.Join(o.DirectoryProvider.GetOfficialDatabaseDockerDir(), o.Config.OfficialDatabaseComposeFileName)
	newComposeContent, err := o.OsWrapper.ReadFile(newComposeFilePath)
	if err != nil {
		return u.Logger.NewError(err.Error(), "compose_file_path", newComposeFilePath)
	}
	postgres, exists, err := o.ComposeExtractor.ExtractPostgresService(newComposeContent)
	if err != nil {
		return err
	}
	if !exists {
		return u.Logger.NewError("official database compose file has no PostgreSQL service", "compose_file_path", newComposeFilePath)
	}
	if bytes.Equal(app.VersionContent, newComposeContent) {
		return nil
	}

	if err = o.DatabaseMigrator.ValidateForAppUpdate(app.VersionContent, newComposeContent); err != nil {
		return err
	}
	if err = o.DatabaseConnector.Disconnect(); err != nil {
		return err
	}
	if err = o.DatabaseMigrator.MigrateForAppUpdate(app.Maintainer, app.AppName, app.VersionContent, newComposeContent); err != nil {
		return err
	}
	if err = o.DockerService.StartAppContainer(app.Maintainer, app.AppName, newComposeFilePath); err != nil {
		return err
	}
	if err = o.DatabaseConnector.Connect(); err != nil {
		return err
	}

	app.VersionContent = newComposeContent
	_, app.VersionName, _ = u.SplitTag(postgres.ImageTag)
	return o.AppRepository.UpdateApp(app)
}
