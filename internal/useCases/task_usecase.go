package usecases

import (
	"context"

	"github.com/marcosvinirocha/gocrudapi/internal/entities"
	"github.com/marcosvinirocha/gocrudapi/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// usecase é parecido com o service em outras arquiteturas

type TaskUseCase interface {
	Create(ctx context.Context, task *entities.Task) (primitive.ObjectID, error)
	GetAll(ctx context.Context) ([]*entities.Task, error)
	Update(ctx context.Context, id primitive.ObjectID, task *entities.Task) error
	Delete(ctx context.Context, id primitive.ObjectID) error
}

type taskUseCase struct {
	repo repositories.TaskRepository
}

func NewTaskUseCase(repo repositories.TaskRepository) TaskUseCase {
	return &taskUseCase{
		repo: repo,
	}
}

func (u *taskUseCase) Create(ctx context.Context, task *entities.Task) (primitive.ObjectID, error) {
	return u.repo.Create(ctx, task)
}

func (u *taskUseCase) GetAll(ctx context.Context) ([]*entities.Task, error) {
	return u.repo.GetAll(ctx)
}

func (u *taskUseCase) Update(ctx context.Context, id primitive.ObjectID, task *entities.Task) error {
	return u.repo.Update(ctx, id, task)
}

func (u *taskUseCase) Delete(ctx context.Context, id primitive.ObjectID) error {
	return u.repo.Delete(ctx, id)
}
