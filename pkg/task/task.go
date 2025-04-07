package task

import (
	"errors"
	"time"
)

type Task struct {
	CreatedAt time.Time
	Title     string
	Priority  string
	ID        int
	IsDone    bool
}

var (
	ErrNotFound               = errors.New("task is not found")
	ErrTaskIsAlreadyCompleted = errors.New("task is already completed")
	ErrUndefinedPriorityType  = errors.New("priority type is undefined")
)

const (
	HIGH   = "high"
	MEDIUM = "medium"
	LOW    = "low"
)
