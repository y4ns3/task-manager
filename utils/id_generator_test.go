package utils

import (
	"taskManager/pkg/task"
	"testing"
)

func TestIdGenerator(t *testing.T) {
	tests := []struct {
		name          string
		tasks         []task.Task
		expectedValue int
	}{
		{
			name: "test with max ID 5",
			tasks: []task.Task{
				{ID: 1},
				{ID: 2},
				{ID: 3},
				{ID: 4},
				{ID: 5},
			},
			expectedValue: 6,
		},
		{
			name:          "test with empty list",
			tasks:         []task.Task{},
			expectedValue: 1,
		},
		{
			name: "test with non-sequential IDs",
			tasks: []task.Task{
				{ID: 10},
				{ID: 3},
				{ID: 7},
				{ID: 14},
				{ID: 2},
			},
			expectedValue: 15,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := GenerateID(test.tasks)
			if got != test.expectedValue {
				t.Errorf("Expected %d, got %d", test.expectedValue, got)
			}
		})
	}
}
