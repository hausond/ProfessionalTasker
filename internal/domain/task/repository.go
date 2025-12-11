package task

import (
	"ProfessionalTasker/internal/entity"
	"context"
	"errors"

	"gorm.io/gorm"
)

//var NotExistError = errors.New("ID out of bound array") // Custom error

type Repository interface {
	CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error)
	UpdateTask(ctx context.Context, id int, newTask *entity.Task) (*entity.Task, error)
	RemoveTask(ctx context.Context, id int) error // Description of which can be a repository, which function need to be
	GetTask(ctx context.Context, id int) (*entity.Task, error)
	GetAllTasks(ctx context.Context) ([]*entity.Task, error)
}

type PgCategoryRepository struct {
	pool *gorm.DB
}
type InMemoryRepository struct {
	tasks  map[int]*entity.Task // constructor (which params we need to)
	nextID int
}

func (repo *InMemoryRepository) CheckID(id int) error {
	_, ok := repo.tasks[id]
	if !ok {
		return errors.New("ID doesnt exist") // function of checking, when id doesn't exist, with custom error
	}
	return nil
}

func NewInMemoryRepository() Repository {
	return &InMemoryRepository{
		tasks:  make(map[int]*entity.Task), // create a new repo with standart values
		nextID: 1,
	}
}

func (repo *InMemoryRepository) CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error) {
	task.ID = repo.nextID
	repo.tasks[task.ID] = task // function, which create a new task and write next.id to a repo
	repo.nextID++
	return task, nil
}

func (repo *InMemoryRepository) UpdateTask(ctx context.Context, id int, newTask *entity.Task) (*entity.Task, error) {
	err := repo.CheckID(id)
	if err != nil {
		return nil, err
	}
	newTask.ID = id
	repo.tasks[id] = newTask // function, which update old task, searching by id
	return newTask, nil
}

func (repo *InMemoryRepository) RemoveTask(ctx context.Context, id int) error {
	err := repo.CheckID(id)
	if err != nil { // function, which delete task, this function use CheckID to check exists
		return err
	}
	delete(repo.tasks, id)
	return nil
}

func (repo *InMemoryRepository) GetAllTasks(ctx context.Context) ([]*entity.Task, error) {
	allTasks := make([]*entity.Task, 0, len(repo.tasks))
	for _, task := range repo.tasks { // function, which give all list of tasks in massive
		allTasks = append(allTasks, task)
	}
	return allTasks, nil
}

func (repo *InMemoryRepository) GetTask(ctx context.Context, id int) (*entity.Task, error) {
	err := repo.CheckID(id)
	if err != nil { // function, which search task of id, and return this task
		return nil, err
	}
	return repo.tasks[id], nil
}
