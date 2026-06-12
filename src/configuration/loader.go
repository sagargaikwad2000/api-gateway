package configuration

import (
	"errors"
	"fmt"
	"os"

	"github.com/sagargaikwad2000/api-gateway/src/constants"
	"github.com/sagargaikwad2000/api-gateway/src/models"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// Load loads the configuration from a YAML file.
//
// Parameters:
//   - configPath: path to the YAML file
//
// Returns:
//   - configuration: configuration
//   - error: error if any
//
// Example:
//
//	result, err := Load("config.yaml")
//	if err != nil {
//		log.Fatalf("load configuration: %v", err)
//	}
//	return configuration, nil
func Load(configPath string) (*models.Configuration, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil && !isConfigNotFound(err) {
			return nil, fmt.Errorf("read config file %q: %w", configPath, err)
		}
	}

	appConfig, err := loadApplicationConfig(v)
	if err != nil {
		return nil, err
	}

	cfg := &models.Configuration{
		ApplicationConfig: *appConfig,
	}

	applyEnvFallback(v, cfg)
	return cfg, nil
}

// loadApplicationConfig loads the application configuration from a YAML file.
//
// Parameters:
//   - v: viper instance
//
// Returns:
//   - application configuration: application configuration
//   - error: error if any
//
// Example:
//
//	result, err := loadApplicationConfig(viper.New())
//	if err != nil {
//		log.Fatalf("load routes: %v", err)
//	}
//	return application configuration, nil
func loadApplicationConfig(v *viper.Viper) (*models.ApplicationConfig, error) {
	if err := v.BindEnv(constants.ApplicationHost, constants.EnvApplicationHost); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationHost, err)
	}
	if err := v.BindEnv(constants.ApplicationPort, constants.EnvApplicationPort); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationPort, err)
	}
	if err := v.BindEnv(constants.ApplicationProfilerHost, constants.EnvApplicationProfilerHost); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationProfilerHost, err)
	}
	if err := v.BindEnv(constants.ApplicationProfilerPort, constants.EnvApplicationProfilerPort); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvApplicationProfilerPort, err)
	}
	if err := v.BindEnv(constants.LogLevel, constants.EnvLogLevel); err != nil {
		return nil, fmt.Errorf(constants.ErrorBindEnv, constants.EnvLogLevel, err)
	}

	cfg := &models.ApplicationConfig{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal configuration: %w", err)
	}

	return cfg, nil

}

// applyEnvFallback applies environment variables to the configuration.
//
// Parameters:
//   - v: viper instance
//   - cfg: configuration
//
// Returns:
//   - none
//
// Example:
//
//	applyEnvFallback(viper.New(), &models.Configuration{})
func applyEnvFallback(v *viper.Viper, cfg *models.Configuration) {

	// app config
	cfg.ApplicationConfig.Host = valueOrEnv(v, constants.ApplicationHost, cfg.ApplicationConfig.Host)
	cfg.ApplicationConfig.Port = valueOrEnv(v, constants.ApplicationPort, cfg.ApplicationConfig.Port)
	cfg.LogConfig.Level = valueOrEnv(v, constants.LogLevel, cfg.LogConfig.Level)
}

// valueOrEnv gets the value from the environment variable or the YAML file.
//
// Parameters:
//   - v: viper instance
//   - key: key to get the value from
//   - yamlValue: value from the YAML file
//
// Returns:
//   - value: value from the environment variable or the YAML file
//
// Example:
//
//	result := valueOrEnv(viper.New(), "application.host", "localhost")
//	return result
func valueOrEnv(v *viper.Viper, key, yamlValue string) string {
	if yamlValue != "" {
		return yamlValue
	}
	return v.GetString(key)
}

// isConfigNotFound checks if the error is a configuration file not found error.
//
// Parameters:
//   - err: error
//
// Returns:
//   - bool: true if the error is a configuration file not found error, false otherwise
//
// Example:
//
//	result := isConfigNotFound(errors.New("config file not found"))
//	return result
func isConfigNotFound(err error) bool {
	if errors.As(err, &viper.ConfigFileNotFoundError{}) {
		return true
	}
	return os.IsNotExist(err)
}

// LoadRoutes loads routes from a YAML file.
//
// Parameters:
//   - configPath: path to the YAML file
//
// Returns:
//   - routes: list of routes
//   - error: error if any
//
// Example:
//
//	result, err := LoadRoutes("config.yaml")
//	if err != nil {
//		log.Fatalf("load routes: %v", err)
//	}
//	return routes, nil
func LoadRoutes(configPath string) (*models.Router, error) {

	var routes models.Router
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(content, &routes)
	if err != nil {
		return nil, err
	}
	return &routes, nil
}
