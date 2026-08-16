package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"plateturnover/internal/plate"
	memory "plateturnover/internal/store"
)

var (
	ErrInvalidRequest      = errors.New("invalid request")
	ErrNotFound            = plate.ErrNotFound
	ErrAlreadyOccupied     = errors.New("plate already occupied")
	ErrInvalidState        = errors.New("invalid plate state")
	ErrImpressionsDecrease = errors.New("cumulative impressions must not decrease")
	ErrJobMismatch         = errors.New("job id does not match assigned job")
)

type Service struct {
	store *memory.Store
}

func NewService(store *memory.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Register(code string, maxImpressions int) (plate.Plate, error) {
	code = strings.TrimSpace(code)
	if code == "" || maxImpressions <= 0 {
		return plate.Plate{}, ErrInvalidRequest
	}

	id, err := newID()
	if err != nil {
		return plate.Plate{}, err
	}

	p := plate.Plate{
		ID:               id,
		Code:             code,
		Status:           plate.StatusAvailable,
		MaxImpressions:   maxImpressions,
		TotalImpressions: 0,
	}
	return s.store.Create(p), nil
}

func (s *Service) Assign(id, jobID string) (plate.Plate, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" {
		return plate.Plate{}, ErrInvalidRequest
	}

	return s.store.Update(id, func(p plate.Plate) (plate.Plate, error) {
		switch p.Status {
		case plate.StatusAvailable:
			// Only an available plate can be assigned to a work order.
			p.Status = plate.StatusAssigned
			p.CurrentJobID = jobID
			return p, nil
		case plate.StatusAssigned, plate.StatusInUse:
			// Already occupied by a work order; reject and leave the
			// first assignment untouched. Re-assignment is only allowed
			// after cleaning returns the plate to available.
			return plate.Plate{}, ErrAlreadyOccupied
		default:
			return plate.Plate{}, ErrInvalidState
		}
	})
}

func (s *Service) StartUse(id, jobID string) (plate.Plate, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" {
		return plate.Plate{}, ErrInvalidRequest
	}

	return s.store.Update(id, func(p plate.Plate) (plate.Plate, error) {
		if p.Status != plate.StatusAssigned {
			return plate.Plate{}, ErrInvalidState
		}
		if p.CurrentJobID != jobID {
			return plate.Plate{}, ErrJobMismatch
		}
		p.Status = plate.StatusInUse
		return p, nil
	})
}

func (s *Service) FinishUse(id, jobID string, usedImpressions int) (plate.Plate, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" {
		return plate.Plate{}, ErrInvalidRequest
	}
	if usedImpressions < 0 {
		return plate.Plate{}, ErrImpressionsDecrease
	}

	return s.store.Update(id, func(p plate.Plate) (plate.Plate, error) {
		if p.Status != plate.StatusInUse {
			return plate.Plate{}, ErrInvalidState
		}
		if p.CurrentJobID != jobID {
			return plate.Plate{}, ErrJobMismatch
		}

		p.TotalImpressions += usedImpressions
		p.CurrentJobID = ""
		if p.TotalImpressions >= p.MaxImpressions {
			p.Status = plate.StatusPendingScrap
		} else {
			p.Status = plate.StatusPendingCleaning
		}
		return p, nil
	})
}

func (s *Service) Clean(id string) (plate.Plate, error) {
	return s.store.Update(id, func(p plate.Plate) (plate.Plate, error) {
		if p.Status != plate.StatusPendingCleaning {
			return plate.Plate{}, ErrInvalidState
		}
		if p.TotalImpressions >= p.MaxImpressions {
			p.Status = plate.StatusPendingScrap
		} else {
			p.Status = plate.StatusAvailable
		}
		p.CurrentJobID = ""
		return p, nil
	})
}

func (s *Service) Scrap(id string) (plate.Plate, error) {
	return s.store.Update(id, func(p plate.Plate) (plate.Plate, error) {
		switch p.Status {
		case plate.StatusAvailable, plate.StatusPendingCleaning, plate.StatusPendingScrap:
			p.Status = plate.StatusScrapped
			p.CurrentJobID = ""
			return p, nil
		case plate.StatusScrapped:
			return plate.Plate{}, ErrInvalidState
		default:
			return plate.Plate{}, ErrAlreadyOccupied
		}
	})
}

func (s *Service) AvailablePlates() []plate.Plate {
	all := s.store.List()
	out := make([]plate.Plate, 0)
	for _, p := range all {
		if p.Status == plate.StatusAvailable {
			out = append(out, p)
		}
	}
	return out
}

func (s *Service) GetPlate(id string) (plate.Plate, error) {
	p, ok := s.store.Get(id)
	if !ok {
		return plate.Plate{}, ErrNotFound
	}
	return p, nil
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
