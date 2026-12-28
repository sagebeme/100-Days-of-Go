package grpc

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/sagebeme/100-Days-of-Go/phase-7-production/day-080-grpc/seatpb"
)

// newSeats returns a seat server with one small trip.
func newSeats() *Server {
	return NewServer(&seatpb.Trip{Id: "111-0800", Route: "111 Railways to Ngong", Departs: "08:00", Seats: 3})
}

// serve runs srv as a separate gRPC service in memory. stop switches the service off, as
// a crash or a bad deploy would.
func serve(tb testing.TB, srv seatpb.SeatServiceServer) (conn *grpc.ClientConn, stop func()) {
	tb.Helper()
	lis := bufconn.Listen(1 << 20)
	gs := grpc.NewServer()
	seatpb.RegisterSeatServiceServer(gs, srv)
	go gs.Serve(lis)
	tb.Cleanup(gs.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { conn.Close() })
	return conn, gs.Stop
}

// bothWays returns the same seats kept in this program and kept by a separate service.
func bothWays(tb testing.TB) map[string]SeatKeeper {
	conn, _ := serve(tb, newSeats())
	return map[string]SeatKeeper{
		"one program":      NewLocalSeats(newSeats()),
		"separate service": NewClient(conn, time.Second),
	}
}

// The Desk must behave the same whichever way the seats are kept.
func TestDeskBothWays(t *testing.T) {
	for name, seats := range bothWays(t) {
		t.Run(name, func(t *testing.T) {
			desk := NewDesk(seats)
			want := Receipt{BookingID: "B1", TripID: "111-0800", Phone: "0712345678", Seat: 2}
			got, err := desk.Sell(ctx(t), "111-0800", 2, "0712345678")
			if err != nil || got != want {
				t.Errorf("Sell(seat 2) = %+v, %v, want %+v", got, err, want)
			}
			if free, err := seats.SeatsFree(ctx(t), "111-0800"); err != nil || free != 2 {
				t.Errorf("SeatsFree after one sale = %d, %v, want 2", free, err)
			}

			if _, err := desk.Sell(ctx(t), "111-0800", 2, "0722000111"); !errors.Is(err, ErrSeatTaken) {
				t.Errorf("Sell(taken seat) = %v, want ErrSeatTaken", err)
			}
			if _, err := desk.Sell(ctx(t), "999-0000", 1, "0722000111"); !errors.Is(err, ErrNoTrip) {
				t.Errorf("Sell(unknown trip) = %v, want ErrNoTrip", err)
			}
			if _, err := desk.Sell(ctx(t), "111-0800", 99, "0722000111"); status.Code(err) != codes.InvalidArgument {
				t.Errorf("Sell(seat 99) = %v, want the InvalidArgument status passed through", err)
			}
			if _, err := seats.SeatsFree(ctx(t), "999-0000"); !errors.Is(err, ErrNoTrip) {
				t.Errorf("SeatsFree(unknown trip) = %v, want ErrNoTrip", err)
			}
			if got := desk.Receipts(); !slices.Equal(got, []Receipt{want}) {
				t.Errorf("Receipts = %+v, want only the one sale that worked", got)
			}
		})
	}
}

// With the seat service off, the Desk can't sell, but it says so quickly and can still
// show the receipts it already has.
func TestDeskSeatServiceDown(t *testing.T) {
	conn, stop := serve(t, newSeats())
	desk := NewDesk(NewClient(conn, time.Second))
	if _, err := desk.Sell(ctx(t), "111-0800", 1, "0712345678"); err != nil {
		t.Fatalf("Sell with the service up = %v", err)
	}

	stop()
	if _, err := desk.Sell(ctx(t), "111-0800", 2, "0722000111"); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("Sell with the service down = %v, want ErrNoAnswer", err)
	}
	if n := len(desk.Receipts()); n != 1 {
		t.Errorf("%d receipts with the service down, want the 1 from before", n)
	}
}

// slowSeats books the seat, then answers too late: the caller has already given up.
type slowSeats struct {
	*Server
}

func (s slowSeats) BookSeat(ctx context.Context, req *seatpb.BookSeatRequest) (*seatpb.Booking, error) {
	b, err := s.Server.BookSeat(ctx, req)
	if err == nil {
		<-ctx.Done()
	}
	return b, err
}

// The awkward one: the seat is booked, but the Desk never hears about it. One program
// can't get into this state.
func TestDeskAnswerTooLate(t *testing.T) {
	srv := newSeats()
	conn, _ := serve(t, slowSeats{srv})
	desk := NewDesk(NewClient(conn, 300*time.Millisecond))

	if _, err := desk.Sell(ctx(t), "111-0800", 2, "0712345678"); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("Sell with a late answer = %v, want ErrNoAnswer", err)
	}
	if n := len(desk.Receipts()); n != 0 {
		t.Errorf("%d receipts, want 0: the Desk was never told the seat was booked", n)
	}
	trip, err := srv.GetTrip(ctx(t), &seatpb.GetTripRequest{TripId: "111-0800"})
	if err != nil || !slices.Equal(trip.GetTaken(), []int32{2}) {
		t.Errorf("Taken = %v, %v, want [2]: the service did book it", trip.GetTaken(), err)
	}
	// The same passenger tries again and is told that someone has their seat.
	if _, err := desk.Sell(ctx(t), "111-0800", 2, "0712345678"); !errors.Is(err, ErrSeatTaken) {
		t.Errorf("Sell again = %v, want ErrSeatTaken", err)
	}
}

// BenchmarkSeatsFree times the same question asked both ways.
func BenchmarkSeatsFree(b *testing.B) {
	for name, seats := range bothWays(b) {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := seats.SeatsFree(b.Context(), "111-0800"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
