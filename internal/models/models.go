package models

import "time"

const (
	SeatPrice      = 250
	ConvenienceFee = 40
)

type Movie struct {
	ID          string
	Title       string
	Genre       string
	Duration    string
	Rating      string
	PosterURL   string
	Description string
}

type Theatre struct {
	ID     string
	Name   string
	Screen string
}

type Booking struct {
	ID             int64
	BookingID      string
	MovieID        string
	MovieTitle     string
	TheatreName    string
	ScreenName     string
	ShowTime       string
	CustomerName   string
	CustomerEmail  string
	CustomerPhone  string
	Seats          string
	SeatCount      int
	TicketAmount   int
	ConvenienceFee int
	TotalAmount    int
	Status         string
	CreatedAt      time.Time
}

type BookingInput struct {
	MovieID       string
	TheatreID     string
	ShowTime      string
	CustomerName  string
	CustomerEmail string
	CustomerPhone string
	Seats         []string
}

type MovieAnalytics struct {
	MovieTitle string
	Bookings   int
	SeatsSold  int
	Revenue    int
}

type Analytics struct {
	TotalBookings    int
	TotalSeatsSold   int
	TotalRevenue     int
	MostPopularMovie string
	Movies           []MovieAnalytics
}
