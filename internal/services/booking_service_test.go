package services

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"cinecloud/internal/database"
	"cinecloud/internal/models"
)

func TestCreateBookingAndPreventDuplicateSeat(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	movies := NewMovieService()
	theatres := NewTheatreService()
	service := NewBookingService(db, movies, theatres)
	input := models.BookingInput{
		MovieID: "interstellar", TheatreID: "pvr-nexus", ShowTime: "06:30 PM",
		CustomerName: "Test User", CustomerEmail: "test@example.com",
		CustomerPhone: "1234567890", Seats: []string{"A1", "A2"},
	}

	booking, err := service.Create(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if booking.BookingID == "" || booking.TotalAmount != 540 {
		t.Fatalf("unexpected booking: %+v", booking)
	}

	input.CustomerEmail = "other@example.com"
	input.Seats = []string{"A2"}
	_, err = service.Create(context.Background(), input)
	if !errors.Is(err, ErrSeatBooked) {
		t.Fatalf("expected ErrSeatBooked, got %v", err)
	}
}

func TestNormalizeSeats(t *testing.T) {
	seats, err := NormalizeSeats([]string{"b2,A1", "B2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 2 || seats[0] != "A1" || seats[1] != "B2" {
		t.Fatalf("unexpected seats: %#v", seats)
	}

	if _, err := NormalizeSeats([]string{"A1", "A2", "A3", "A4", "A5"}); !errors.Is(err, ErrInvalidSeats) {
		t.Fatalf("expected ErrInvalidSeats, got %v", err)
	}
}

func TestValidateCustomer(t *testing.T) {
	valid := models.BookingInput{
		CustomerName: "Karan Reju", CustomerEmail: "karan@example.com",
		CustomerPhone: "+91 98765 43210",
	}
	if err := validateCustomer(valid); err != nil {
		t.Fatalf("valid customer rejected: %v", err)
	}

	invalid := valid
	invalid.CustomerEmail = "not-an-email"
	if !errors.Is(validateCustomer(invalid), ErrInvalidCustomer) {
		t.Fatal("expected invalid email to be rejected")
	}
}
