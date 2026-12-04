package gui

import (
	"sync"
	"time"
)

// taskQueue is a goroutine-safe, chronologically ordered task list.
type taskQueue struct {
	mu     sync.RWMutex
	nextID int64
	items  []*TaskItem
}

func (q *taskQueue) add(req GenerateRequest) TaskItem {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.nextID++
	t := &TaskItem{ID: q.nextID, Request: req, Status: StatusPending, CreatedAt: time.Now()}
	q.items = append(q.items, t)
	return *t
}

func (q *taskQueue) finish(id int64, status TaskStatus, outputPath, errText string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range q.items {
		if t.ID == id {
			t.Status = status
			t.OutputPath = outputPath
			t.Err = errText
			t.FinishedAt = time.Now()
			return
		}
	}
}

func (q *taskQueue) complete(id int64, path string) { q.finish(id, StatusGenerated, path, "") }
func (q *taskQueue) fail(id int64, err error)       { q.finish(id, StatusError, "", err.Error()) }

// snapshot returns copies of all tasks in creation order.
func (q *taskQueue) snapshot() []TaskItem {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]TaskItem, len(q.items))
	for i, t := range q.items {
		out[i] = *t
	}
	return out
}
