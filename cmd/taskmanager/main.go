package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"taskManager/pkg/archiver"
	"taskManager/pkg/logger"
	"taskManager/pkg/storage"
	"taskManager/pkg/task"
	"taskManager/utils"
	"time"
)

func main() {
	add, priority, list, isDone, doneID, deleteID, fromStr, toStr := parseFlags()

	logStorage, err := storage.NewLogStorage(logFilepath)
	if err != nil {
		log.Fatalln(err)
	}

	taskLogger := logger.New(logStorage)
	taskLogger.Start()
	defer taskLogger.Shutdown()

	service := task.Service{}
	mu := service.GetMutex()

	// Загружаем все задачи
	loadedTasks, err := storage.LoadTasksFromFile(taskFilepath)
	if err != nil {
		log.Println(err)
	}
	service.AddTasks(loadedTasks)

	// Создаем контекст для архивации
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Запускаем архивацию в фоновом режиме
	doneArchiving := make(chan struct{}) // Канал для завершения архивации
	seconds := 30
	timeInterval := time.Duration(seconds * time.Now().Second())
	go archiver.StartArchiving(ctx, mu, archiveFilepath, service.GetAllTasks(), timeInterval, doneArchiving)

	// Обработка сигналов завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel() // Завершаем все операции при получении сигнала
		os.Exit(0)
	}()

	switch {
	case *add != "":
		task := task.Task{
			ID:        utils.GenerateID(service.GetAllTasks()),
			Priority:  *priority,
			Title:     *add,
			CreatedAt: time.Now(),
		}
		if err = service.AddTask(task); err != nil {
			log.Println(err)
		}
		taskLogger.LogAdd(task.ID, task.Title, task.Priority)
		fmt.Println("задача успешно добавленна!")

	case *doneID != 0:
		if err = service.MarkAsDone(*doneID); err != nil {
			log.Println(err)
		}
		taskLogger.LogDone(*doneID)
		fmt.Printf("задача с ID:%d успешно выполена!", *doneID)

	case *deleteID != 0:
		if err := service.DeleteTask(*deleteID); err != nil {
			log.Println(err)
		}
		taskLogger.LogDelete(*deleteID)
		fmt.Printf("задача с ID:%d успешно удалена!", *doneID)

	case *list && !*isDone && *fromStr == "" && *toStr == "":
		allTasks := task.SortByPriority(service.GetAllTasks())
		for _, t := range allTasks {
			fmt.Print(task.ToString(t))
		}

	case *list && *isDone:
		completedTasks := service.GetCompletedTasks()
		for _, t := range completedTasks {
			fmt.Print(task.ToString(t))
		}
	case *list && (*fromStr != "" && *toStr != ""):
		from, err := time.Parse(time.DateOnly, *fromStr)
		if err != nil {
			fmt.Print(err)
		}

		to, err := time.Parse(time.DateOnly, *toStr)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(from)
		fmt.Println(to)
		tasks, err := service.GetTasksInRange(from, to)
		if err != nil {
			log.Println(err)
		}
		for _, t := range tasks {
			fmt.Println(task.ToString(t))
		}

	default:
		fmt.Println("undefined flag")
	}

	err = storage.LoadTaskToFile(taskFilepath, service.GetAllTasks())
	if err != nil {
		log.Println(err)
	}

	<-doneArchiving
}

func parseFlags() (
	add *string,
	priority *string,
	list *bool, isDone *bool,
	doneID *int,
	deleteID *int,
	fromStr,
	toStr *string) {
	add = flag.String("add", "", "param to add task")
	priority = flag.String("priority", "medium", "task priority")
	list = flag.Bool("list", false, "param to list all tasks")
	isDone = flag.Bool("isDone", false, "param to list only completed tasks")
	doneID = flag.Int("done", 0, "param to complete task")
	deleteID = flag.Int("delete", 0, "param to delete task")
	fromStr = flag.String("from", "", "start date for task filtering (format: YYYY-MM-DD)")
	toStr = flag.String("to", "", "end date for task filtering (format: YYYY-MM-DD)")

	flag.Parse()
	return
}

var (
	taskFilepath    = "storage/task.txt"
	logFilepath     = "storage/log.txt"
	archiveFilepath = "storage/archive.txt"
)
