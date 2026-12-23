# Day 80: gRPC

## The brief

Twende has split in two. The booking API that phones talk to stays JSON over HTTP, but the seat inventory is now its own service, and the booking API, the conductor's tablet app and the operations screen all call it. Between services, the team wants a strict contract that both sides compile against, fast binary messages, and a way to push seat changes to the operations screen as they happen. That's gRPC. (Whether Twende *should* have split is a fair question. You answer it in "One program or several?" below.)

```
GetTrip   {trip_id: "46K-0730"}                           →  {id: "46K-0730", route: "46K Kencom to Kawangware", seats: 14, taken: [1, 3]}
BookSeat  {trip_id: "46K-0730", seat: 3, phone: "0712…"}  →  {id: "B1", seat: 3}
BookSeat  {trip_id: "46K-0730", seat: 3, phone: "0722…"}  →  error code AlreadyExists "seat 3 is taken"
BookSeat  {trip_id: "46K-0730", seat: 15, …}              →  error code InvalidArgument
GetTrip   {trip_id: "999-0000"}                           →  error code NotFound

WatchSeats {trip_id: "111-0800"}  →  stream: {seat: 0, seats_free: 2}   (now)
                                             {seat: 2, seats_free: 1}   (someone booked seat 2)
                                             {seat: 3, seats_free: 0}   …until the client cancels
```

*Route 46K (Citi Hoppa, Kencom to Kawangware) and 111 (MCA Sacco, Railways to Ngong) are real, checked on [nishukishe.com](https://nishukishe.com/directions) in October 2026; the trip times and seat counts are made up. Routes change, so confirm with the conductor.*

## What you'll use

**Protocol Buffers.** `seatpb/seat.proto` is the contract. A `service` lists the calls; a `message` is a typed record. Each field has a number, and the number, not the name, is what goes over the wire.

```proto
service SeatService {
  rpc GetTrip(GetTripRequest) returns (Trip);
  rpc WatchSeats(WatchSeatsRequest) returns (stream SeatUpdate); // server streaming
}
message Trip {
  string id = 1;
  int32 seats = 4;
  repeated int32 taken = 5; // a list
}
```

Two rules keep old clients working when the contract grows: never reuse or change a field's number, and only add new fields (old code ignores fields it doesn't know). To retire a field, mark it `reserved 6;`.

**Generated code.** `protoc` turns the `.proto` into Go: `seat.pb.go` has a struct per message, and `seat_grpc.pb.go` has a `SeatServiceServer` interface to implement, a `SeatServiceClient` to call, and `RegisterSeatServiceServer`. The generated code is committed, so you don't need `protoc` to do today's work. Read it with `go doc ./phase-7-production/day-080-grpc/seatpb`. Use the getters, `req.GetTripId()`, which are safe on a nil message.

**Status codes, not HTTP codes.** A gRPC error carries a code from `google.golang.org/grpc/codes`. `status.Error(codes.NotFound, "no trip")` makes one; `status.Code(err)` reads it back on the client.

| Situation | Code | HTTP cousin |
|---|---|---|
| bad input | `InvalidArgument` | 400 |
| no such thing | `NotFound` | 404 |
| it already exists | `AlreadyExists` | 409 |
| no or bad credentials | `Unauthenticated` | 401 |
| not allowed | `PermissionDenied` | 403 |
| the caller's deadline passed | `DeadlineExceeded` | 504 |
| the caller cancelled | `Canceled` | 499 (nginx) |

**Deadlines.** A gRPC call carries its context's deadline to the server, which sees it in its own `ctx`. A client without a deadline can wait for ever on a stuck server, so `Client` wraps every call in `context.WithTimeout` ([Day 44](../../phase-4-concurrency/day-044-context-cancel/)).

**Server streaming.** The handler gets a `stream` and calls `stream.Send` as often as it likes; it ends the stream by returning. `stream.Context()` is cancelled when the client goes away. Today's server keeps a buffered channel per watcher, and `BookSeat` sends to each one with a `select` and `default`, so one slow watcher can't block a booking ([Day 43](../../phase-4-concurrency/day-043-select-timeouts/)).

