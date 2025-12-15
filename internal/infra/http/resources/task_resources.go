package resources

import (
	"encoding/json"
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type TaskDto struct {
	Id          uint64  `json:"id"`
	UserId      uint64  `json:"user_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Deadline    *int64  `json:"deadline"`
	CreatedDate int64   `json:"created_date"`
	UpdatedDate int64   `json:"updated_date"`
	DeletedDate *int64  `json:"deleted_date"`
}

type TasksDto struct {
	Tasks []TaskDto `json:"tasks"`
}

// Конвертация слайса domain.Task -> TasksDto
func (d TasksDto) DomainToDto(ts []domain.Task) TasksDto {
	tasks := make([]TaskDto, len(ts))
	for i, t := range ts {
		tasks[i] = TaskDto{}.DomainToDto(t)
	}

	return TasksDto{
		Tasks: tasks,
	}
}

// Конвертация одного domain.Task -> TaskDto
func (t TaskDto) DomainToDto(task domain.Task) TaskDto {
	var deadline, deleted *int64

	if task.Deadline != nil {
		d := task.Deadline.Unix()
		deadline = &d
	}

	if task.DeletedDate != nil {
		d := task.DeletedDate.Unix()
		deleted = &d
	}

	return TaskDto{
		Id:          task.Id,
		UserId:      task.UserId,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Deadline:    deadline,
		CreatedDate: task.CreatedDate.Unix(),
		UpdatedDate: task.UpdatedDate.Unix(),
		DeletedDate: deleted,
	}
}

// JSON отправляет JSON-ответ
func JSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
