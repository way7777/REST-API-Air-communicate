package service

import "aviamess/internal/model"

// CrewNotifier отвечает за уведомления об изменениях экипажа.
type CrewNotifier interface {
	AssignmentCreated(assignment model.CrewAssignment) error
	AssignmentUpdated(assignment model.CrewAssignment) error
	AssignmentDeleted(assignment model.CrewAssignment) error
}
