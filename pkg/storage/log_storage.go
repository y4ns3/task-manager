package storage

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type LogStorage struct {
	file     *os.File
	filePath string
	mu       sync.Mutex
}

const (
	errorPrefix = "log storage error: %w"
	timeFormat  = time.DateTime
	perm        = 0o600
)

func NewLogStorage(filePath string) (*LogStorage, error) {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, perm)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return &LogStorage{
		file:     file,
		filePath: filePath,
	}, nil
}

func (s *LogStorage) WriteAddLog(taskID int, title, priority string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	logLine := fmt.Sprintf("[%s] Добавлена задача с ID %d: %s (%s)\n",
		time.Now().Format(timeFormat),
		taskID,
		title,
		priority)

	_, err := s.file.WriteString(logLine)
	if err != nil {
		return fmt.Errorf(errorPrefix, err)
	}
	return nil
}

func (s *LogStorage) WriteDoneLog(taskID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	logLine := fmt.Sprintf("[%s] Задача с ID %d успешно выполнена\n",
		time.Now().Format(timeFormat),
		taskID)

	_, err := s.file.WriteString(logLine)
	if err != nil {
		return fmt.Errorf(errorPrefix, err)
	}
	return nil
}

func (s *LogStorage) WriteDeleteLog(taskID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	logLine := fmt.Sprintf("[%s] Задача с ID %d успешно удалена\n",
		time.Now().Format(timeFormat),
		taskID)

	_, err := s.file.WriteString(logLine)
	if err != nil {
		return fmt.Errorf(errorPrefix, err)
	}
	return nil
}

func (s *LogStorage) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.file.Close(); err != nil {
		return fmt.Errorf(errorPrefix, err)
	}
	return nil
}
