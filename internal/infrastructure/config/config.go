package config

import (
    "fmt"
    "strings"

    "github.com/spf13/viper"
)

type Config struct {
    ServerAddress string `mapstructure:"server_address"`
    DatabaseURL   string `mapstructure:"database_url"`
    LogLevel      string `mapstructure:"log_level"`
}

func Load() (Config, error) {
    var cfg Config

    v := viper.New()
    v.SetConfigName("config")
    v.SetConfigType("yaml")
    v.AddConfigPath("./configs")

    v.SetEnvPrefix("APP")
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    v.AutomaticEnv()

    v.SetDefault("server_address", ":8000")
    v.SetDefault("log_level", "info")

    _ = v.ReadInConfig()

    if err := v.Unmarshal(&cfg); err != nil {
        return Config{}, fmt.Errorf("unmarshal config: %w", err)
    }

    if cfg.DatabaseURL == "" {
        if value := v.GetString("DATABASE_URL"); value != "" {
            cfg.DatabaseURL = value
        }
    }

    return cfg, nil
}
