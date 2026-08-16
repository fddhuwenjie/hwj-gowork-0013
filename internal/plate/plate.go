package plate

import (
	"errors"
	"time"
)

type Status string

const (
	StatusAvailable      Status = "available"
	StatusAssigned       Status = "assigned"
	StatusInUse          Status = "in_use"
	StatusPendingCleaning Status = "pending_cleaning"
	StatusPendingScrap   Status = "pending_scrap"
	StatusScrapped       Status = "scrapped"
)

type Plate struct {
	ID               string    `json:"id"`
	Code             string    `json:"code"`
	Status           Status    `json:"status"`
	CurrentJobID     string    `json:"current_job_id,omitempty"`
	TotalImpressions int       `json:"total_impressions"`
	MaxImpressions   int       `json:"max_impressions"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

var ErrNotFound = errors.New("plate not found")
