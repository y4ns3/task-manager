package archiver_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"taskManager/pkg/archiver"
	"taskManager/pkg/storage"
	"taskManager/pkg/task"
)

func TestStartArchiving(t *testing.T) {
	archiveFile, err := os.CreateTemp(t.TempDir(), "archive_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp archive file: %v", err)
	}
	defer func() {
		if err := archiveFile.Close(); err != nil {
			t.Error(err)
		}
	}()

	taskFile, err := os.CreateTemp(t.TempDir(), "tasks_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp tasks file: %v", err)
	}
	defer func() {
		if err := taskFile.Close(); err != nil {
			t.Error(err)
		}
	}()

	tasks := []task.Task{
		{ID: 1, IsDone: false},
		{ID: 2, IsDone: true},
		{ID: 3, IsDone: false},
		{ID: 4, IsDone: true},
	}

	err = storage.LoadTaskToFile(taskFile.Name(), tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks to file: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	doneArchiving := make(chan struct{})

	var mu sync.Mutex

	// Запуск архивации
	archiveInterval := 500 * time.Millisecond
	go archiver.StartArchiving(ctx, &mu, archiveFile.Name(), taskFile.Name(), archiveInterval, doneArchiving)

	time.Sleep(1 * time.Second)

	// Проверяем, что файл архива существует
	_, err = os.Stat(archiveFile.Name())
	if err != nil {
		t.Errorf("Archived file should be created, but got error: %v", err)
	}

	// Завершаем архивацию
	cancel()
	<-doneArchiving

	// Загружаем данные из архива
	loadedArchiveData, err := storage.LoadTasksFromFile(archiveFile.Name())
	if err != nil {
		t.Error("Failed to load tasks from archive:", err)
	}
	if len(loadedArchiveData) == 0 {
		t.Errorf("Archived file should contain data, but it is empty")
	}

	// Проверяем, что в архив попали только выполненные задачи
	for _, task := range loadedArchiveData {
		if task.ID == 1 || task.ID == 3 {
			t.Errorf("Archived file should not contain uncompleted tasks, found ID: %d", task.ID)
		}
	}

	// Загружаем данные из файла с задачами
	loadedTaskData, err := storage.LoadTasksFromFile(taskFile.Name())
	if err != nil {
		t.Error("Failed to load tasks from task file:", err)
	}

	// Проверяем, что в файле с задачами остались только незавершённые задачи
	for _, task := range loadedTaskData {
		if task.ID == 2 || task.ID == 4 {
			t.Errorf("Task file should not contain completed tasks, found ID: %d", task.ID)
		}
	}
}
