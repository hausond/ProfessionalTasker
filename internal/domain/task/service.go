package task

import (
	"ProfessionalTasker/internal/dto"
	"ProfessionalTasker/internal/entity"
	"context"
	"errors"
	"sort"
	"strings"
)

type Service interface {
	CreateTask(ctx context.Context, request *dto.TaskRequest) (*entity.Task, error)
	UpdateTask(ctx context.Context, id int, request *dto.TaskRequest) (*entity.Task, error)
	RemoveTask(ctx context.Context, id int) error // Description of who can be a repo, which functions needed
	GetTask(ctx context.Context, id int) (*entity.Task, error)
	GetAllTasks(ctx context.Context) ([]*entity.Task, error)
}

type TasksService struct {
	repo Repository // struct of TaskService
}

func NewTasksService(repo Repository) Service {
	return TasksService{
		repo: repo, // constructor
	}
}

func validateTask(title string) error {
	if title == "" {
		return errors.New("Empty title") // function checking on empty value of title
	}
	return nil
}

func (s TasksService) CreateTask(ctx context.Context, request *dto.TaskRequest) (*entity.Task, error) {
	request.Title = strings.TrimSpace(request.Title)
	request.Description = strings.TrimSpace(request.Description)
	err := validateTask(request.Title)
	if err != nil {
		return nil, err
	}
	newTask := entity.Task{ // function which clear spacing and validating title, catching errors and return new task
		Title:       request.Title,
		Description: request.Description,
	}
	createdTask, err := s.repo.CreateTask(ctx, &newTask)
	if err != nil {
		return nil, err
	}
	return createdTask, nil
}

func (s TasksService) UpdateTask(ctx context.Context, id int, request *dto.TaskRequest) (*entity.Task, error) {
	request.Title = strings.TrimSpace(request.Title)
	request.Description = strings.TrimSpace(request.Description)
	err := validateTask(request.Title) // function which clear spacing and validate title, catch errors, and update exist task
	if err != nil {
		return nil, err
	}
	newTask := entity.Task{ // function which clear spacing and validating title, catching errors and return new task
		Title:       request.Title,
		Description: request.Description,
	}
	updatedTask, err := s.repo.UpdateTask(ctx, id, &newTask)
	if err != nil {
		return nil, err
	}
	return updatedTask, nil
}

func (s TasksService) RemoveTask(ctx context.Context, id int) error {
	return s.repo.RemoveTask(ctx, id) // function without validate
}

func (s TasksService) GetTask(ctx context.Context, id int) (*entity.Task, error) {
	return s.repo.GetTask(ctx, id) // function without validate
}

func (s TasksService) GetAllTasks(ctx context.Context) ([]*entity.Task, error) {
	tasks, err := s.repo.GetAllTasks(ctx) // sorting slice by id, because map has not sorting
	if err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})
	return tasks, nil
}