**bufconn.** `google.golang.org/grpc/test/bufconn` is a listener that lives in memory. The tests run a real gRPC server and client over it, with no ports and no network.

**The package name.** The folder is `day-080-grpc`, so the package is `grpc`, and it imports `google.golang.org/grpc`, whose name is also `grpc`. That's allowed: inside the files, `grpc.` means the import. The runnable server in `cmd/seats` imports it as `seats` to keep things readable.

## One program or several?

A **monolith** is one program that does everything: trips, seats, bookings and receipts are packages in the same codebase, and they talk by calling functions. It's built, started and stopped as one thing. **Microservices** are several small programs, each doing one job and looking after its own data, that talk over a network.

"Monolith" isn't an insult. It says how many programs there are, not how messy they are. A monolith with tidy packages is easier to work on than ten tangled services.

**What the split costs.** Once seats live in another program:

- **Calls can fail in new ways.** A function call always comes back, unless your whole program stops. A network call can be refused, be slow, or do the work and lose the answer on the way home. Then the booking API doesn't know if the seat was booked.
- **One transaction no longer covers everything.** One program with one database can save the seat, the booking and the payment together or not at all ([Day 56](../../phase-5-backend/day-056-migrations/)). Two services with a database each can't. You need something like the outbox pattern and workers that are safe to repeat ([Day 79](../day-079-background-jobs/)), and for a moment the two sides can disagree.
- **There's more to run.** Two programs to deploy, watch and wake up for. Following one slow booking through both takes tracing ([Day 81](../day-081-observability/)).
- **There's more to secure.** The call from the booking API to the seat service is a new way in, and [Day 82](../day-082-threat-modelling/) finds that anything inside the network can use it to book seats.

**When to use which.**

| Stay with one program when | Split a part off when |
|---|---|
| the team is small | several teams keep blocking each other's releases |
| you're just starting, or still finding out what the app should do | one part needs far more computers than the rest |
| some data, money above all, must be saved together or not at all | one part must keep working when another breaks |

A rule of thumb: **start with one tidy program, and split off a part only when you can name the problem the split solves.** "It's more modern" isn't a problem. "The seat team waits a week for the payments team before every release" is.

**Four decisions from Twende:**

- **Taking a booking and marking it paid: one program. Splitting here would be a mistake.** The seat, the booking and the payment record belong in one transaction. Put payments in their own service and you can have a passenger who has paid and has no seat, and code whose only job is finding and refunding them. M-Pesa is already somebody else's system, so you have one gap like that to manage. Don't add a second.
- **Sending SMSes: a good first part to split off.** The gateway is slow and sometimes down, and bookings must go on without it. With the jobs in an outbox table, the worker can be its own program, and if it stops, the SMSes wait.
- **The trip list at 7 am: not a reason to split.** It's a lot of reading, so cache it ([Day 78](../day-078-caching/)) and run more copies of the same program ([Day 77](../day-077-system-design-basics/)). Split it off only if you measure that it needs far more computers than everything else.
- **The seat service: not justified by what we know.** Three apps need the seats, but three apps can call one program, and one Go program can serve JSON to phones and gRPC to the tablet. The brief names no problem that the split solves. It would be a fair choice if, say, conductors had to keep selling seats at the stage while the booking API was down, or a separate team owned the seats. We split it here because you need two programs to learn gRPC, and that's a reason for a lesson, not for a business. [Day 84](../day-084-hardened-service/)'s booking API keeps trips and seats in one program.

This isn't settled science. Martin Fowler, who argues for starting with one program, calls advice on it tentative, and he reports the other side too: starting with services gets a team used to working that way early.

## Why it matters at work

Most companies with more than a handful of services talk gRPC (or something very like it) between them, and the `.proto` file becomes the most reviewed file in the repo. Reviewers check that field numbers never change, that errors use the right status code (clients retry `Unavailable` but not `InvalidArgument`), and that every client call has a deadline, because one service with no timeouts can hang every service that calls it. Streaming handlers are where goroutines leak: a handler that doesn't watch `stream.Context()` keeps running after the client has gone. Your test for "the watcher is removed after cancel" is the kind of test that catches that.

## Steps

