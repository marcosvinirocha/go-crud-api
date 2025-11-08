package dependencies

import (
	"log"

	"github.com/marcosvinirocha/gocrudapi/internal/infra"
	"github.com/marcosvinirocha/gocrudapi/internal/interfaces/handlers"
	"github.com/marcosvinirocha/gocrudapi/internal/repositories"
	usecases "github.com/marcosvinirocha/gocrudapi/internal/useCases"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/dig"
)

func Setup() *dig.Container {
	container := dig.New()

	if err := container.Provide(infra.NewMongoDatabase); err != nil {
		log.Fatalf("Failed to provide MongoDatabase: %v", err)
	}

	if err := container.Provide(func(dbd *mongo.Database) repositories.TaskRepository {
		return repositories.NewTaskRepository(dbd)
	}); err != nil {
		log.Fatalf("Failed to provide TaskRepository: %v", err)
	}

	if err := container.Provide(usecases.NewTaskUseCase); err != nil {
		log.Fatalf("Failed to provide TaskUseCase: %v", err)
	}

	if err := container.Provide(handlers.NewTaskHandler); err != nil {
		log.Fatalf("Failed to provide TaskHandler: %v", err)
	}

	return container
}
