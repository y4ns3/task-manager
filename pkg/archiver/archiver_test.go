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
	archiveFile, err := os.CreateTemp(t.TempDir(), "archive.txt")
	if err != nil {
		t.Fatalf("Failed to create temp archive file: %v", err)
	}
	defer func() {
		if err := archiveFile.Close(); err != nil {
			t.Error(err)
		}
	}()

	taskFile, err := os.CreateTemp(t.TempDir(), "tasks.txt")
	if err != nil {
		t.Fatalf("Failed to create temp tasks file: %v", err)
	}
	defer func() {
		if err := taskFile.Close(); err != nil {
			t.Error(err)
		}
	}()

	// Список задач для теста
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
	archiver.StartArchiving(ctx, &mu, archiveFile.Name(), taskFile.Name(), tasks, archiveInterval, doneArchiving)

	// Ждем 1 секунду, чтобы архивация успела выполниться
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
	loadedData, err := storage.LoadTasksFromFile(archiveFile.Name())
	if err != nil {
		t.Error(err)
	}
	if len(loadedData) == 0 {
		t.Errorf("Archived file should contain data, but it is empty")
	}

	// Проверяем, что в архив попали только выполненные задачи
	for _, task := range loadedData {
		if task.ID == 1 || task.ID == 3 {
			t.Errorf("Archived file should not contain uncompleted tasks, found ID: %d", task.ID)
		}
	}
}
