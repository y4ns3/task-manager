package logger

import (
	"os"
	"taskManager/pkg/storage"
	"testing"
	"time"
)

// Вспомогательная функция для проверки логирования
func testLoggerWriteAndCompare(t *testing.T, logFunc func(logger *Logger), expectedText string) {
	t.Helper()

	tempDir := t.TempDir()
	tempFile := tempDir + "/log.txt"

	logStorage, err := storage.NewLogStorage(tempFile)
	if err != nil {
		t.Fatal(err)
	}

	logger := New(logStorage)
	logger.Start()

	// Выполняем логирование
	logFunc(logger)

	// Завершаем логгер
	logger.Shutdown()

	// Читаем данные из файла
	data, err := os.ReadFile(tempFile)
	if err != nil {
		t.Fatalf("Failed to read temp file: %v", err)
	}

	// Получаем текущее время, округлённое до минут (чтобы избежать расхождений в секундах)
	currentTime := time.Now().Format(time.DateTime)

	expectedLog := "[" + currentTime + "] " + expectedText + "\n"
	if string(data) != expectedLog {
		t.Errorf("Expected log: %q, got: %q", expectedLog, string(data))
	}
}

func TestLogger_LogAdd(t *testing.T) {
	testLoggerWriteAndCompare(t,
		func(logger *Logger) {
			logger.LogAdd(1, "Test Task", "high")
		},
		"Добавлена задача с ID 1: Test Task (high)",
	)
}

func TestLogger_LogDone(t *testing.T) {
	testLoggerWriteAndCompare(t,
		func(logger *Logger) {
			logger.LogDone(1)
		},
		"Задача с ID 1 успешно выполнена",
	)
}

func TestLogger_LogDelete(t *testing.T) {
	testLoggerWriteAndCompare(t,
		func(logger *Logger) {
			logger.LogDelete(1)
		},
		"Задача с ID 1 успешно удалена",
	)
}
