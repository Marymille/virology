package api

import "sync"

// File de tâches : une entrée par session en attente.
type TaskQueue struct{ mu sync.Mutex; q map[string][]protocol.Task }

func (t *TaskQueue) Push(sessID string, task protocol.Task) { ... }
func (t *TaskQueue) Pop(sessID string) []protocol.Task { /* vide la file */ }
func (t *TaskQueue) StoreResult(r protocol.TaskResult)    { /* historique + audit log */ }
func (t *TaskQueue) History(sessID string) []protocol.TaskResult { ... }
