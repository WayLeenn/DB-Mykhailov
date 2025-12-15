package requests

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type TaskRequest struct {
	Title       string  `json:"title" validate:"required"`
	Description *string `json:"description"`
	Deadline    *int64  `json:"deadline"`
}

func (r TaskRequest) ToDomainModel() (interface{}, error) {
	var deadlinePtr *time.Time

	if r.Deadline != nil && *r.Deadline > 0 {
		d := time.Unix(*r.Deadline, 0)
		deadlinePtr = &d
	}

	return domain.Task{
		Title:       r.Title,
		Description: r.Description,
		Deadline:    deadlinePtr,
	}, nil
}
