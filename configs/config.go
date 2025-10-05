package configs

import (
	"github.com/spf13/viper"
)

type Config struct {
	WeatherAPIKey string `mapstructure:"WEATHER_API_KEY"`
	ServerPort    string `mapstructure:"SERVER_PORT"`
}

func LoadConfig(path string) (*Config, error) {
	var config Config
	viper.AutomaticEnv()
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	_ = viper.ReadInConfig()
	viper.BindEnv("WEATHER_API_KEY")
	viper.BindEnv("SERVER_PORT")
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}
	return &config, nil
}
