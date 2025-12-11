package task

import (
	"ProfessionalTasker/internal/entity"
	"context"
	"errors"

	"gorm.io/gorm"
)

type PgTaskRepo struct {
	pool *gorm.DB // struct repository for db
}

func NewPgTaskRepo(pool *gorm.DB) Repository {
	return &PgTaskRepo{pool: pool} // constructor for repo db
}

func (repo *PgTaskRepo) CreateTask(ctx context.Context, Task *entity.Task) (*entity.Task, error) { // context is the manager of life cycle
	err := repo.pool.WithContext(ctx).Create(Task).Error
	if err != nil {
		return nil, err // creating task in db
	}
	return Task, nil
}

func (repo *PgTaskRepo) UpdateTask(ctx context.Context, id int, newTask *entity.Task) (*entity.Task, error) { // context is the manager of life cycle
	newTask.ID = id
	err := repo.pool.WithContext(ctx).Save(newTask).Error // updating task on db
	if err != nil {
		return nil, err
	}
	return newTask, nil
}

func (repo *PgTaskRepo) RemoveTask(ctx context.Context, id int) error { // context is the manager of life cycle
	err := repo.pool.WithContext(ctx).Delete(&entity.Task{ID: id}).Error
	if err != nil { // delete task of db
		return err
	}
	return nil
}

func (repo *PgTaskRepo) GetTask(ctx context.Context, id int) (*entity.Task, error) {
	var task entity.Task
	err := repo.pool.WithContext(ctx).First(&task, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err // get 1 task, which searching by id
		}
		return nil, err
	}
	return &task, nil
}

func (repo *PgTaskRepo) GetAllTasks(ctx context.Context) ([]*entity.Task, error) {
	var tasks []*entity.Task
	data := repo.pool.WithContext(ctx).Find(&tasks) // get massive with all tasks, find writing to a variable
	return tasks, data.Error
}
