package system_config_migrations

import (
	"strings"

	"server/configs"

	u "github.com/quollix/common/utils"
)

func (s *SystemConfigMigrationsProviderImpl) removeLeadingDotFromBackupFolderPath() error {
	u.Logger.Info(systemConfigMigrationLogMessage, "step", 8, "action", "normalize backup folder path")

	backupFolderPath, err := s.ConfigsRepo.GetConfig(configs.ConfigKeys.BackupFolderPath)
	if err != nil {
		return err
	}

	normalizedPath := backupFolderPath
	for strings.HasPrefix(normalizedPath, "./") {
		normalizedPath = strings.TrimPrefix(normalizedPath, "./")
	}
	if normalizedPath == backupFolderPath {
		return nil
	}

	return s.ConfigsRepo.SetConfig(configs.ConfigKeys.BackupFolderPath, normalizedPath)
}
