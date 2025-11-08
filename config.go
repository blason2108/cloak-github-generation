// This is config.go
package main

import (
	"log"

	"github.com/spf13/viper"
)

// Config struct holds our GitHub token
type Config struct {
	GitHub struct {
		Token string `mapstructure:"token"`
	} `mapstructure:"github"`
}

// AppConfig will hold the loaded configuration
var AppConfig Config

// LoadConfig reads configuration from file
func LoadConfig() {
	viper.AddConfigPath(".")      // Look in the current directory
	viper.SetConfigName("config") // Name of config file (without extension)
	viper.SetConfigType("yaml")   // Type of config file

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	if err := viper.Unmarshal(&AppConfig); err != nil {
		log.Fatalf("Unable to decode config into struct: %s", err)
	}

	if AppConfig.GitHub.Token == "" {
		log.Fatal("GitHub token is not set in config.yaml. Please add it.")
	}
}
