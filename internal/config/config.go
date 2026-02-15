package config

import (
	"log/slog"
	"os"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const configPath = "config/config.env"

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

type ServerConfig struct {
	RestAPI RestAPIConfig
}

type RestAPIConfig struct {
	Host string `env:"REST_API_HOST"`
	Port int    `env:"REST_API_PORT"`
}

type DatabaseConfig struct {
	Host     string `env:"DB_HOST"`
	Port     int    `env:"DB_PORT"`
	User     string `env:"DB_USER"`
	Password string `env:"DB_PASSWORD"`
	DBName   string `env:"DB_NAME"`
	SSLMode  string `env:"DB_SSL_MODE"`
	Timezone string `env:"DB_TIMEZONE"`
}

var instance *Config
var once sync.Once

func Get() *Config {
	once.Do(func() {
		// Здесь можно инициализировать конфигурацию из файла или переменных окружения
		err := godotenv.Load(configPath)
		if err != nil {
			slog.Warn("No .env file found, relying on environment variables")
		}
		instance = &Config{}
		readErr := cleanenv.ReadEnv(instance)
		if readErr != nil {
			description, descrErr := cleanenv.GetDescription(instance, nil)
			if descrErr != nil {
				panic(descrErr)
			}
			slog.Info(description)
			slog.Error(
				"failed to read config",
				slog.String("err", readErr.Error()),
				slog.String("path", configPath),
			)
			os.Exit(1)
		}
	})
	return instance
}
