package app

import (
	"errors"
	"todo/internal/domain"
)

type TodoService struct {
	repo domain.TodoRepository
}

func NewTodoService(r domain.TodoRepository) *TodoService {
	return &TodoService{repo: r}
}

func (s *TodoService) AddTask(title string) (*domain.Task, error) {
	newTask := domain.NewTask(title)
	s.repo.Save(*newTask)
	return newTask, nil
}

func (s *TodoService) ListTasks(onlyActive bool) []domain.Task {
	var tasks []domain.Task

	tasks, _ = s.repo.FindAll(onlyActive)

	return tasks
}

func (s *TodoService) FinishTask(index int) (*domain.Task, error) {
	tasks, err := s.repo.FindAll(true)

	if err != nil {
		return nil, err
	}

	if len(tasks) == 0 {
		return nil, errors.New("Le tableau est vide")
	}

	if len(tasks) < index-1 {
		return nil, errors.New("La tache n'existe pas")
	}

	taskCompleted := tasks[index-1]

	taskCompleted.Complete()
	s.repo.Save(taskCompleted)
	return &taskCompleted, nil
}

func (s *TodoService) Clean() error {

	tasks, err := s.repo.FindAll(false)

	if err != nil {
		return err
	}

	for _, t := range tasks {
		if t.IsCompleted() {
			errDelete := s.repo.Delete(t.Name)
			if errDelete != nil {
				return errDelete
			}
		}
	}

	return nil
}
