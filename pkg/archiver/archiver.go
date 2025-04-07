package archiver

import (
	"context"
	"fmt"
	"log"
	"sync"
	"taskManager/pkg/storage"
	"taskManager/pkg/task"
	"time"
)

func StartArchiving(
	ctx context.Context,
	mu *sync.Mutex,
	archiveFilePath string,
	taskFilePath string,
	archiveInterval time.Duration,
	doneArchiving chan struct{},
) {
	go func() {
		ticker := time.NewTicker(archiveInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				close(doneArchiving)
				return
			case <-ticker.C:
				mu.Lock()
				var completed, notCompleted []task.Task
				getTasks, err := storage.LoadTasksFromFile(taskFilePath)
				if err != nil {
					fmt.Println(err)
				}
				for _, t := range getTasks {
					if !t.IsDone {
						notCompleted = append(notCompleted, t)
					} else {
						completed = append(completed, t)
					}
				}
				if len(completed) == 0 {
					fmt.Println("выполненых задач не найденно")
				} else {
					err := storage.LoadTaskToFile(taskFilePath, notCompleted)
					if err != nil {
						log.Println(err)
					}
					err = storage.SaveArchivedTasks(archiveFilePath, completed)
					if err != nil {
						log.Println(err)
					} else {
						fmt.Println("выполненые задачи добавленны в архив")
					}
				}
				mu.Unlock()
			}
		}
	}()
}
