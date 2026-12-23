package grpc

import (
	"context"
	"errors"
	"slices"
	"sync"
)

// SeatKeeper is all a Desk needs from whoever looks after the seats. Two types fit it:
// LocalSeats (same program) and Client (another program, over the network).
type SeatKeeper interface {
	SeatsFree(ctx context.Context, tripID string) (int, error)
	Book(ctx context.Context, tripID string, seat int, phone string) (string, error)
}

// LocalSeats keeps the seats inside this program. It calls the Server's methods as
// ordinary Go functions: no connection, no timeout, nothing sent anywhere.
type LocalSeats struct {
	srv *Server
}

// NewLocalSeats returns a LocalSeats that sells srv's seats.
func NewLocalSeats(srv *Server) *LocalSeats {
	return &LocalSeats{srv: srv}
}

// SeatsFree returns how many seats are left on a trip, or ErrNoTrip.
func (l *LocalSeats) SeatsFree(ctx context.Context, tripID string) (int, error) {
	// Your code here
	return 0, nil
}

// Book books a seat and returns the booking ID, with the same errors as Client.Book.
func (l *LocalSeats) Book(ctx context.Context, tripID string, seat int, phone string) (string, error) {
	// Your code here
	return "", nil
}

// ErrNoAnswer means the seat keeper couldn't be reached or didn't answer in time. The
// seat may or may not be booked: the Desk can't tell.
var ErrNoAnswer = errors.New("no answer about the seat")

// Receipt is the Desk's own record of one seat sold.
type Receipt struct {
	BookingID, TripID, Phone string
	Seat                     int
}

// Desk sells seats and keeps the receipts. It doesn't know which kind of SeatKeeper it has.
type Desk struct {
	seats SeatKeeper

	mu       sync.Mutex
	receipts []Receipt
}

// NewDesk returns a Desk with no receipts that sells the seats kept by seats.
func NewDesk(seats SeatKeeper) *Desk {
	return &Desk{seats: seats}
}

// Receipts returns a copy of every receipt, oldest first. It never asks the SeatKeeper.
func (d *Desk) Receipts() []Receipt {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.receipts)
}

// Sell books the seat, then saves and returns a receipt. If the booking fails there is no
// receipt. codes.Unavailable and codes.DeadlineExceeded come back wrapped in ErrNoAnswer;
// every other error comes back as it is.
func (d *Desk) Sell(ctx context.Context, tripID string, seat int, phone string) (Receipt, error) {
	// Your code here
	return Receipt{}, nil
}
