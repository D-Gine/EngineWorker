package engine

import (
	"EngineWorker/src/debug"
	"fmt"

	ece "github.com/D-Gine/ECE"
)

// Component represents a generic entity component stored in the ECE registry.
type Component struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	Type_id string `json:"type_id"`
	Value   any    `json:"value"`
}

type EntityIndex struct {
	nextID int
	toInt  map[string]int
	toUUID map[int]string
}

// NewEntityIndex initializes a bidirectional UUID <-> int entity index.
func NewEntityIndex() *EntityIndex {
	return &EntityIndex{
		toInt:  make(map[string]int),
		toUUID: make(map[int]string),
	}
}

// GetOrCreate returns the int ID for uuid, creating one if it does not exist yet.
func (ei *EntityIndex) GetOrCreate(uuid string) int {
	if id, ok := ei.toInt[uuid]; ok {
		return id
	}
	id := ei.nextID
	ei.nextID++
	ei.toInt[uuid] = id
	ei.toUUID[id] = uuid
	return id
}

// GetID returns the int ID for uuid
func (ei *EntityIndex) GetID(uuid string) (int, bool) {
	id, ok := ei.toInt[uuid]
	return id, ok
}

// GetUUID returns the UUID for an int ID
func (ei *EntityIndex) GetUUID(id int) (string, bool) {
	uuid, ok := ei.toUUID[id]
	return uuid, ok
}

// Delete removes an entity
func (ei *EntityIndex) Delete(uuid string) {
	if id, ok := ei.toInt[uuid]; ok {
		delete(ei.toInt, uuid)
		delete(ei.toUUID, id)
	}
}

// Engine serializes all operations on an ece.Registry in a dedicated goroutine.
type Engine struct {
	tasks    chan func(*ece.Registry)
	entities *EntityIndex
}

// Entities returns the engine's bidirectional entity ID index.
func (e *Engine) Entities() *EntityIndex {
	return e.entities
}

// runTask executes a single task and recovers from panics so the worker loop keeps running.
func runTask(registry *ece.Registry, task func(*ece.Registry)) {
	defer func() {
		if r := recover(); r != nil {
			debug.ErrorMessage(fmt.Sprintf("ECE task panicked: %v", r))
		}
	}()
	task(registry)
}

// NewEngine starts the background ECE goroutine and returns an Engine handle.
func NewEngine(registry *ece.Registry) *Engine {
	e := &Engine{
		tasks:    make(chan func(*ece.Registry), 64),
		entities: NewEntityIndex(),
	}
	go func() {
		for task := range e.tasks {
			runTask(registry, task)
		}
	}()
	return e
}

// Do runs fn on the ECE goroutine and waits for completion.
func (e *Engine) Do(fn func(*ece.Registry)) {
	done := make(chan struct{})
	e.tasks <- func(r *ece.Registry) {
		defer close(done)
		fn(r)
	}
	<-done
}

// DoAsync queues fn on the ECE goroutine without waiting for completion.
func (e *Engine) DoAsync(fn func(*ece.Registry)) {
	e.tasks <- fn
}

// Ask runs fn on the ECE goroutine and returns its result.
func Ask[T any](e *Engine, fn func(*ece.Registry) T) T {
	res := make(chan T, 1)
	e.tasks <- func(r *ece.Registry) {
		defer close(res)
		res <- fn(r)
	}
	return <-res
}
