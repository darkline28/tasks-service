package task

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Service describes business logic for managing tasks
type Service interface {
	Create(text Task) (Task, error)
	List() ([]Task, error)
	GetByID(id int) (Task, error)
	Update(id int, text string, isDone bool) (Task, error)
	Delete(id int) error
	FindByUserID(userID int) ([]Task, error)
}

type taskService struct {
	repo Repository
}

// NewTaskService constructs a Service using the provided repository
func NewService(r Repository) Service {
	return &taskService{repo: r}
}

func (s *taskService) Create(text Task) (Task, error) {
	if text.Title == "" {
		return Task{}, errors.New("text required")
	}
	if text.UserID <= 0 {
		return Task{}, fmt.Errorf("invalid user id")
	}
	task := Task{
		Title:  text.Title,
		IsDone: false,
		UserID: text.UserID,
	}

	if err := s.repo.Create(&task); err != nil {
		return Task{}, fmt.Errorf("server error: %w", err)
	}

	return task, nil

}

// List implements Service.
func (s *taskService) List() ([]Task, error) {
	tasks, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("server error: %w", err)
	}
	return tasks, nil
}

// GetByID implements Service.
func (s *taskService) GetByID(id int) (Task, error) {
	if id <= 0 {
		return Task{}, errors.New("invalid id")
	}
	task, err := s.repo.FindByID(id)
	if err != nil {
		return Task{}, fmt.Errorf("server error: %w", err)
	}
	return task, nil
}

func (s *taskService) FindByUserID(userID int) ([]Task, error) {
	if userID <= 0 {
		return nil, errors.New("invalid userID")
	}
	tasks, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("server error: %w", err)
	}
	return tasks, nil
}

// Update implements Service.
func (s *taskService) Update(id int, text string, isDone bool) (Task, error) {
	if id <= 0 {
		return Task{}, errors.New("invalid id")
	}
	task, err := s.repo.FindByID(id)
	if err != nil {
		return Task{}, fmt.Errorf("server error: %w", err)
	}

	if text == "" && task.IsDone == isDone {
		return Task{}, errors.New("nothing to update")
	}
	if text != "" {
		task.Title = text
	}
	if task.IsDone != isDone {
		task.IsDone = isDone
	}
	err = s.repo.Update(&task)
	if err != nil {
		return Task{}, fmt.Errorf("server error: %w", err)
	}
	return task, nil
}

var ErrTaskNotFound = errors.New("task not found")
var ErrInvalidID = errors.New("invalid id")

// Delete implements Service.
func (s *taskService) Delete(id int) error {
	if id <= 0 {
		return ErrInvalidID
	}
	_, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	if err = s.repo.Delete(id); err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}
