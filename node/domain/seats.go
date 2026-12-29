package domain

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// SeatStatus defines the valid lifecycle states of an event seat.
type SeatStatus string

const (
	StatusAvailable SeatStatus = "AVAILABLE"
	StatusHeld      SeatStatus = "HELD"
	StatusBooked    SeatStatus = "BOOKED"
)

// Seat represents a single event seat along with its current reservation or booking metadata.
type Seat struct {
	ID            string     `json:"id"`
	Status        SeatStatus `json:"status"`
	HolderID      string     `json:"holder_id,omitempty"`
	HoldID        string     `json:"hold_id,omitempty"`
	HoldExpiresAt int64      `json:"hold_expires_at,omitempty"` // Unix timestamp in milliseconds
}

// SeatStore manages thread-safe in-memory seat states, hold expirations, and idempotent payment tracking.
type SeatStore struct {
	mu                sync.RWMutex
	seats             map[string]*Seat
	seatOrder         []string // Preserves A1..A10 display order for the dashboard
	holdTTL           time.Duration
	processedPayments map[string]string // Maps IdempotencyKey -> SeatID to prevent double-charging
}

// NewSeatStore initializes seats A1 through A10 as AVAILABLE with a configurable temporary hold duration.
func NewSeatStore(holdTTL time.Duration) *SeatStore {
	if holdTTL <= 0 {
		holdTTL = 30 * time.Second
	}

	store := &SeatStore{
		seats:             make(map[string]*Seat, 10),
		seatOrder:         make([]string, 0, 10),
		holdTTL:           holdTTL,
		processedPayments: make(map[string]string),
	}

	for i := 1; i <= 10; i++ {
		id := fmt.Sprintf("A%d", i)
		store.seats[id] = &Seat{
			ID:     id,
			Status: StatusAvailable,
		}
		store.seatOrder = append(store.seatOrder, id)
	}

	return store
}

// expireIfNeeded releases a HELD seat back to AVAILABLE if its hold timer has elapsed.
// Caller must hold the write lock (s.mu.Lock) before calling this helper.
func (s *SeatStore) expireIfNeeded(seat *Seat, now time.Time) {
	if seat.Status == StatusHeld && now.UnixMilli() > seat.HoldExpiresAt {
		seat.Status = StatusAvailable
		seat.HolderID = ""
		seat.HoldID = ""
		seat.HoldExpiresAt = 0
	}
}

// GetAllSeats returns a snapshot list of all seats (A1..A10), automatically releasing any expired holds.
func (s *SeatStore) GetAllSeats() []Seat {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	result := make([]Seat, 0, len(s.seatOrder))
	for _, id := range s.seatOrder {
		seat := s.seats[id]
		s.expireIfNeeded(seat, now)
		result = append(result, *seat) // Return a value copy to prevent external mutation
	}
	return result
}

// HoldSeat transitions an AVAILABLE seat to HELD for a user and generates a unique HoldID.
func (s *SeatStore) HoldSeat(seatID, userID string) (Seat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	seat, exists := s.seats[seatID]
	if !exists {
		return Seat{}, fmt.Errorf("seat %s not found", seatID)
	}

	now := time.Now()
	s.expireIfNeeded(seat, now)

	if seat.Status != StatusAvailable {
		return *seat, fmt.Errorf("seat %s is currently %s", seatID, seat.Status)
	}

	seat.Status = StatusHeld
	seat.HolderID = userID
	seat.HoldID = fmt.Sprintf("hold-%s-%d", seatID, now.UnixMilli())
	seat.HoldExpiresAt = now.Add(s.holdTTL).UnixMilli()

	return *seat, nil
}

// ConfirmPayment validates an active hold and transitions the seat from HELD to BOOKED.
// Duplicate requests sharing the same idempotencyKey safely return the existing booked seat.
func (s *SeatStore) ConfirmPayment(holdID, userID, idempotencyKey string) (Seat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Idempotency check: return cached result if this payment key was already processed
	if idempotencyKey != "" {
		if existingSeatID, alreadyDone := s.processedPayments[idempotencyKey]; alreadyDone {
			if seat, ok := s.seats[existingSeatID]; ok {
				return *seat, nil
			}
		}
	}

	// 2. Locate the seat matching the given HoldID
	var target *Seat
	for _, seat := range s.seats {
		if seat.HoldID == holdID {
			target = seat
			break
		}
	}
	if target == nil {
		return Seat{}, errors.New("invalid or unknown hold_id")
	}

	// 3. Check if the hold expired before payment arrived
	now := time.Now()
	s.expireIfNeeded(target, now)
	if target.Status != StatusHeld {
		return *target, errors.New("seat hold has expired or is no longer active")
	}

	// 4. Verify the paying user matches the user who placed the hold
	if target.HolderID != userID {
		return *target, errors.New("user_id does not match seat holder")
	}

	// 5. Finalize booking and record the idempotency key
	target.Status = StatusBooked
	target.HoldExpiresAt = 0
	if idempotencyKey != "" {
		s.processedPayments[idempotencyKey] = target.ID
	}

	return *target, nil
}