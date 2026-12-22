package service

import (
	"aviamess/internal/model"
	"database/sql"
	"errors"
	"log"
)

type PilotServiceImpl struct{ repo PilotRepository }

func NewPilotService(repo PilotRepository) *PilotServiceImpl { return &PilotServiceImpl{repo: repo} }
func (s *PilotServiceImpl) GetAll() ([]model.Pilot, error) {
	p, err := s.repo.GetAll()
	return p, storageError(err)
}
func (s *PilotServiceImpl) GetByID(id int) (model.Pilot, bool, error) {
	p, found, err := s.repo.GetByID(id)
	return p, found, storageError(err)
}
func (s *PilotServiceImpl) Delete(
	id int,
	hasActiveAssignments func(int) (bool, error),
) (err error) {
	defer func() {
		if err != nil {
			log.Printf("Удаление пилота %d отклонено: %v", id, err)
		}
	}()

	pilot, found, err := s.GetByID(id)
	if err != nil {
		return err
	}
	if !found {
		return newContextError(ErrPilotNotFound, "Пилот с идентификатором %d не найден.", id)
	}
	active, err := hasActiveAssignments(id)
	if err != nil {
		return err
	}
	if active {
		return newContextError(ErrPilotHasActiveAssignments,
			"Невозможно удалить пилота %s: у него имеются активные назначения на авиарейсы. Сначала прекратите эти назначения.", describePilot(pilot))
	}
	if err := s.repo.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return newContextError(ErrPilotNotFound, "Пилот с идентификатором %d не найден.", id)
		}
		return storageError(err)
	}
	log.Printf("Пилот удалён: id=%d", id)
	return nil
}
