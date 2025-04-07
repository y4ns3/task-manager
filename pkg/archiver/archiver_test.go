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
	// Создаем временный файл для архивации
	file, err := os.CreateTemp(t.TempDir(), "archive.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()

	// Создаем тестовые задачи
	tasks := []task.Task{
		{ID: 1, IsDone: false},
		{ID: 2, IsDone: true},
		{ID: 3, IsDone: false},
		{ID: 4, IsDone: true},
	}

	// Контекст и канал для завершения архивации
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	doneArchiving := make(chan struct{})

	// Мьютекс для синхронизации
	var mu sync.Mutex

	// Запускаем архивацию
	archiveInterval := 500 * time.Millisecond
	archiver.StartArchiving(ctx, &mu, file.Name(), tasks, archiveInterval, doneArchiving)

	time.Sleep(1 * time.Second)

	// Проверяем, что файл архива существует
	_, err = os.Stat(file.Name())
	if err != nil {
		t.Errorf("Archived file should be created, but got error: %v", err)
	}

	// Завершаем архивацию
	cancel()
	<-doneArchiving

	loadedData, err := storage.LoadTasksFromFile(file.Name())
	if err != nil {
		t.Error(err)
	}
	if len(loadedData) == 0 {
		t.Errorf("Archived file should contain data, but it is empty")
	}

	for _, task := range loadedData {
		if task.ID == 1 || task.ID == 3 {
			t.Errorf("it should not contain uncompleted tasks")
		}
	}
}
