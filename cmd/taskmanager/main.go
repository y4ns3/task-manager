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

type Flags struct {
	add      *string
	priority *string
	fromStr  *string
	toStr    *string
	doneID   *int
	deleteID *int
	list     *bool
	isDone   *bool
}

func main() {
	flags := parseFlags()
	flag.Parse()

	var (
		add      = flags.add
		priority = flags.priority
		list     = flags.list
		isDone   = flags.isDone
		doneID   = flags.doneID
		deleteID = flags.deleteID
		fromStr  = flags.fromStr
		toStr    = flags.toStr
	)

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

	doneArchiving := make(chan struct{}) // Канал для завершения архивации

	seconds := 30
	timeInterval := time.Duration(seconds) * time.Second
	go archiver.StartArchiving(ctx, mu, archiveFilepath, taskFilepath, service.GetAllTasks(), timeInterval, doneArchiving)

	// Обработка сигналов завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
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
		} else {
			taskLogger.LogAdd(task.ID, task.Title, task.Priority)
			fmt.Println("задача успешно добавленна!")
		}

	case *doneID != 0:
		if err = service.MarkAsDone(*doneID); err != nil {
			log.Println(err)
		} else {
			taskLogger.LogDone(*doneID)
			fmt.Printf("задача с ID:%d успешно выполена!", *doneID)
		}

	case *deleteID != 0:
		if err := service.DeleteTask(*deleteID); err != nil {
			log.Println(err)
		} else {
			taskLogger.LogDelete(*deleteID)
			fmt.Printf("задача с ID:%d успешно удалена!", *deleteID)
		}

	case *list:
		switch {
		case *fromStr != "" && *toStr != "":
			from, err := time.Parse(time.DateOnly, *fromStr)
			if err != nil {
				fmt.Print(err)
			}

			to, err := time.Parse(time.DateOnly, *toStr)
			if err != nil {
				fmt.Println(err)
			}
			tasks, err := service.GetTasksInRange(from, to)
			if err != nil {
				log.Println(err)
			}
			for _, t := range tasks {
				fmt.Println(task.ToString(t))
			}
		case *isDone:
			completedTasks := service.GetCompletedTasks()
			for _, t := range completedTasks {
				fmt.Print(task.ToString(t))
			}

		default:
			allTasks := task.SortByPriority(service.GetAllTasks())
			for _, t := range allTasks {
				fmt.Print(task.ToString(t))
			}
		}
	default:
		fmt.Println("undefined flags")
	}

	err = storage.LoadTaskToFile(taskFilepath, service.GetAllTasks())
	if err != nil {
		log.Println(err)
	}

	<-doneArchiving
}

func parseFlags() Flags {
	return Flags{
		add:      flag.String("add", "", "param to add task"),
		priority: flag.String("priority", "medium", "task priority"),
		list:     flag.Bool("list", false, "param to list all tasks"),
		isDone:   flag.Bool("isDone", false, "param to list only completed tasks"),
		doneID:   flag.Int("done", 0, "param to complete task"),
		deleteID: flag.Int("delete", 0, "param to delete task"),
		fromStr:  flag.String("from", "", "start date for task filtering (format: YYYY-MM-DD)"),
		toStr:    flag.String("to", "", "end date for task filtering (format: YYYY-MM-DD)"),
	}
}

var (
	taskFilepath    = "storage/task.txt"
	logFilepath     = "storage/log.txt"
	archiveFilepath = "storage/archive.txt"
)
