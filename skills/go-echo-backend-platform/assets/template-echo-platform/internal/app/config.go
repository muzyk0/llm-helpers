package app

import sharedconfig "example.com/yourorg/yourservice/internal/shared/config"

type Config = sharedconfig.Config
type ServiceConfig = sharedconfig.ServiceConfig
type HTTPConfig = sharedconfig.HTTPConfig
type LogConfig = sharedconfig.LogConfig
type AuthConfig = sharedconfig.AuthConfig
type PostgresConfig = sharedconfig.PostgresConfig
type RedisConfig = sharedconfig.RedisConfig

func LoadConfig() (Config, error) {
	return sharedconfig.Load()
}
