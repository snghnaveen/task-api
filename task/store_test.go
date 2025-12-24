package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaskStore_CreateAndGet(t *testing.T) {
	store := NewTaskStore()

	task := store.Create("Test Task", "Test Description")

	assert.Equal(t, 1, task.ID)
	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "Test Description", task.Description)
	assert.Equal(t, StatusTodo, task.Status)
	assert.False(t, task.CreatedAt.IsZero())
	assert.False(t, task.UpdatedAt.IsZero())

	fetched, err := store.Get(task.ID)
	assert.NoError(t, err)
	assert.Equal(t, task, fetched)
}

func TestTaskStore_List(t *testing.T) {
	store := NewTaskStore()

	store.Create("Task 1", "")
	store.Create("Task 2", "")

	tasks := store.List()
	assert.Len(t, tasks, 2)
}

func TestTaskStore_Get_NotFound(t *testing.T) {
	store := NewTaskStore()

	_, err := store.Get(999)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestTaskStore_Update(t *testing.T) {
	store := NewTaskStore()

	task := store.Create("Old Title", "Old Description")

	updated, err := store.Update(
		task.ID,
		"New Title",
		"New Description",
		StatusDone,
	)

	assert.NoError(t, err)
	assert.Equal(t, "New Title", updated.Title)
	assert.Equal(t, "New Description", updated.Description)
	assert.Equal(t, StatusDone, updated.Status)
	assert.True(t, updated.UpdatedAt.After(updated.CreatedAt))
}

func TestTaskStore_Update_NotFound(t *testing.T) {
	store := NewTaskStore()

	_, err := store.Update(999, "x", "y", StatusTodo)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestTaskStore_Delete(t *testing.T) {
	store := NewTaskStore()

	task := store.Create("To be deleted", "")

	err := store.Delete(task.ID)
	assert.NoError(t, err)

	_, err = store.Get(task.ID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestTaskStore_Delete_NotFound(t *testing.T) {
	store := NewTaskStore()

	err := store.Delete(999)
	assert.ErrorIs(t, err, ErrNotFound)
}
