package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/student/ogen-task-api/internal/oas"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrEmptyTitle   = errors.New("title must not be empty")
)

type Service struct {
	mu     sync.RWMutex
	tasks  map[int64]oas.Task
	nextID int64
}

var _ oas.Handler = (*Service)(nil)

func New() *Service {
	return &Service{
		tasks:  make(map[int64]oas.Task),
		nextID: 1,
	}
}

func (s *Service) CreateTask(_ context.Context, req *oas.CreateTaskRequest) (*oas.Task, error) {
	if req == nil || strings.TrimSpace(req.Title) == "" {
		return nil, ErrEmptyTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task := oas.Task{
		ID:    s.nextID,
		Title: req.Title,
		Done:  false,
	}
	s.tasks[task.ID] = task
	s.nextID++

	return copyTask(task), nil
}

func (s *Service) ListTasks(_ context.Context) (*oas.TaskList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]int64, 0, len(s.tasks))
	for id := range s.tasks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	tasks := make([]oas.Task, 0, len(ids))
	for _, id := range ids {
		tasks = append(tasks, s.tasks[id])
	}

	return &oas.TaskList{Tasks: tasks}, nil
}

func (s *Service) GetTask(_ context.Context, params oas.GetTaskParams) (*oas.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[params.ID]
	if !ok {
		return nil, ErrTaskNotFound
	}

	return copyTask(task), nil
}

func (s *Service) UpdateTask(_ context.Context, req *oas.Task) (*oas.Task, error) {
	if req == nil || strings.TrimSpace(req.Title) == "" {
		return nil, ErrEmptyTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[req.ID]; !ok {
		return nil, ErrTaskNotFound
	}

	task := *req
	s.tasks[task.ID] = task
	return copyTask(task), nil
}

func (s *Service) DeleteTask(_ context.Context, params oas.DeleteTaskParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[params.ID]; !ok {
		return ErrTaskNotFound
	}

	delete(s.tasks, params.ID)
	return nil
}

func copyTask(task oas.Task) *oas.Task {
	result := task
	return &result
}
