package tasks

import "github.com/psmey/time_tracker/internal/database"

func BuildNewController(config *database.Config) (*Controller, error) {
	connector := database.NewConnector(config)
	db, err := connector.NewPostgresDB("tasks")
	if err != nil {
		return nil, err
	}
	repository := NewRepository(db)
	service := NewService(repository)
	controller := NewController(service)

	return controller, nil
}
