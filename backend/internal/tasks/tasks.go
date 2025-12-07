package tasks

import (
	"github.com/psmey/todoapp/internal/database"
	"github.com/psmey/todoapp/internal/logger"
)

func BuildController(config *database.Config) (*Controller, error) {
	connector := database.NewConnector(config)

	dbname := "todoapp"
	db, err := connector.NewPostgresDB(dbname)
	logger.LogDebug("trying to connect to db", "dbname", dbname)
	if err != nil {
		logger.LogError("failed to connect to db", err, "dbname", dbname)
		return nil, err
	}

	logger.LogDebug("ensuring table exists", "dbname", dbname)
	if err := EnsureDBTable(db); err != nil {
		logger.LogError("failed to ensure correct db for tasks table", err)
		return nil, err
	}

	repository := NewRepository(db)
	service := NewService(repository)
	controller := NewController(service)

	return controller, nil
}
