package controllers

import (
	"net/http"
	"strconv"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
	"github.com/go-chi/chi/v5"
)

type TaskController struct {
	taskService app.TaskService
}

func NewTaskController(ts app.TaskService) TaskController {
	return TaskController{taskService: ts}
}

// ====================
// CREATE TASK
// ====================
func (c TaskController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		user := r.Context().Value(UserKey).(domain.User)

		task, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		task.UserId = user.Id
		task.Status = domain.TaskStatus("NEW")

		task, err = c.taskService.Save(task)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		taskDto := resources.TaskDto{}.DomainToDto(task)
		resources.JSON(w, taskDto)
	}
}

// ====================
// LIST TASKS
// ====================
func (c TaskController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		user := r.Context().Value(UserKey).(domain.User)

		filters := database.TasksFilters{
			UserId: user.Id,
			Status: r.URL.Query().Get("status"),
			Search: r.URL.Query().Get("search"),
		}

		tasks, err := c.taskService.FindList(filters)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tasksDto := resources.TasksDto{}.DomainToDto(tasks)
		resources.JSON(w, tasksDto)
	}
}

// ====================
// FIND TASK BY ID
// ====================
func (c TaskController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		user := r.Context().Value(UserKey).(domain.User)

		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid task id", http.StatusBadRequest)
			return
		}

		task, err := c.taskService.FindById(id)
		if err != nil {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}

		if task.UserId != user.Id {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		taskDto := resources.TaskDto{}.DomainToDto(task)
		resources.JSON(w, taskDto)
	}
}
