package config

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	App    AppConfig
	DB     DBConfig
	JWT    JWTConfig
	Kafka  KafkaConfig
	Logger LoggerConfig
}

type AppConfig struct {
	Env  string
	Host string
	Port string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type JWTConfig struct {
	Secret    string
	ExpiresIn int
	RefreshIn int
}

type KafkaConfig struct {
	Enabled        bool
	BootstrapURL   string
	GroupID        string
	AutoOffsetReset string
}

type LoggerConfig struct {
	Format string
	Level  string
}

func New(envFile string) *Config {
	_ = godotenv.Load(envFile)

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	return &Config{
		App: AppConfig{
			Env:  viper.GetString("APP_ENV"),
			Host: viper.GetString("APP_HOST"),
			Port: viper.GetString("APP_PORT"),
		},
		DB: DBConfig{
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetString("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			Name:     viper.GetString("DB_NAME"),
			SSLMode:  viper.GetString("DB_SSL_MODE"),
		},
		JWT: JWTConfig{
			Secret:    viper.GetString("JWT_SECRET"),
			ExpiresIn:  viper.GetInt("JWT_EXPIRES_IN"),
			RefreshIn:  viper.GetInt("JWT_REFRESH_IN"),
		},
		Kafka: KafkaConfig{
			Enabled:        viper.GetBool("KAFKA_ENABLED"),
			BootstrapURL:   viper.GetString("KAFKA_BOOTSTRAP_SERVERS"),
			GroupID:        viper.GetString("KAFKA_GROUP_ID"),
			AutoOffsetReset: viper.GetString("KAFKA_AUTO_OFFSET_RESET"),
		},
		Logger: LoggerConfig{
			Format: viper.GetString("LOG_FORMAT"),
			Level:  viper.GetString("LOG_LEVEL"),
		},
	}
}

func (c *DBConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode,
	)
}

func (c *AppConfig) GetServerAddress() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func NewLogger(cfg LoggerConfig) *logrus.Logger {
	log := logrus.New()

	if cfg.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		log.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}

	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	return log
}