package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinecloud/internal/models"
)

var (
	ErrInvalidSeats    = errors.New("select between 1 and 4 valid seats")
	ErrSeatBooked      = errors.New("one or more selected seats have already been booked")
	ErrInvalidCustomer = errors.New("enter a valid name, email address, and phone number")
	seatPattern        = regexp.MustCompile(`^[A-E][1-8]$`)
	phonePattern       = regexp.MustCompile(`^[0-9+() -]{7,24}$`)
)

type BookingService struct {
	db       *sql.DB
	movies   *MovieService
	theatres *TheatreService
}

func NewBookingService(db *sql.DB, movies *MovieService, theatres *TheatreService) *BookingService {
	return &BookingService{db: db, movies: movies, theatres: theatres}
}

func (s *BookingService) BookedSeats(ctx context.Context, movieID, theatreName, showTime string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT seats FROM bookings
		WHERE movie_id = ? AND theatre_name = ? AND show_time = ? AND status = 'CONFIRMED'`,
		movieID, theatreName, showTime)
	if err != nil {
		return nil, fmt.Errorf("query booked seats: %w", err)
	}
	defer rows.Close()

	booked := make(map[string]bool)
	for rows.Next() {
		var seats string
		if err := rows.Scan(&seats); err != nil {
			return nil, fmt.Errorf("scan booked seats: %w", err)
		}
		for _, seat := range strings.Split(seats, ",") {
			booked[strings.TrimSpace(seat)] = true
		}
	}
	return booked, rows.Err()
}

func (s *BookingService) Create(ctx context.Context, input models.BookingInput) (models.Booking, error) {
	seats, err := NormalizeSeats(input.Seats)
	if err != nil {
		return models.Booking{}, err
	}
	if err := validateCustomer(input); err != nil {
		return models.Booking{}, err
	}
	movie, ok := s.movies.ByID(input.MovieID)
	if !ok {
		return models.Booking{}, errors.New("invalid movie")
	}
	theatre, ok := s.theatres.ByID(input.TheatreID)
	if !ok {
		return models.Booking{}, errors.New("invalid theatre")
	}
	if !s.theatres.ValidShowTime(input.ShowTime) {
		return models.Booking{}, errors.New("invalid show time")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Booking{}, fmt.Errorf("begin booking: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT seats FROM bookings
		WHERE movie_id = ? AND theatre_name = ? AND show_time = ? AND status = 'CONFIRMED'`,
		movie.ID, theatre.Name, input.ShowTime)
	if err != nil {
		return models.Booking{}, fmt.Errorf("recheck seats: %w", err)
	}
	booked := make(map[string]bool)
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			rows.Close()
			return models.Booking{}, fmt.Errorf("scan seat recheck: %w", err)
		}
		for _, seat := range strings.Split(value, ",") {
			booked[strings.TrimSpace(seat)] = true
		}
	}
	if err := rows.Close(); err != nil {
		return models.Booking{}, fmt.Errorf("close seat recheck: %w", err)
	}
	for _, seat := range seats {
		if booked[seat] {
			return models.Booking{}, ErrSeatBooked
		}
	}

	bookingID, err := nextBookingID(ctx, tx)
	if err != nil {
		return models.Booking{}, err
	}
	ticketAmount := len(seats) * models.SeatPrice
	booking := models.Booking{
		BookingID: bookingID, MovieID: movie.ID, MovieTitle: movie.Title,
		TheatreName: theatre.Name, ScreenName: theatre.Screen, ShowTime: input.ShowTime,
		CustomerName: strings.TrimSpace(input.CustomerName), CustomerEmail: strings.TrimSpace(input.CustomerEmail),
		CustomerPhone: strings.TrimSpace(input.CustomerPhone), Seats: strings.Join(seats, ","),
		SeatCount: len(seats), TicketAmount: ticketAmount, ConvenienceFee: models.ConvenienceFee,
		TotalAmount: ticketAmount + models.ConvenienceFee, Status: "CONFIRMED",
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO bookings (
			booking_id, movie_id, movie_title, theatre_name, screen_name, show_time,
			customer_name, customer_email, customer_phone, seats, seat_count,
			ticket_amount, convenience_fee, total_amount, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		booking.BookingID, booking.MovieID, booking.MovieTitle, booking.TheatreName,
		booking.ScreenName, booking.ShowTime, booking.CustomerName, booking.CustomerEmail,
		booking.CustomerPhone, booking.Seats, booking.SeatCount, booking.TicketAmount,
		booking.ConvenienceFee, booking.TotalAmount, booking.Status)
	if err != nil {
		return models.Booking{}, fmt.Errorf("insert booking: %w", err)
	}
	booking.ID, _ = result.LastInsertId()
	if err := tx.Commit(); err != nil {
		return models.Booking{}, fmt.Errorf("commit booking: %w", err)
	}
	return booking, nil
}

