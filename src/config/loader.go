package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
	"github.com/spf13/viper"
)

func Load(configPath string) (*models.Configuration, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil && !isConfigNotFound(err) {
			return nil, fmt.Errorf("read config file %q: %w", configPath, err)
		}
	}

	if err := v.BindEnv(constants.ApplicationHost, constants.EnvApplicationHost); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationHost, err)
	}
	if err := v.BindEnv(constants.ApplicationPort, constants.EnvApplicationPort); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationPort, err)
	}
	if err := v.BindEnv(constants.LogLevel, constants.EnvLogLevel); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvLogLevel, err)
	}

	cfg := &models.Configuration{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal configuration: %w", err)
	}

	applyEnvFallback(v, cfg)
	return cfg, nil
}

func applyEnvFallback(v *viper.Viper, cfg *models.Configuration) {
	cfg.ApplicationConfig.Host = valueOrEnv(v, constants.ApplicationHost, cfg.ApplicationConfig.Host)
	cfg.ApplicationConfig.Port = valueOrEnv(v, constants.ApplicationPort, cfg.ApplicationConfig.Port)
	cfg.LogConfig.Level = valueOrEnv(v, constants.LogLevel, cfg.LogConfig.Level)
}

func valueOrEnv(v *viper.Viper, key, yamlValue string) string {
	if yamlValue != "" {
		return yamlValue
	}
	return v.GetString(key)
}

func isConfigNotFound(err error) bool {
	if errors.As(err, &viper.ConfigFileNotFoundError{}) {
		return true
	}
	return os.IsNotExist(err)
}
