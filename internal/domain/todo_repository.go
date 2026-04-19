package domain

type TodoRepository interface {
	Save(task Task) error
	FindAll(onlyActive bool) ([]Task, error)
	FindByName(name string) (Task, error)
	Delete(name string) error
}
