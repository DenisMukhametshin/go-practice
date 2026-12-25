package config

import (
	"errors"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	DB   PostgresConfig
}

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

func (pc PostgresConfig) GenerateURI() *url.URL {
	userPassword := url.UserPassword(pc.User, pc.Password)

	return &url.URL{
		Scheme: "postgres",
		User:   userPassword,
		Host:   pc.Host + ":" + pc.Port,
		Path:   "/" + pc.DBName,
	}
}

// conn, err := pgx.Connect(context.Background(), "postgres://username:password@localhost:5432/mydb")

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if len(value) != 0 {
		return value
	}
	return defaultValue
}

func LoadConfig() (*Config, error) {
	godotenv.Load()
	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		return nil, errors.New("POSTGRES_PASSWORD is required")
	}
	cfg := &Config{
		Port: getEnv("PORT", "8080"),
		DB: PostgresConfig{
			User:     os.Getenv("POSTGRES_USER"),
			Password: password,
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			DBName:   os.Getenv("POSTGRES_DB"),
		},
	}
	return cfg, nil
}
