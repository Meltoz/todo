package file

import (
	"encoding/json"
	"errors"
	"os"
	"todo/internal/domain"
)

type TodoRepository struct {
	filePath string
}

func NewTodoRepository(filepath string) *TodoRepository {
	return &TodoRepository{
		filePath: filepath,
	}
}

func (r *TodoRepository) readFile() ([]domain.Task, error) {
	file, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []domain.Task{}, nil
		}
		return nil, err
	}

	var tasks []domain.Task
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TodoRepository) writeFile(tasks []domain.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

func (r *TodoRepository) Save(task domain.Task) error {
	tasks, err := r.readFile()

	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.Name == task.Name {
			tasks[i] = task
			return r.writeFile(tasks)
		}
	}

	tasks = append(tasks, task)
	return r.writeFile(tasks)
}

func (r *TodoRepository) FindAll(onlyActive bool) ([]domain.Task, error) {
	fileTasks, err := r.readFile()

	if err != nil {
		return nil, err
	}

	if !onlyActive {
		return fileTasks, nil
	}

	tasks := make([]domain.Task, 0, len(fileTasks))
	for _, t := range fileTasks {
		if !t.IsCompleted() {
			tasks = append(tasks, t)
		}
	}

	return tasks, nil
}

func (r *TodoRepository) FindByName(name string) (domain.Task, error) {
	tasks, err := r.readFile()
	if err != nil {
		return domain.Task{}, err
	}

	for _, t := range tasks {
		if t.Name == name {
			return t, nil
		}
	}

	return domain.Task{}, errors.New("Task not found")
}

func (r *TodoRepository) Delete(name string) error {
	tasks, err := r.readFile()

	if err != nil {
		return err
	}
	tasksUpdated := []domain.Task{}

	for _, t := range tasks {
		if name != t.Name {
			tasksUpdated = append(tasksUpdated, t)
		}
	}

	return r.writeFile(tasksUpdated)
}
