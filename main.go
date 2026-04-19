package main

import (
	"todo/cmd"
	"todo/internal/app"
	"todo/internal/infra/file"
)

func main() {
	repo := file.NewTodoRepository("todos.json")
	service := app.NewTodoService(repo)

	cmd.Execute(service)

}
