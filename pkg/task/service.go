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

// AddTask добавляет задачу
func (s *Service) AddTask(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.Priority != HIGH && task.Priority != MEDIUM && task.Priority != LOW {
		return ErrUndefinedPriorityType
	}

	s.tasks = append(s.tasks, task)
	return nil
}

// AddTasks добавляет массив задач
func (s *Service) AddTasks(tasks []Task) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks = append(s.tasks, tasks...)
}

// DeleteTask удаляет задачу по указанному ID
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

// MarkAsDone завершает задачу по указанному ID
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

// GetAllTasks возвращает все задачи
func (s *Service) GetAllTasks() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	return tasksCopy
}

// GetCompletedTasks возвращает завершенные задачи
func (s *Service) GetCompletedTasks() []Task {
	var completedTasks []Task
	for _, t := range s.GetAllTasks() {
		if t.IsDone {
			completedTasks = append(completedTasks, t)
		}
	}
	return completedTasks
}

// GetTasksInRange возвращает задачи по определенному методу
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

// приватный метод который находит задачу и возвращает её ID
func (s *Service) findIndexByID(id int) (int, error) {
	for i, task := range s.tasks {
		if task.ID == id {
			return i, nil
		}
	}
	return -1, ErrNotFound
}

// ToString преобразует задачу в строку
func ToString(task Task) string {
	return fmt.Sprintf("%d|%s|%t|%s|%s\n",
		task.ID,
		task.Title,
		task.IsDone,
		task.CreatedAt.Format(time.DateTime),
		task.Priority,
	)
}

// SortByPriority сортирует задачи по приоритету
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