1. Read `seatpb/seat.proto`, then skim `seatpb/seat_grpc.pb.go` for the `SeatServiceServer` interface. You implement those three methods.
2. Open `starter/seats.go`. `Server`, `NewServer`, the errors, `Client` and `NewClient` are given.
3. Write `GetTrip`. Empty ID: `InvalidArgument`. Under the lock, an unknown trip is `NotFound`. Build `Taken` from the map's keys and sort it with `slices.Sort`.
4. Write `BookSeat`. Check the inputs, then under the lock: `NotFound`, `InvalidArgument` for a seat outside `1..seats`, `AlreadyExists` for a taken one. Record the booking, count it for the `B1`, `B2` ID, and send a `SeatUpdate` to each watcher of that trip without blocking.
5. Write `WatchSeats`. Under the lock, look up the trip (`NotFound`), work out seats free, and register a buffered channel in `s.watchers[tripID]`. Unlock. `defer` removing the channel. Send the first update with seat 0, then loop: `select` on `stream.Context().Done()` (return nil) and the channel (`stream.Send`).
6. Write `translate`, then `SeatsFree` and `Book` on `Client`: a `context.WithTimeout` for each call, the generated client, and `translate` on errors.
7. Run the tests from the repo root. `-skip TestDesk` leaves out the tests for the exercise further down:

```bash
go test -race -skip TestDesk ./phase-7-production/day-080-grpc/starter
```

