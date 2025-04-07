package archiver

import (
	"context"
	"fmt"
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
	tasks []task.Task,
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

				for _, t := range tasks {
					if !t.IsDone {
						notCompleted = append(notCompleted, t)
					} else {
						completed = append(completed, t)
					}
				}
				if len(completed) == 0 {
					fmt.Println("выполненых задач не найденно")
				} else {
					_ = storage.LoadTaskToFile(taskFilePath, notCompleted)
					_ = storage.SaveArchivedTasks(archiveFilePath, completed)
					fmt.Println("выполненые задачи добавленны в архив")
				}
				mu.Unlock()
			}
		}
	}()
}
