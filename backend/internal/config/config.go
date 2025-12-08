package config

import (
	"fmt"
	"os"

	"github.com/psmey/todoapp/internal/auth/keycloak"
	"github.com/psmey/todoapp/internal/database"
	"github.com/psmey/todoapp/internal/logger"
	"github.com/psmey/todoapp/internal/middleware/cors"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Logger   *logger.Config   `yaml:"logger"`
	Database *database.Config `yaml:"database"`
	Keycloak *keycloak.Config `yaml:"keycloak"`
	Cors     *cors.Config     `yaml:"cors"`
}

func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	config := &Config{}

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(config); err != nil {
		return nil, fmt.Errorf("failed to decode yaml config: %w", err)
	}

	return config, nil
}
