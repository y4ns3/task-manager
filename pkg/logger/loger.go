package logger

import (
	"fmt"
	"log"
	"sync"
	"taskManager/pkg/storage"
)

const (
	logChannelBufferSize = 100
	loggerErrorPrefix    = "logger error: %w"
)

type Logger struct {
	storage *storage.LogStorage
	logChan chan logEntry
	done    chan struct{}
	wg      sync.WaitGroup
	mu      sync.Mutex
}

type logEntry interface {
	handle(*storage.LogStorage) error
}

type logAddEntry struct {
	priority string
	title    string
	taskID   int
}

func (e logAddEntry) handle(s *storage.LogStorage) error {
	if err := s.WriteAddLog(e.taskID, e.title, e.priority); err != nil {
		return fmt.Errorf("%s: %w", "failed to write add log", err)
	}
	return nil
}

type logDoneEntry struct {
	taskID int
}

func (e logDoneEntry) handle(s *storage.LogStorage) error {
	if err := s.WriteDoneLog(e.taskID); err != nil {
		return fmt.Errorf("%s: %w", "failed to write done log", err)
	}
	return nil
}

type logDeleteEntry struct {
	taskID int
}

func (e logDeleteEntry) handle(s *storage.LogStorage) error {
	if err := s.WriteDeleteLog(e.taskID); err != nil {
		return fmt.Errorf("%s: %w", "failed to write delete log", err)
	}
	return nil
}

func New(storage *storage.LogStorage) *Logger {
	return &Logger{
		storage: storage,
		logChan: make(chan logEntry, logChannelBufferSize),
		done:    make(chan struct{}),
	}
}

func (l *Logger) Start() {
	l.wg.Add(1)
	go l.processLogs()
}

func (l *Logger) processLogs() {
	defer l.wg.Done()

	for {
		select {
		case entry := <-l.logChan:
			if err := entry.handle(l.storage); err != nil {
				log.Printf("%v", err)
			}
		case <-l.done:
			l.drainLogChannel()
			return
		}
	}
}

func (l *Logger) drainLogChannel() {
	for len(l.logChan) > 0 {
		entry := <-l.logChan
		if err := entry.handle(l.storage); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}
}

func (l *Logger) LogAdd(taskID int, title, priority string) {
	l.logChan <- logAddEntry{
		taskID:   taskID,
		title:    title,
		priority: priority,
	}
}
func (l *Logger) LogDone(taskID int) {
	l.logChan <- logDoneEntry{taskID}
}

func (l *Logger) LogDelete(taskID int) {
	l.logChan <- logDeleteEntry{taskID}
}

func (l *Logger) Shutdown() {
	close(l.done)
	l.wg.Wait()

	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.storage.Close(); err != nil {
		log.Printf("%s: %v", "failed to close storage", err)
	}
}
