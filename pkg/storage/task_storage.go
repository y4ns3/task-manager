package storage

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"taskManager/pkg/task"
	"time"
)

// LoadTaskToFile загружает задачи в файл
func LoadTaskToFile(filepath string, tasks []task.Task) error {
	file, err := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0)

	if err != nil {
		return fmt.Errorf("failed to open the file %w", err)
	}
	defer func() {
		err := file.Close()
		if err != nil {
			log.Printf("failed to close file: %v", err)
		}
	}()
	for _, t := range tasks {
		data := task.ToString(t)
		_, err = file.WriteString(data)
		if err != nil {
			continue
		}
	}
	return nil
}

// LoadTasksFromFile загружает задачи из файла и возвращает их
func LoadTasksFromFile(filepath string) ([]task.Task, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return []task.Task{}, fmt.Errorf("error %w", err)
	}
	tasks := []task.Task{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		if scanner.Text() == " " {
			continue
		}
		data := strings.Split(scanner.Text(), "|")

		if len(data) == 0 {
			continue
		}
		id, err := strconv.Atoi(data[0])
		if err != nil {
			fmt.Print(err)
		}
		title := data[1]
		isCompleted, err := strconv.ParseBool(data[2])
		if err != nil {
			fmt.Print(err)
		}
		taskDate, err := time.Parse(time.DateTime, data[3])
		if err != nil {
			fmt.Print(err)
		}

		priority := data[4]
		var task = task.Task{
			ID:        id,
			Title:     title,
			IsDone:    isCompleted,
			CreatedAt: taskDate,
			Priority:  priority,
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}
