package utils

import (
	"taskManager/pkg/task"
)

// GenerateID это функция которая находит максимальное значение ID в слайсе задач и возвращает инкремент этого числа
func GenerateID(t []task.Task) int {
	if len(t) == emptyArray {
		return 1
	}
	maxID := 0
	for _, task := range t {
		if maxID < task.ID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

const emptyArray = 0
