package data

import (
	"encoding/json"
	"fmt"
	"os"
	"sync/atomic"

	"github.com/mock/go-oneroster-mock/internal/models"
)

type Snapshot struct {
	Teachers []models.Teacher

	// O(1) Lookup Indexes
	TeacherMap map[int]*models.Teacher
}

type Repository struct {
	state atomic.Pointer[Snapshot]
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) LoadFromFiles(pathToFile string) error {
	// 1. Load Files (same as before)
	cData, err := os.ReadFile(pathToFile)
	if err != nil {
		return fmt.Errorf("read teachers error: %w", err)
	}
	var teachers []models.Teacher
	if err := json.Unmarshal(cData, &teachers); err != nil {
		return fmt.Errorf("parse teachers error: %w", err)
	}

	// 2. Create indexes
	teacherMap := make(map[int]*models.Teacher)

	for i := range teachers {
		teacherMap[teachers[i].ID] = &teachers[i]
	}

	// 3. Atomic Swap
	newSnapshot := &Snapshot{
		Teachers:   teachers,
		TeacherMap: teacherMap,
	}
	r.state.Store(newSnapshot)
	return nil
}

func (r *Repository) GetSnapshot() *Snapshot {
	return r.state.Load()
}

// GetTeacher retrieves a single teacher by ID. Returns by value to prevent snapshot mutation.
func (r *Repository) GetTeacher(id int) (models.Teacher, bool) {
	snapshot := r.GetSnapshot()
	if snapshot == nil {
		return models.Teacher{}, false
	}

	teacher, exists := snapshot.TeacherMap[id]
	if !exists || teacher.IsDeleted {
		return models.Teacher{}, false
	}

	return *teacher, true
}

// ListTeachers retrieves all active (non-deleted) teachers.
func (r *Repository) ListTeachers() []models.Teacher {
	snapshot := r.GetSnapshot()
	if snapshot == nil {
		return nil
	}

	var activeTeachers []models.Teacher
	for _, t := range snapshot.Teachers {
		if !t.IsDeleted {
			activeTeachers = append(activeTeachers, t)
		}
	}
	return activeTeachers
}

// updateSnapshot is a helper that performs a lock-free update using CompareAndSwap.
func (r *Repository) updateSnapshot(mutate func(teachers []models.Teacher) ([]models.Teacher, error)) error {
	for {
		oldSnapshot := r.state.Load()
		var oldTeachers []models.Teacher
		if oldSnapshot != nil {
			oldTeachers = oldSnapshot.Teachers
		}

		// Create a copy of the teachers array to mutate safely
		teachersCopy := make([]models.Teacher, len(oldTeachers))
		copy(teachersCopy, oldTeachers)

		// Apply the mutation
		newTeachers, err := mutate(teachersCopy)
		if err != nil {
			return err // Return validation/not-found errors
		}

		// Rebuild the index for O(1) lookups
		newSnapshot := &Snapshot{
			Teachers:   newTeachers,
			TeacherMap: make(map[int]*models.Teacher),
		}
		for i := range newSnapshot.Teachers {
			newSnapshot.TeacherMap[newSnapshot.Teachers[i].ID] = &newSnapshot.Teachers[i]
		}

		// Try to atomically swap the pointer. If another goroutine updated it, loop and retry.
		if r.state.CompareAndSwap(oldSnapshot, newSnapshot) {
			return nil
		}
	}
}

// CreateTeacher adds a new teacher or overwrites a soft-deleted one.
func (r *Repository) CreateTeacher(teacher models.Teacher) error {
	return r.updateSnapshot(func(teachers []models.Teacher) ([]models.Teacher, error) {
		for i, t := range teachers {
			if t.ID == teacher.ID {
				if !t.IsDeleted {
					return nil, fmt.Errorf("teacher with ID '%s' already exists", teacher.ID)
				}
				// Overwrite soft-deleted teacher
				teacher.IsDeleted = false
				teachers[i] = teacher
				return teachers, nil
			}
		}
		// Append new teacher
		return append(teachers, teacher), nil
	})
}

// UpdateTeacher modifies an existing active teacher.
func (r *Repository) UpdateTeacher(teacher models.Teacher) error {
	return r.updateSnapshot(func(teachers []models.Teacher) ([]models.Teacher, error) {
		for i, t := range teachers {
			if t.ID == teacher.ID {
				if t.IsDeleted {
					return nil, fmt.Errorf("teacher with ID '%s' not found", teacher.ID)
				}
				teacher.IsDeleted = false
				teachers[i] = teacher
				return teachers, nil
			}
		}
		return nil, fmt.Errorf("teacher with ID '%s' not found", teacher.ID)
	})
}

// DeleteTeacher performs a soft delete on a teacher.
func (r *Repository) DeleteTeacher(id int) error {
	return r.updateSnapshot(func(teachers []models.Teacher) ([]models.Teacher, error) {
		for i, t := range teachers {
			if t.ID == id {
				if t.IsDeleted {
					return nil, fmt.Errorf("teacher with ID %s not found", id)
				}
				// Mark as soft deleted
				teachers[i].IsDeleted = true
				return teachers, nil
			}
		}
		return nil, fmt.Errorf("teacher with ID '%s' not found", id)
	})
}
