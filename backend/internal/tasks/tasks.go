package tasks

import "github.com/psmey/todoapp/internal/database"

func BuildController(config *database.Config) (*Controller, error) {
	connector := database.NewConnector(config)
	db, err := connector.NewPostgresDB("todoapp")
	if err != nil {
		return nil, err
	}
	repository := NewRepository(db)
	service := NewService(repository)
	controller := NewController(service)

	return controller, nil
}
