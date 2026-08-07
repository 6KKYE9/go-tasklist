package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu   sync.Mutex
	path string
}

func openStore(path string) (*Store, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, ".tasklist.json")
	}
	return &Store{path: path}, nil
}

func (s *Store) load() ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	if len(data) == 0 {
		return []Task{}, nil
	}
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *Store) save(tasks []Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) nextID(tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func (s *Store) Add(title string) (Task, error) {
	tasks, err := s.load()
	if err != nil {
		return Task{}, err
	}
	t := Task{ID: s.nextID(tasks), Title: title, CreatedAt: time.Now()}
	tasks = append(tasks, t)
	if err := s.save(tasks); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *Store) List() ([]Task, error) {
	return s.load()
}

func (s *Store) Toggle(id int) error {
	tasks, err := s.load()
	if err != nil {
		return err
	}
	found := false
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = !tasks[i].Done
			found = true
			break
		}
	}
	if !found {
		return os.ErrNotExist
	}
	return s.save(tasks)
}

func (s *Store) Remove(id int) error {
	tasks, err := s.load()
	if err != nil {
		return err
	}
	out := tasks[:0]
	found := false
	for _, t := range tasks {
		if t.ID == id {
			found = true
			continue
		}
		out = append(out, t)
	}
	if !found {
		return os.ErrNotExist
	}
	return s.save(out)
}

func (s *Store) ClearDone() (int, error) {
	tasks, err := s.load()
	if err != nil {
		return 0, err
	}
	out := tasks[:0]
	removed := 0
	for _, t := range tasks {
		if t.Done {
			removed++
			continue
		}
		out = append(out, t)
	}
	if err := s.save(out); err != nil {
		return 0, err
	}
	return removed, nil
}

// 按创建时间排序，列表展示更直观
func sortByCreated(tasks []Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
	})
}
