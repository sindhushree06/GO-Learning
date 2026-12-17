package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// -------------------- ENTITIES --------------------

type Movie struct {
	ID       int
	Name     string
	Duration int
}

type Theatre struct {
	ID        int
	Name      string
	Location  string
	ScreenIDs []int
}

type Screen struct {
	ID        int
	TheatreID int
	SeatIDs   []int
}

type Seat struct {
	ID       int
	Number   string
	Category string
	Price    int
}

type Show struct {
	ID          int
	MovieID     int
	ScreenID    int
	ShowTime    time.Time
	BookedSeats map[int]bool
}

type Booking struct {
	ID      int
	UserID  int
	ShowID  int
	SeatIDs []int
	Amount  int
	Status  string
}

const (
	BookingConfirmed = "CONFIRMED"
	BookingCancelled = "CANCELLED"
)

// -------------------- MAIN SYSTEM --------------------

type MovieTicketBookingSystem struct {
	mu sync.Mutex

	movies   map[int]*Movie
	theatres map[int]*Theatre
	screens  map[int]*Screen
	seats    map[int]*Seat
	shows    map[int]*Show
	bookings map[int]*Booking

	nextBookingID int
}

// -------------------- CONSTRUCTOR --------------------

func NewMovieTicketBookingSystem() *MovieTicketBookingSystem {
	return &MovieTicketBookingSystem{
		movies:        make(map[int]*Movie),
		theatres:      make(map[int]*Theatre),
		screens:       make(map[int]*Screen),
		seats:         make(map[int]*Seat),
		shows:         make(map[int]*Show),
		bookings:      make(map[int]*Booking),
		nextBookingID: 1,
	}
}

// -------------------- ADD MOVIE --------------------

func (s *MovieTicketBookingSystem) AddMovie(movie *Movie) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if movie == nil {
		return errors.New("invalid movie")
	}

	if _, exists := s.movies[movie.ID]; exists {
		return errors.New("movie already exists")
	}

	s.movies[movie.ID] = movie

	return nil
}

// -------------------- ADD THEATRE --------------------

func (s *MovieTicketBookingSystem) AddTheatre(theatre *Theatre) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if theatre == nil {
		return errors.New("invalid theatre")
	}

	if _, exists := s.theatres[theatre.ID]; exists {
		return errors.New("theatre already exists")
	}

	s.theatres[theatre.ID] = theatre

	return nil
}

// -------------------- ADD SCREEN --------------------

func (s *MovieTicketBookingSystem) AddScreen(screen *Screen) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if screen == nil {
		return errors.New("invalid screen")
	}

	if _, exists := s.screens[screen.ID]; exists {
		return errors.New("screen already exists")
	}

	theatre, exists := s.theatres[screen.TheatreID]
	if !exists {
		return errors.New("theatre does not exist")
	}

	s.screens[screen.ID] = screen

	theatre.ScreenIDs = append(theatre.ScreenIDs, screen.ID)

	return nil
}

// -------------------- ADD SEAT --------------------

func (s *MovieTicketBookingSystem) AddSeat(
	seat *Seat,
	screenID int,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if seat == nil {
		return errors.New("invalid seat")
	}

	if _, exists := s.seats[seat.ID]; exists {
		return errors.New("seat already exists")
	}

	screen, exists := s.screens[screenID]
	if !exists {
		return errors.New("screen does not exist")
	}

	s.seats[seat.ID] = seat

	screen.SeatIDs = append(screen.SeatIDs, seat.ID)

	return nil
}

// -------------------- ADD SHOW --------------------

func (s *MovieTicketBookingSystem) AddShow(show *Show) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if show == nil {
		return errors.New("invalid show")
	}

	if _, exists := s.shows[show.ID]; exists {
		return errors.New("show already exists")
	}

	if _, exists := s.movies[show.MovieID]; !exists {
		return errors.New("movie does not exist")
	}

	if _, exists := s.screens[show.ScreenID]; !exists {
		return errors.New("screen does not exist")
	}

	show.BookedSeats = make(map[int]bool)

	s.shows[show.ID] = show

	return nil
}

// -------------------- GET SHOWS FOR A MOVIE --------------------

func (s *MovieTicketBookingSystem) GetShowsByMovie(
	movieID int,
) ([]*Show, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.movies[movieID]; !exists {
		return nil, errors.New("movie does not exist")
	}

	var result []*Show

	for _, show := range s.shows {
		if show.MovieID == movieID {
			result = append(result, show)
		}
	}

	return result, nil
}

// -------------------- GET AVAILABLE SEATS --------------------

func (s *MovieTicketBookingSystem) GetAvailableSeats(
	showID int,
) ([]*Seat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	show, exists := s.shows[showID]
	if !exists {
		return nil, errors.New("show does not exist")
	}

	screen := s.screens[show.ScreenID]

	var availableSeats []*Seat

	for _, seatID := range screen.SeatIDs {
		if !show.BookedSeats[seatID] {
			availableSeats = append(
				availableSeats,
				s.seats[seatID],
			)
		}
	}

	return availableSeats, nil
}

// -------------------- BOOK SEATS --------------------

