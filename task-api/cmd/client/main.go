package main

import (
	"context"
	"fmt"
	"log"

	"github.com/student/ogen-task-api/internal/oas"
)

func main() {
	client, err := oas.NewClient("http://localhost:8080")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	created, err := client.CreateTask(ctx, &oas.CreateTaskRequest{Title: "learn ogen"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created: %+v\n", *created)

	list, err := client.ListTasks(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("list: %+v\n", list.Tasks)

	found, err := client.GetTask(ctx, oas.GetTaskParams{ID: created.ID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("found: %+v\n", *found)

	found.Title = "finish ogen task"
	found.Done = true
	updated, err := client.UpdateTask(ctx, found)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("updated: %+v\n", *updated)

	if err := client.DeleteTask(ctx, oas.DeleteTaskParams{ID: created.ID}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("deleted")
}
