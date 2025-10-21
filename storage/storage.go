package storage

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"strconv"
)

// That last poriton of each field renames the actual field in the json file
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

const tasksFile = "tasks.json"

// SaveTask adds a new task to storage
func SaveTask(desc string) error {
	tasks, err := LoadTasks()
	if err != nil {
		// if the file doesn't exist, maybe start fresh
		if os.IsNotExist(err) {
			tasks = []Task{}
		} else {
			return err
		}
	}

	// find next ID
	nextID := 1
	for _, t := range tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	newTask := Task{
		ID:          nextID,
		Description: desc,
		Done:        false,
	}
	tasks = append(tasks, newTask)

	return saveTasksToFile(tasks)
}

// LoadTasks reads tasks from the JSON file
func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile(tasksFile)
	if err != nil {
		return nil, err
	}
	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// MarkDone marks the task with given ID as done
func MarkDone(idStr string) error {
	tasks, err := LoadTasks()
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return err
	}

	found := false
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			found = true
			break
		}
	}
	if !found {
		return errors.New("task ID not found")
	}

	return saveTasksToFile(tasks)
}

// saveTasksToFile serializes and writes tasks
func saveTasksToFile(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(tasksFile, data, 0644)
}
