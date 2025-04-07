package task

import (
	"fmt"
	"sync"
	"time"
)

type Service struct {
	tasks []Task
	mu    sync.Mutex
}

func (s *Service) GetMutex() *sync.Mutex {
	return &s.mu
}

func (s *Service) AddTask(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.Priority != HIGH && task.Priority != MEDIUM && task.Priority != LOW {
		return ErrUndefinedPriorityType
	}

	s.tasks = append(s.tasks, task)
	return nil
}

func (s *Service) AddTasks(tasks []Task) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks = append(s.tasks, tasks...)
}

func (s *Service) DeleteTask(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index, err := s.findIndexByID(id)
	if err != nil {
		return ErrNotFound
	}

	s.tasks = append(s.tasks[:index], s.tasks[index+1:]...)
	return nil
}

func (s *Service) MarkAsDone(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index, err := s.findIndexByID(id)
	if err != nil {
		return ErrNotFound
	}

	if s.tasks[index].IsDone {
		return ErrTaskIsAlreadyCompleted
	}

	s.tasks[index].IsDone = true
	return nil
}

func (s *Service) GetAllTasks() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Возвращаем копию слайса, чтобы не было race при чтении
	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	return tasksCopy
}

func (s *Service) GetCompletedTasks() []Task {
	var completedTasks []Task
	for _, t := range s.GetAllTasks() {
		if t.IsDone {
			completedTasks = append(completedTasks, t)
		}
	}
	return completedTasks
}
func (s *Service) GetTasksInRange(from, to time.Time) ([]Task, error) {
	var result []Task
	for _, task := range s.tasks {
		if (task.CreatedAt.Equal(from) || task.CreatedAt.After(from)) &&
			(task.CreatedAt.Equal(to) || task.CreatedAt.Before(to)) {
			result = append(result, task)
		}
	}
	return result, nil
}

// Поиск индекса задачи по ID (внутренний метод, должен вызываться уже под mutex)
func (s *Service) findIndexByID(id int) (int, error) {
	for i, task := range s.tasks {
		if task.ID == id {
			return i, nil
		}
	}
	return -1, ErrNotFound
}

func ToString(task Task) string {
	return fmt.Sprintf("%d|%s|%t|%s|%s\n",
		task.ID,
		task.Title,
		task.IsDone,
		task.CreatedAt.Format(time.DateTime),
		task.Priority,
	)
}

func SortByPriority(tasks []Task) []Task {
	var low, medium, high []Task

	var sorted []Task

	for _, task := range tasks {
		switch task.Priority {
		case LOW:
			low = append(low, task)
		case MEDIUM:
			medium = append(medium, task)
		case HIGH:
			high = append(high, task)
		}
	}

	sorted = append(sorted, high...)
	sorted = append(sorted, medium...)
	sorted = append(sorted, low...)

	return sorted
}