8. Run the real server and call it. Install [grpcurl](https://github.com/fullstorydev/grpcurl), then:

```bash
go run ./phase-7-production/day-080-grpc/starter/cmd/seats
grpcurl -plaintext -d '{"trip_id":"46K-0730"}' localhost:50051 twende.seats.v1.SeatService/GetTrip
```

**Changing the contract.** If you edit `seat.proto`, regenerate the Go code. Install the two Go plugins, and `protoc` itself from the [protobuf releases page](https://github.com/protocolbuffers/protobuf/releases) (unzip it and put its `bin` on your `PATH`). Then from the repo root:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
protoc -I phase-7-production/day-080-grpc/seatpb \
  --go_out=. --go_opt=module=github.com/sagebeme/100-Days-of-Go \
  --go-grpc_out=. --go-grpc_opt=module=github.com/sagebeme/100-Days-of-Go \
  seat.proto
```

The committed files were made with protoc 33.1 and those two plugin versions.

## The exercise: one desk, both ways

Build the same small booking feature twice, first with the seats in the same program and then with the seats in a separate service, and compare. A `Desk` sells a seat and keeps a receipt. It asks a `SeatKeeper` for the seat, and two types fit that interface ([Day 16](../../phase-2-modelling/day-016-payment-methods/)):

```
one program        Desk ──function call──▶ LocalSeats ──function call──▶ Server
separate service   Desk ──function call──▶ Client ─────── gRPC ───────▶ Server
```

You've already written `Client` and `Server`, so finish the steps above first.

1. Open `starter/booking.go`. The interface, the types, `NewLocalSeats`, `NewDesk` and `Receipts` are given.
2. Write `SeatsFree` and `Book` on `LocalSeats`. Call `l.srv.GetTrip` and `l.srv.BookSeat` directly: they're ordinary methods. Pass errors through `translate`, as `Client` does. (A program that was never split wouldn't need the protobuf types. We reuse them so that both ways share the same seat rules.)
3. Write `Sell`. Book the seat, and save a receipt only if that worked. When `status.Code(err)` is `codes.Unavailable` or `codes.DeadlineExceeded`, return an error that wraps `ErrNoAnswer`. Return any other error as it is.
4. Run all of today's tests:

```bash
go test -race ./phase-7-production/day-080-grpc/starter
```

`TestDeskBothWays` runs the same checks against both. `TestDeskSeatServiceDown` switches the seat service off: the desk can't sell, but it says so and can still show old receipts. In `TestDeskAnswerTooLate` the service books the seat but answers after the deadline. The desk has no receipt, the seat is gone, and when the passenger tries again they hear that someone has their seat. gRPC's own docs warn about this: `DeadlineExceeded` can come back even when the work was done.

5. Time the same question asked both ways:

```bash
go test -run '^$' -bench SeatsFree ./phase-7-production/day-080-grpc/starter
```

On one busy laptop the function call took about 1 microsecond and the gRPC call about 290, and that was with both ends in the same process and no real network. Your numbers will differ. The gap is the point. One such call per booking is nothing; a page that makes fifty of them, one after another, over a real network is slow.

6. Compare. Answer these for each way before you open the answers: Which errors can `Sell` return? What can still work when the seats part breaks? Could the seat and the receipt be saved together or not at all? How many programs do you deploy to change a seat rule?

<details>
<summary>Answers</summary>

| | One program | Separate service |
|---|---|---|
| Errors from `Sell` | taken, no such trip, bad seat | the same, plus "no answer", which leaves you not knowing |
| When the seats part breaks | a crash takes the whole desk down | the desk still shows receipts, but can't sell |
| Seat and receipt saved together | yes, in one database transaction | no: it needs an outbox, or a way to ask "did my booking go through?" |
| To change a seat rule | deploy one program | deploy the seat service, and the desk too if the contract changes |

The split bought one thing, receipts that survive a broken seat service, and charged for it in every other row. That's a good deal only if you needed that one thing.

</details>

**If you want more.** Fix the late answer. Add a `request_id` field to `BookSeatRequest` with a new number, have the desk send the same ID when it retries, and have the server return the first booking again when it sees an ID it knows. It's Day 79's deduplication by key, across a network.

**If a test fails:**

- **`Sell(seat 2) = {...}, <nil>` with an empty receipt**: `Sell` still has the starter body, or it returns `Receipt{}` on success.
- **`Sell(taken seat) = rpc error: code = AlreadyExists`, want `ErrSeatTaken`**: `LocalSeats` returned the server's error as it was. Pass it through `translate`.
- **`Sell with the service down = rpc error: code = Unavailable`, want `ErrNoAnswer`**: wrap it, for example `fmt.Errorf("%w: %w", ErrNoAnswer, err)`.
- **Stuck?** Read `solution/booking.go` once, close it, then write your own version.

**Read more.** Martin Fowler: [Monolith First](https://martinfowler.com/bliki/MonolithFirst.html), [Microservice Premium](https://martinfowler.com/bliki/MicroservicePremium.html) and [Microservice Trade-Offs](https://martinfowler.com/articles/microservice-trade-offs.html). Chris Richardson: [Monolithic Architecture](https://microservices.io/patterns/monolithic.html) and [Database per Service](https://microservices.io/patterns/data/database-per-service.html). gRPC docs: [Deadlines](https://grpc.io/docs/guides/deadlines/) and [Status Codes](https://grpc.io/docs/guides/status-codes/).

## The kata: Top Routes

Keep running seat totals per route from a stream of bookings and answer "top k" queries with a min-heap. It's the classic top-k interview question, and what the operations screen fed by `WatchSeats` would show. Instructions are in `kata/README.md`. Judge it with:

```bash
go run ./tools/kata 80
```

## When you're stuck

- **`code = Unimplemented desc = GetTrip is not written yet`**: that method still has the starter body.
- **`GetTrip("") code = NotFound, want InvalidArgument`**: check for an empty ID before looking the trip up.
- **`code = Unknown`** where you wanted another code: you returned a plain `errors.New` or `fmt.Errorf`. Use `status.Error(codes.X, "...")` or `status.Errorf`.
- **`Taken = [3 1]`**: map order is random. Sort the slice.
- **`TestWatchSeats` hangs until the 2 s deadline, then fails on `Recv`**: the update never reached the stream. Check you register the channel under the trip's ID, that `BookSeat` sends to the watchers of `t.id`, and that the first message is sent.
- **`1 watchers still registered after the client cancelled`**: the `defer` that deletes the channel is missing, or your loop never looks at `stream.Context().Done()`.
- **`SeatsFree against a hung server = <nil>`** or the test takes seconds: the client call has no timeout. Wrap it in `context.WithTimeout(ctx, c.timeout)` and `defer cancel()`.
- **`Book(taken) = rpc error: code = AlreadyExists`, want `ErrSeatTaken`**: pass client errors through `translate`.
- **Still stuck?** Open `solution/seats.go`, read it once, close it, then write your own version from memory.
