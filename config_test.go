package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sync_app_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	viper.AddConfigPath(tempDir)
	viper.SetConfigName("config")
	viper.SetConfigType("yml")

	t.Run("Config file loaded successfully", func(t *testing.T) {
		configContent := []byte(`
xbox_path: "test_xbox_path"
steam_path: "test_steam_path"
`)
		configPath := filepath.Join(tempDir, "config.yml")
		err := os.WriteFile(configPath, configContent, 0644)
		assert.NoError(t, err)

		config := loadConfig()

		expectedConfig := Config{
			XboxPath:  "test_xbox_path",
			SteamPath: "test_steam_path",
		}
		assert.Equal(t, expectedConfig, config)
	})
}
