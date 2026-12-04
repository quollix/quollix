package tools

import (
	"testing"

	"github.com/quollix/common/assert"
)

func TestNewGlobalConfigFromEnv_RedirectHttpToHttpsDefaultsToTrue(t *testing.T) {
	t.Setenv(RedirectHttpToHttpsEnvVar, "")
	config := NewGlobalConfigFromEnv()
	assert.True(t, config.RedirectHttpToHttps)
}

func TestNewGlobalConfigFromEnv_RedirectHttpToHttpsCanBeDisabled(t *testing.T) {
	t.Setenv(RedirectHttpToHttpsEnvVar, "false")
	config := NewGlobalConfigFromEnv()
	assert.False(t, config.RedirectHttpToHttps)
}

func TestNewGlobalConfigFromEnv_RedirectHttpToHttpsOnlyDisablesOnExplicitFalse(t *testing.T) {
	t.Setenv(RedirectHttpToHttpsEnvVar, "FALSE")
	config := NewGlobalConfigFromEnv()
	assert.True(t, config.RedirectHttpToHttps)
}

func TestNewGlobalConfigFromEnv_AppForwardedProtoDefaultsToHttps(t *testing.T) {
	t.Setenv(AppForwardedProtoEnvVar, "")
	config := NewGlobalConfigFromEnv()
	assert.Equal(t, AppForwardedProtoHttps, config.AppForwardedProto)
}

func TestNewGlobalConfigFromEnv_AppForwardedProtoCanBeSetToHttp(t *testing.T) {
	t.Setenv(AppForwardedProtoEnvVar, AppForwardedProtoHttp)
	config := NewGlobalConfigFromEnv()
	assert.Equal(t, AppForwardedProtoHttp, config.AppForwardedProto)
}

func TestNewGlobalConfigFromEnv_AppForwardedProtoDefaultsToHttpsForUnknownValues(t *testing.T) {
	t.Setenv(AppForwardedProtoEnvVar, "ftp")
	config := NewGlobalConfigFromEnv()
	assert.Equal(t, AppForwardedProtoHttps, config.AppForwardedProto)
}

func TestNewGlobalConfigFromEnv_DevPostgresComposeFile(t *testing.T) {
	tests := []struct {
		name         string
		profile      string
		filename     string
		expectedFile string
	}{
		{name: "dev default", profile: DevProfile, expectedFile: "docker-compose.yml"},
		{name: "dev override", profile: DevProfile, filename: "docker-compose-18.yml", expectedFile: "docker-compose-18.yml"},
		{name: "ignored outside dev", filename: "docker-compose-18.yml", expectedFile: "docker-compose.yml"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("PROFILE", test.profile)
			t.Setenv(DevPostgresFilenameEnvVar, test.filename)
			config := NewGlobalConfigFromEnv()
			assert.Equal(t, test.expectedFile, config.OfficialDatabaseComposeFileName)
		})
	}
}
