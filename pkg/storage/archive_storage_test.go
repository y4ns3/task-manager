package storage

import (
	"os"
	"taskManager/pkg/task"
	"testing"
	"time"
)

func TestSaveArchivedTasks(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "test_*.txt")
	if err != nil {
		t.Fatalf("Ошибка при создании временного файла: %v", err)
	}
	tasks := []task.Task{
		{
			ID:        1,
			Title:     "task 1",
			IsDone:    true,
			CreatedAt: time.Now(),
		},
		{
			ID:        2,
			Title:     "task 2",
			IsDone:    false,
			CreatedAt: time.Now(),
		},
	}

	err = SaveArchivedTasks(file.Name(), tasks)
	if err != nil {
		t.Fatalf("Failed to save archived tasks: %v", err)
	}

	fileContents, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("Failed to read archive file: %v", err)
	}

	expected := task.ToString(tasks[0]) + task.ToString(tasks[1])

	if string(fileContents) != expected {
		t.Errorf("Expected file contents: %s, but got: %s", expected, string(fileContents))
	}
}
