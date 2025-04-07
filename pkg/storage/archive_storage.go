package storage

import (
	"fmt"
	"log"
	"os"
	"taskManager/pkg/task"
)

func SaveArchivedTasks(filePath string, tasks []task.Task) error {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, perm)
	if err != nil {
		return fmt.Errorf("failed to open archive file: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Println(err)
		}
	}()

	for _, t := range tasks {
		if _, err := file.WriteString(task.ToString(t)); err != nil {
			return fmt.Errorf("failed to write to archive: %w", err)
		}
	}

	return nil
}
