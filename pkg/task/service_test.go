package task

import (
	"errors"
	"testing"
	"time"
)

func TestAddTask(t *testing.T) {
	service := &Service{}
	task := Task{ID: 1, Priority: "high", Title: "task 1"}
	err := service.AddTask(task)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	got := len(service.tasks)
	if got != 1 {
		t.Errorf("Expected length: %d, got %d", 1, got)
	}
}
func TestDeleteTask(t *testing.T) {
	tasks := []Task{
		{ID: 23, Title: "task 1"},
		{ID: 64, Title: "task 2"},
		{ID: 6, Title: "task 3"},
		{ID: 656, Title: "task 4"},
		{ID: 909, Title: "task 5"},
	}

	service := &Service{
		tasks: tasks,
	}

	tests := []struct {
		name        string
		ID          int
		expectedErr error
	}{
		{"test1", 6, nil},
		{"test2", 123, ErrNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.DeleteTask(test.ID)
			if !errors.Is(err, test.expectedErr) {
				t.Errorf("Expected error %v, got %v", test.expectedErr, err)
			}
		})
	}
}
func TestGetAllTasks(t *testing.T) {
	tasks := []Task{
		{ID: 23, Title: "task 1"},
		{ID: 64, Title: "task 2"},
		{ID: 6, Title: "task 3"},
		{ID: 656, Title: "task 4"},
		{ID: 909, Title: "task 5"},
	}
	service := &Service{
		tasks: tasks,
	}
	expected := 5
	got := len(service.GetAllTasks())

	if expected != got {
		t.Errorf("Expected  %d, got %d", expected, got)
	}
}
func TestGetCompletedTasks(t *testing.T) {
	tasks := []Task{
		{ID: 1, IsDone: true},
		{ID: 2, IsDone: false},
		{ID: 3, IsDone: true},
		{ID: 4, IsDone: false},
		{ID: 5, IsDone: true},
	}

	service := &Service{tasks: tasks}
	expected := 3

	result := service.GetCompletedTasks()
	if len(result) != expected {
		t.Errorf("expected %d completed tasks, got %d", expected, len(result))
	}

	for _, task := range result {
		if !task.IsDone {
			t.Errorf("returned task ID %d is not completed", task.ID)
		}
	}
}
func TestGetTasksInRange(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "Task 1", CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 2, Title: "Task 2", CreatedAt: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 3, Title: "Task 3", CreatedAt: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 4, Title: "Task 4", CreatedAt: time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)},
	}
	service := Service{
		tasks: tasks,
	}

	tests := []struct {
		from        time.Time
		to          time.Time
		expectedLen int
		expectedIDs []int
	}{
		{
			from:        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
			expectedLen: 3,
			expectedIDs: []int{1, 2, 3},
		},
		{
			from:        time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
			expectedLen: 3, // Теперь будет 3 задачи (2, 3, 4)
			expectedIDs: []int{2, 3, 4},
		},
		{
			from:        time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2025, 3, 1, 23, 59, 59, 0, time.UTC),
			expectedLen: 1,
			expectedIDs: []int{3},
		},
		{
			from:        time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC),
			to:          time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			expectedLen: 0,
			expectedIDs: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.from.String()+" to "+tt.to.String(), func(t *testing.T) {
			result, err := service.GetTasksInRange(tt.from, tt.to)
			if err != nil {
				t.Errorf("GetTasksInRange() error = %v", err)
			}
			if got := len(result); got != tt.expectedLen {
				t.Errorf("GetTasksInRange() = %v, want %v", got, tt.expectedLen)
			}
			var resultIDs []int
			for _, task := range result {
				resultIDs = append(resultIDs, task.ID)
			}

			for i, expectedID := range tt.expectedIDs {
				if resultIDs[i] != expectedID {
					t.Errorf("GetTasksInRange() = %v, want %v", resultIDs, tt.expectedIDs)
				}
			}
		})
	}
}

func TestMarkAsDone(t *testing.T) {
	tasks := []Task{
		{ID: 23, Title: "task 1"},
		{ID: 64, Title: "task 2"},
		{ID: 6, Title: "task 3"},
		{ID: 656, Title: "task 4"},
		{ID: 909, Title: "task 5"},
	}

	service := &Service{
		tasks: tasks,
	}
	tests := []struct {
		name        string
		IDToMark    int
		isDone      bool
		expectedErr error
	}{
		{"test1", 23, true, nil},
		{"test2", 123, false, ErrNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.MarkAsDone(test.IDToMark)

			if !errors.Is(err, test.expectedErr) {
				t.Errorf("Expected error %v, got %v", test.expectedErr, err)
			}
		})
	}
}
func TestFindIndexByID(t *testing.T) {
	tasks := []Task{
		{ID: 23, Title: "task 1"},
		{ID: 64, Title: "task 2"},
		{ID: 6, Title: "task 3"},
		{ID: 656, Title: "task 4"},
		{ID: 909, Title: "task 5"},
	}

	service := &Service{
		tasks: tasks,
	}

	tests := []struct {
		name          string
		idToFind      int
		expectedIndex int
		expectedErr   error
	}{
		{"find id 6", 6, 2, nil},
		{"Non-existent ID 555", 555, -1, ErrNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			index, err := service.findIndexByID(test.idToFind)

			if !errors.Is(err, test.expectedErr) {
				t.Errorf("Expected error %v, got %v", test.expectedErr, err)
			}

			if index != test.expectedIndex {
				t.Errorf("Expected index %d, got %d", test.expectedIndex, index)
			}
		})
	}
}
func TestSortByPriority(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "task 1", Priority: MEDIUM},
		{ID: 2, Title: "task 2", Priority: HIGH},
		{ID: 3, Title: "task 3", Priority: MEDIUM},
		{ID: 4, Title: "task 4", Priority: LOW},
		{ID: 5, Title: "task 5", Priority: HIGH},
	}

	_ = tasks
	sorted := SortByPriority(tasks)

	expected := []string{HIGH, HIGH, MEDIUM, MEDIUM, LOW}

	for i, task := range sorted {
		if task.Priority != expected[i] {
			t.Error("tasks are not sorted by priority")
		}
	}
}
