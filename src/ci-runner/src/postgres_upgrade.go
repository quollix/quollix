package src

import (
	"os/exec"
	"strings"

	"github.com/quollix/common/quollix/api_client"
	u "github.com/quollix/common/utils"
)

const (
	officialPostgres17ComposeFile = "docker-compose-17.yml"
	officialPostgres18ComposeFile = "docker-compose-18.yml"
	officialPostgresImage17       = "postgres:17.5"
	officialPostgresImage18       = "postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"
	officialPostgresVersion17     = "17.5"
	officialPostgresVersion18     = "18.7"
	officialPostgresUpgradeGroup  = "samplegroup"
	devPostgresFilenameEnvVar     = "DEV_POSTGRES_FILENAME"
)

func TestOfficialDatabaseUpgrade() {
	Tr.Log.TaskDescription("Testing official PostgreSQL major-version upgrade")
	if err := testOfficialDatabaseUpgrade(); err != nil {
		Tr.Log.Error("Official PostgreSQL upgrade test failed: %v", err)
		Tr.ExitWithError()
	}
}

func testOfficialDatabaseUpgrade() error {
	Tr.Cleanup()
	defer Tr.Cleanup()

	DeployLocalContainer(false, containerEnv(true, false, devPostgresFilenameEnvVar+"="+officialPostgres17ComposeFile))
	if err := assertOfficialPostgresImage(officialPostgresImage17); err != nil {
		return err
	}

	client := api_client.NewQuollixClient()
	if err := client.Auth.SignIn(defaultAdminName, defaultAdminPassword); err != nil {
		return err
	}
	if err := assertOfficialPostgresAppVersion(client, officialPostgresVersion17); err != nil {
		return err
	}
	_, err := client.Groups.CreateGroup(officialPostgresUpgradeGroup)
	if err != nil {
		return err
	}
	if err = assertOfficialPostgresUpgradeGroup(client); err != nil {
		return err
	}

	DeployLocalContainer(true, containerEnv(true, false, devPostgresFilenameEnvVar+"="+officialPostgres18ComposeFile))
	if err = assertOfficialPostgresImage(officialPostgresImage18); err != nil {
		return err
	}
	if err = assertOfficialPostgresAppVersion(client, officialPostgresVersion18); err != nil {
		return err
	}
	return assertOfficialPostgresUpgradeGroup(client)
}

func assertOfficialPostgresUpgradeGroup(client *api_client.QuollixClient) error {
	groups, err := client.Groups.ListAllGroups()
	if err != nil {
		return err
	}
	if len(groups) != 1 || groups[0].Name != officialPostgresUpgradeGroup {
		return u.Logger.NewError("unexpected groups after official PostgreSQL upgrade", "expected", officialPostgresUpgradeGroup, "groups", groups)
	}
	return nil
}

func assertOfficialPostgresImage(expectedImage string) error {
	output, err := exec.Command("docker", "inspect", "--format", "{{.Config.Image}}", OfficialDatabaseContainerName).CombinedOutput() // #nosec G204: tests inspect a fixed container name
	if err != nil {
		return u.Logger.NewError(err.Error(), "output", strings.TrimSpace(string(output)))
	}
	if strings.TrimSpace(string(output)) != expectedImage {
		return u.Logger.NewError("unexpected official PostgreSQL image", "expected", expectedImage, "actual", strings.TrimSpace(string(output)))
	}
	return nil
}

func assertOfficialPostgresAppVersion(client *api_client.QuollixClient, expectedVersion string) error {
	apps, err := client.Apps.ListInstalledForAdmin()
	if err != nil {
		return err
	}
	if len(apps) != 1 {
		return u.Logger.NewError("unexpected number of installed apps during official PostgreSQL upgrade", "expected", 1, "actual", len(apps))
	}
	actualVersion := apps[0].VersionName
	if actualVersion != expectedVersion {
		return u.Logger.NewError("unexpected official PostgreSQL app version", "expected", expectedVersion, "actual", actualVersion)
	}
	return nil
}
