package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type TaskService interface {
	Save(t domain.Task) (domain.Task, error)
	FindList(tf database.TasksFilters) ([]domain.Task, error)
	FindById(id uint64) (domain.Task, error)
}

type taskService struct {
	taskRepo database.TaskRepository
}

func NewTaskService(tr database.TaskRepository) TaskService {
	return taskService{
		taskRepo: tr,
	}
}

func (s taskService) Save(t domain.Task) (domain.Task, error) {
	task, err := s.taskRepo.Save(t)
	if err != nil {
		log.Printf("taskService.Save(s.taskRepo.Save): %s", err)
		return domain.Task{}, err
	}
	return task, nil
}

func (s taskService) FindList(tf database.TasksFilters) ([]domain.Task, error) {
	tasks, err := s.taskRepo.FindList(tf)
	if err != nil {
		log.Printf("taskService.FindList(s.taskRepo.FindList): %s", err)
		return nil, err
	}
	return tasks, nil
}

func (s taskService) FindById(id uint64) (domain.Task, error) {
	task, err := s.taskRepo.FindById(id)
	if err != nil {
		log.Printf("taskService.FindById(s.taskRepo.FindById): %s", err)
		return domain.Task{}, err
	}
	return task, nil
}
