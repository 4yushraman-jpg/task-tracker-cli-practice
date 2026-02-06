package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
	"z/models"
)

func main() {
	if len(os.Args) < 2 {
		PrintUsage()
		return
	}

	command := os.Args[1]
	switch command {
	case "add":
		AddTask(os.Args[2:])
	case "list":
		ListTasks()
	case "update":
		UpdateTask(os.Args[2:])
	case "delete":
		DeleteTask(os.Args[2:])
	default:
		PrintUsage()
	}
}

func PrintUsage() {
	fmt.Println("Error: Usage: task-cli [add|list] [arguments]")
}

func AddTask(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: Missing task description")
		return
	}

	desc := args[0]

	newID := 1

	tasks, _ := LoadTasks()

	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	newTask := models.Task{
		ID:          newID,
		Description: desc,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks = append(tasks, newTask)

	SaveTasks(tasks)

	fmt.Printf("Task added successfully (ID: %d)\n", newID)
}

func ListTasks() {
	tasks, _ := LoadTasks()
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Println("ID  | Status    | Description")
	fmt.Println("----|-----------|------------")
	for _, t := range tasks {
		fmt.Printf("%-3d | %-9s | %s\n", t.ID, t.Status, t.Description)
	}
}

func UpdateTask(args []string) {
	if len(args) < 2 {
		fmt.Println("Error: Usage: update [id] [status]")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}
	status := args[1]

	found := false

	tasks, _ := LoadTasks()
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task with ID: %d not found.", id)
		return
	}

	SaveTasks(tasks)
	fmt.Printf("Task updated successfully (ID: %d)", id)
}

func DeleteTask(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: ID missing!")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	tasks, _ := LoadTasks()

	newTasks := []models.Task{}

	for _, t := range tasks {
		if t.ID != id {
			newTasks = append(newTasks, t)
		}
	}

	SaveTasks(newTasks)
	fmt.Printf("Task %d deleted.", id)
}
