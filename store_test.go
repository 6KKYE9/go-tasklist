package main

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAddAndList(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Add("写代码"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add("写测试"); err != nil {
		t.Fatal(err)
	}
	tasks, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("期望 2 个任务, 得到 %d", len(tasks))
	}
	if tasks[0].ID != 1 || tasks[1].ID != 2 {
		t.Errorf("id 自增不对: %d %d", tasks[0].ID, tasks[1].ID)
	}
}

func TestToggle(t *testing.T) {
	s := newTestStore(t)
	task, _ := s.Add("做菜")
	if err := s.Toggle(task.ID); err != nil {
		t.Fatal(err)
	}
	tasks, _ := s.List()
	if !tasks[0].Done {
		t.Error("切换后应该标记为完成")
	}
}

func TestRemove(t *testing.T) {
	s := newTestStore(t)
	t1, _ := s.Add("a")
	s.Add("b")
	if err := s.Remove(t1.ID); err != nil {
		t.Fatal(err)
	}
	tasks, _ := s.List()
	if len(tasks) != 1 || tasks[0].Title != "b" {
		t.Errorf("删除后应该只剩 b, 实际 %v", tasks)
	}
}

func TestRemoveMissing(t *testing.T) {
	s := newTestStore(t)
	if err := s.Remove(999); err == nil {
		t.Error("删不存在的 id 应报错")
	}
}

func TestClearDone(t *testing.T) {
	s := newTestStore(t)
	a, _ := s.Add("a")
	s.Add("b")
	s.Toggle(a.ID)
	n, err := s.ClearDone()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("应清掉 1 个, 得到 %d", n)
	}
	tasks, _ := s.List()
	if len(tasks) != 1 || tasks[0].Title != "b" {
		t.Errorf("清完后应只剩 b, 得到 %v", tasks)
	}
}
