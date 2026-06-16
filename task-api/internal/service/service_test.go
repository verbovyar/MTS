package service

import (
	"context"
	"testing"

	"github.com/student/ogen-task-api/internal/oas"
)

func TestCRUD(t *testing.T) {
	ctx := context.Background()
	s := New()

	created, err := s.CreateTask(ctx, &oas.CreateTaskRequest{Title: "write test"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if created.ID != 1 || created.Title != "write test" || created.Done {
		t.Fatalf("unexpected created task: %+v", created)
	}

	list, err := s.ListTasks(ctx)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(list.Tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(list.Tasks))
	}

	got, err := s.GetTask(ctx, oas.GetTaskParams{ID: created.ID})
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("unexpected task: %+v", got)
	}

	got.Title = "finish test"
	got.Done = true
	updated, err := s.UpdateTask(ctx, got)
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if updated.Title != "finish test" || !updated.Done {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	if err := s.DeleteTask(ctx, oas.DeleteTaskParams{ID: created.ID}); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	list, err = s.ListTasks(ctx)
	if err != nil {
		t.Fatalf("list tasks after delete: %v", err)
	}
	if len(list.Tasks) != 0 {
		t.Fatalf("expected empty list, got %d tasks", len(list.Tasks))
	}
}