func (s *BookingService) ByBookingID(ctx context.Context, bookingID string) (models.Booking, error) {
	var booking models.Booking
	err := s.db.QueryRowContext(ctx, `
		SELECT id, booking_id, movie_id, movie_title, theatre_name, screen_name, show_time,
			customer_name, customer_email, customer_phone, seats, seat_count, ticket_amount,
			convenience_fee, total_amount, status, created_at
		FROM bookings WHERE booking_id = ?`, bookingID).Scan(
		&booking.ID, &booking.BookingID, &booking.MovieID, &booking.MovieTitle,
		&booking.TheatreName, &booking.ScreenName, &booking.ShowTime, &booking.CustomerName,
		&booking.CustomerEmail, &booking.CustomerPhone, &booking.Seats, &booking.SeatCount,
		&booking.TicketAmount, &booking.ConvenienceFee, &booking.TotalAmount, &booking.Status,
		&booking.CreatedAt,
	)
	if err != nil {
		return models.Booking{}, err
	}
	return booking, nil
}

func NormalizeSeats(input []string) ([]string, error) {
	unique := make(map[string]bool)
	var seats []string
	for _, raw := range input {
		for _, part := range strings.Split(raw, ",") {
			seat := strings.ToUpper(strings.TrimSpace(part))
			if seat == "" || unique[seat] {
				continue
			}
			if !seatPattern.MatchString(seat) {
				return nil, ErrInvalidSeats
			}
			unique[seat] = true
			seats = append(seats, seat)
		}
	}
	if len(seats) < 1 || len(seats) > 4 {
		return nil, ErrInvalidSeats
	}
	sort.Slice(seats, func(i, j int) bool {
		if seats[i][0] == seats[j][0] {
			a, _ := strconv.Atoi(seats[i][1:])
			b, _ := strconv.Atoi(seats[j][1:])
			return a < b
		}
		return seats[i][0] < seats[j][0]
	})
	return seats, nil
}

func nextBookingID(ctx context.Context, tx *sql.Tx) (string, error) {
	year := time.Now().Year()
	prefix := fmt.Sprintf("TKT-%d-", year)
	var maxSequence int
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(CAST(SUBSTR(booking_id, 10) AS INTEGER)), 0)
		FROM bookings WHERE booking_id LIKE ?`, prefix+"%").Scan(&maxSequence)
	if err != nil {
		return "", fmt.Errorf("generate booking id: %w", err)
	}
	return fmt.Sprintf("%s%04d", prefix, maxSequence+1), nil
}

func validateCustomer(input models.BookingInput) error {
	name := strings.TrimSpace(input.CustomerName)
	email := strings.TrimSpace(input.CustomerEmail)
	phone := strings.TrimSpace(input.CustomerPhone)
	if name == "" || len(name) > 100 || len(email) > 254 || !phonePattern.MatchString(phone) {
		return ErrInvalidCustomer
	}
	address, err := mail.ParseAddress(email)
	if err != nil || !strings.EqualFold(address.Address, email) {
		return ErrInvalidCustomer
	}
	return nil
}
