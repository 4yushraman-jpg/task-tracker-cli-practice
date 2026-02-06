package main

import (
	"encoding/json"
	"os"
	"z/models"
)

const fileName = "tasks.json"

func SaveTasks(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}

func LoadTasks() ([]models.Task, error) {
	_, err := os.Stat(fileName)
	if os.IsNotExist(err) {
		return []models.Task{}, err
	}
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return []models.Task{}, nil
	}
	return tasks, nil
}
