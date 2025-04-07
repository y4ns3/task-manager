package storage

import (
	"os"
	"strings"
	"testing"
)

func setupTestLogStorage(t *testing.T) (*LogStorage, string) {
	t.Helper()

	tmpFile, err := os.CreateTemp(t.TempDir(), "log_test_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	filename := tmpFile.Name()
	if err := tmpFile.Close(); err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}

	storage, err := NewLogStorage(filename)
	if err != nil {
		t.Fatalf("Failed to create log storage: %v", err)
	}

	t.Cleanup(func() {
		if err := storage.Close(); err != nil {
			t.Logf("Failed to close storage: %v", err)
		}
	})

	return storage, filename
}

func assertLogFormat(t *testing.T, filename, expectedSuffix string) {
	t.Helper()

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	expectedPrefix := "["
	if !strings.HasPrefix(string(content), expectedPrefix) ||
		!strings.HasSuffix(string(content), expectedSuffix) {
		t.Errorf("Log entry has wrong format.\nExpected prefix: %q\nExpected suffix: %q\nGot: %q",
			expectedPrefix, expectedSuffix, string(content))
	}
}

func TestLogStorage_WriteAddLog(t *testing.T) {
	storage, filename := setupTestLogStorage(t)

	// Тестовые данные
	testTask := struct {
		id       int
		title    string
		priority string
	}{
		id:       1,
		title:    "Купить хлеб",
		priority: "high",
	}

	// Вызываем тестируемый метод
	err := storage.WriteAddLog(testTask.id, testTask.title, testTask.priority)
	if err != nil {
		t.Fatalf("WriteAddLog() error = %v", err)
	}

	assertLogFormat(t, filename, "] Добавлена задача с ID 1: Купить хлеб (high)\n")
}

func TestLogStorage_WriteDoneLog(t *testing.T) {
	storage, filename := setupTestLogStorage(t)

	taskID := 1

	err := storage.WriteDoneLog(taskID)
	if err != nil {
		t.Fatalf("WriteDoneLog() error = %v", err)
	}

	assertLogFormat(t, filename, "] Задача с ID 1 успешно выполнена\n")
}

func TestLogStorage_WriteDeleteLog(t *testing.T) {
	storage, filename := setupTestLogStorage(t)

	taskID := 1

	err := storage.WriteDeleteLog(taskID)
	if err != nil {
		t.Fatalf("WriteDeleteLog() error = %v", err)
	}

	assertLogFormat(t, filename, "] Задача с ID 1 успешно удалена\n")
}
