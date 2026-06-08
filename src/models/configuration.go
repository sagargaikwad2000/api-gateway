package models

type Configuration struct {
	ApplicationConfig ApplicationConfig `mapstructure:"application" yaml:"application"`
	LogConfig         LogConfig         `mapstructure:"log" yaml:"log"`
}

type ApplicationConfig struct {
	Host string `mapstructure:"host" yaml:"host"`
	Port string `mapstructure:"port" yaml:"port"`
}

type LogConfig struct {
	Level string `mapstructure:"level" yaml:"level"`
}
