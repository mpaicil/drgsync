package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	XboxPath  string `yml:"xbox_path"`
	SteamPath string `yml:"steam_path"`
}

func loadConfig() Config {
	configDir, err := os.UserConfigDir()
	if err != nil {
		sendNotification(fmt.Sprintf("Error al obtener el directorio de configuración: %v", err))
		return Config{}
	}

	configPath := filepath.Join(configDir, "sync_app") // Creamos una carpeta para nuestra app
	os.MkdirAll(configPath, 0755)                      // Nos aseguramos de que la carpeta exista

	viper.AddConfigPath(configPath)
	viper.SetConfigName("config")
	viper.SetConfigType("yml")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			sendNotification("Archivo de configuración no encontrado, se creará uno nuevo.")
			return Config{}
		}
		sendNotification(fmt.Sprintf("Error al leer el archivo de configuración: %v", err))
		return Config{}
	}

	return Config{
		XboxPath:  viper.GetString("xbox_path"),
		SteamPath: viper.GetString("steam_path"),
	}
}

func saveConfig(config Config) {
	viper.Set("xbox_path", config.XboxPath)
	viper.Set("steam_path", config.SteamPath)

	configDir, _ := os.UserConfigDir()
	configPath := filepath.Join(configDir, "sync_app")
	viper.SafeWriteConfigAs(filepath.Join(configPath, "config.yml"))
}
