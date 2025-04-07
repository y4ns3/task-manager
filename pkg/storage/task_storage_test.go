package storage

import (
	"os"
	"path/filepath"
	"taskManager/pkg/task"
	"testing"
	"time"
)

func TestLoadDataToFile(t *testing.T) {
	// Создаем временный файл в тестовой директории
	file, err := os.CreateTemp(t.TempDir(), "test_*.txt")
	if err != nil {
		t.Fatalf("Ошибка при создании временного файла: %v", err)
	}

	// Закрываем файл после использования
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Logf("Ошибка при закрытии файла: %v", err)
		}
	})

	// Тестовые данные
	testTime := time.Now()
	tasks := []task.Task{
		{
			ID:        1,
			Title:     "test1",
			Priority:  task.HIGH,
			CreatedAt: testTime,
		},
		{
			ID:        2,
			Title:     "test2",
			Priority:  task.HIGH,
			CreatedAt: testTime,
		},
	}

	// Тестируемая функция
	err = LoadTaskToFile(file.Name(), tasks)
	if err != nil {
		t.Fatalf("Ошибка при записи в файл: %v", err)
	}

	// Проверка результатов
	fileContents, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("Ошибка при чтении файла: %v", err)
	}

	expected := task.ToString(tasks[0]) + task.ToString(tasks[1])
	if string(fileContents) != expected {
		t.Errorf("Ожидалось:\n%s\nНо получено:\n%s", expected, fileContents)
	}
}

func TestLoadDataFromFile(t *testing.T) {
	// Создаем временный файл
	tempFile := filepath.Join(t.TempDir(), "test_data.txt")

	// Записываем тестовые данные
	testData := "1|task 1|false|2025-04-03 19:56:00|medium"
	err := os.WriteFile(tempFile, []byte(testData), 0o600)
	if err != nil {
		t.Fatalf("Ошибка при записи тестовых данных: %v", err)
	}

	// Тестируемая функция
	tasks, err := LoadTasksFromFile(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при загрузке данных: %v", err)
	}

	// Проверка количества задач
	if len(tasks) != 1 {
		t.Fatalf("Ожидалось 1 задание, но получено %d", len(tasks))
	}

	// Подготовка ожидаемого результата
	expectedTime, err := time.Parse(time.DateTime, "2025-04-03 19:56:00")
	if err != nil {
		t.Fatalf("Ошибка парсинга времени: %v", err)
	}

	expectedTask := task.Task{
		ID:        1,
		Title:     "task 1",
		IsDone:    false,
		CreatedAt: expectedTime,
		Priority:  "medium",
	}

	// Проверка полей задачи
	got := tasks[0]
	if got.ID != expectedTask.ID ||
		got.Title != expectedTask.Title ||
		got.IsDone != expectedTask.IsDone ||
		!got.CreatedAt.Equal(expectedTask.CreatedAt) ||
		got.Priority != expectedTask.Priority {
		t.Errorf("Ожидалось %+v, но получено %+v", expectedTask, got)
	}
}
