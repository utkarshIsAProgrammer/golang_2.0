package repository

import "github.com/utkarshIsAProgrammer/go_tasks/internal/model"

// TaskRepository manages task data in memory.
type TaskRepository struct {
	Tasks      map[int64]model.Task // Tasks stores tasks using their ID as the map key.
	NextTaskID int64                // NextTaskID holds the ID to be assigned to the next task.
}

// NewTaskRepository creates and initializes a new TaskRepository.
func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		Tasks:      make(map[int64]model.Task), // Initialize an empty map to store tasks.
		NextTaskID: 1,                          // Start task ID generation from 1.
	}
}
