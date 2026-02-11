package entity

import (
	"time"

	"github.com/google/uuid"
)

// Dealer represents a workshop branch/dealer.
type Dealer struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address,omitempty"`
	Phone     string     `json:"phone,omitempty"`
	Email     string     `json:"email,omitempty"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// Mechanic represents a mechanic working at a dealer.
type Mechanic struct {
	ID             uuid.UUID  `json:"id"`
	DealerID       uuid.UUID  `json:"dealer_id"`
	Name           string     `json:"name"`
	Phone          string     `json:"phone,omitempty"`
	Specialization string     `json:"specialization,omitempty"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`

	// Relations (populated when needed)
	Dealer *Dealer `json:"dealer,omitempty"`
}