func (s *MovieTicketBookingSystem) BookSeats(
	showID int,
	seatIDs []int,
	userID int,
) (*Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Validate show.
	show, exists := s.shows[showID]
	if !exists {
		return nil, errors.New("show does not exist")
	}

	// 2. Validate selected seats.
	if len(seatIDs) == 0 {
		return nil, errors.New("please select at least one seat")
	}

	screen := s.screens[show.ScreenID]

	totalAmount := 0
	selectedSeats := make(map[int]bool)

	for _, seatID := range seatIDs {

		// Prevent duplicate seat selection.
		if selectedSeats[seatID] {
			return nil, errors.New("duplicate seat selected")
		}

		selectedSeats[seatID] = true

		// Check whether seat exists.
		seat, exists := s.seats[seatID]
		if !exists {
			return nil, errors.New("seat does not exist")
		}

		// Check whether seat belongs to this screen.
		found := false

		for _, screenSeatID := range screen.SeatIDs {
			if screenSeatID == seatID {
				found = true
				break
			}
		}

		if !found {
			return nil, errors.New("seat does not belong to this screen")
		}

		// Check whether seat is already booked.
		if show.BookedSeats[seatID] {
			return nil, errors.New("seat already booked")
		}

		totalAmount += seat.Price
	}

	// 3. Create booking.
	booking := &Booking{
		ID:      s.nextBookingID,
		UserID:  userID,
		ShowID:  showID,
		SeatIDs: append([]int(nil), seatIDs...),
		Amount:  totalAmount,
		Status:  BookingConfirmed,
	}

	// 4. Mark selected seats as booked.
	for _, seatID := range seatIDs {
		show.BookedSeats[seatID] = true
	}

	// 5. Save booking.
	s.bookings[booking.ID] = booking
	s.nextBookingID++

	return booking, nil
}

// -------------------- CANCEL BOOKING --------------------

func (s *MovieTicketBookingSystem) CancelBooking(
	bookingID int,
	userID int,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Find booking.
	booking, exists := s.bookings[bookingID]
	if !exists {
		return errors.New("booking does not exist")
	}

	// 2. Check booking owner.
	if booking.UserID != userID {
		return errors.New("you cannot cancel this booking")
	}

	// 3. Check booking status.
	if booking.Status == BookingCancelled {
		return errors.New("booking already cancelled")
	}

	// 4. Find associated show.
	show := s.shows[booking.ShowID]

	// 5. Release booked seats.
	for _, seatID := range booking.SeatIDs {
		delete(show.BookedSeats, seatID)
	}

	// 6. Update booking status.
	booking.Status = BookingCancelled

	return nil
}

// -------------------- GET BOOKING --------------------

func (s *MovieTicketBookingSystem) GetBooking(
	bookingID int,
) (*Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	booking, exists := s.bookings[bookingID]
	if !exists {
		return nil, errors.New("booking does not exist")
	}

	return booking, nil
}

// -------------------- MAIN --------------------

func main() {

	system := NewMovieTicketBookingSystem()

	// Add movie.
	movie := &Movie{
		ID:       1,
		Name:     "Avengers",
		Duration: 180,
	}

	system.AddMovie(movie)

	// Add theatre.
	theatre := &Theatre{
		ID:       1,
		Name:     "PVR",
		Location: "Bangalore",
	}

	system.AddTheatre(theatre)

	// Add screen.
	screen := &Screen{
		ID:        1,
		TheatreID: 1,
	}

	system.AddScreen(screen)

	// Add seats.
	system.AddSeat(&Seat{
		ID:       1,
		Number:   "A1",
		Category: "Gold",
		Price:    250,
	}, 1)

	system.AddSeat(&Seat{
		ID:       2,
		Number:   "A2",
		Category: "Gold",
		Price:    250,
	}, 1)

	system.AddSeat(&Seat{
		ID:       3,
		Number:   "A3",
		Category: "Silver",
		Price:    150,
	}, 1)

	// Add show.
	show := &Show{
		ID:       101,
		MovieID:  1,
		ScreenID: 1,
		ShowTime: time.Now().Add(time.Hour),
	}

	system.AddShow(show)

	// View available seats.
	availableSeats, err := system.GetAvailableSeats(101)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Available seats:")

	for _, seat := range availableSeats {
		fmt.Println(seat.Number, seat.Price)
	}

	// Book seats A1 and A2.
	booking, err := system.BookSeats(
		101,
		[]int{1, 2},
		1001,
	)

	if err != nil {
		fmt.Println("Booking failed:", err)
		return
	}

	fmt.Println("\nBooking successful")
	fmt.Println("Booking ID:", booking.ID)
	fmt.Println("Total amount:", booking.Amount)
	fmt.Println("Status:", booking.Status)

	// View available seats after booking.
	availableSeats, _ = system.GetAvailableSeats(101)

	fmt.Println("\nAvailable seats after booking:")

	for _, seat := range availableSeats {
		fmt.Println(seat.Number)
	}

	// Cancel booking.
	err = system.CancelBooking(booking.ID, 1001)

	if err != nil {
		fmt.Println("Cancellation failed:", err)
	} else {
		fmt.Println("\nBooking cancelled successfully")
	}

	// View available seats after cancellation.
	availableSeats, _ = system.GetAvailableSeats(101)

	fmt.Println("\nAvailable seats after cancellation:")

	for _, seat := range availableSeats {
		fmt.Println(seat.Number)
	}
}
