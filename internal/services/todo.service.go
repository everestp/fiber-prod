package services

import "github.com/everestp/fiber-prod/internal/repositories"



type TodoService struct {
	repo *repositories.TodoRepository
}

func NewTodoService(repo *repositories.TodoRepository) *TodoService {
	return &TodoService{repo}
}

func (s *TodoService) GetTodos() (interface{}, error) {
	return s.repo.FindAll()
}
