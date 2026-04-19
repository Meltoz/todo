package domain

import "encoding/json"

type Task struct {
	Name        string
	isCompleted bool
}
type taskJson struct {
	Name        string `json:"name"`
	IsCompleted bool   `json:"is_completed"`
}

func NewTask(name string) *Task {
	return &Task{Name: name, isCompleted: false}
}

func (t *Task) Complete() {
	t.isCompleted = true
}

func (t *Task) IsCompleted() bool {
	return t.isCompleted
}

func (t Task) MarshalJSON() ([]byte, error) {
	return json.Marshal(taskJson{
		Name:        t.Name,
		IsCompleted: t.isCompleted,
	})
}

func (t *Task) UnmarshalJSON(data []byte) error {
	aux := &taskJson{}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	t.Name = aux.Name
	t.isCompleted = aux.IsCompleted
	return nil
}
