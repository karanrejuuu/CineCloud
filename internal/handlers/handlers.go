package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"cinecloud/internal/config"
	"cinecloud/internal/models"
	"cinecloud/internal/services"
)

type App struct {
	cfg       config.Config
	templates *template.Template
	movies    *services.MovieService
	theatres  *services.TheatreService
	bookings  *services.BookingService
	tickets   *services.TicketService
	email     *services.EmailService
	analytics *services.AnalyticsService
}

type pageData struct {
	Title        string
	Movies       []models.Movie
	Movie        models.Movie
	Theatres     []models.Theatre
	Theatre      models.Theatre
	ShowTimes    []string
	ShowTime     string
	Seats        []string
	BookedSeats  map[string]bool
	Booking      models.Booking
	Analytics    models.Analytics
	EmailStatus  string
	TicketStatus string
	ValidTicket  bool
	Error        string
}

func New(
	cfg config.Config,
	movies *services.MovieService,
	theatres *services.TheatreService,
	bookings *services.BookingService,
	tickets *services.TicketService,
	email *services.EmailService,
	analytics *services.AnalyticsService,
) (*App, error) {
	funcs := template.FuncMap{
		"money":    func(value int) string { return fmt.Sprintf("₹%d", value) },
		"mul":      func(a, b int) int { return a * b },
		"add":      func(a, b int) int { return a + b },
		"seatList": func(value string) string { return strings.ReplaceAll(value, ",", ", ") },
		"seq": func(start, end int) []int {
			values := make([]int, 0, end-start+1)
			for i := start; i <= end; i++ {
				values = append(values, i)
			}
			return values
		},
	}
	tmpl, err := template.New("").Funcs(funcs).ParseGlob("web/templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &App{
		cfg: cfg, templates: tmpl, movies: movies, theatres: theatres, bookings: bookings,
		tickets: tickets, email: email, analytics: analytics,
	}, nil
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.HandleFunc("GET /", a.home)
	mux.HandleFunc("GET /movie/{movieId}", a.movie)
	mux.HandleFunc("GET /seats", a.seats)
	mux.HandleFunc("GET /checkout", a.checkout)
	mux.HandleFunc("POST /book", a.book)
	mux.HandleFunc("GET /success/{bookingId}", a.success)
	mux.HandleFunc("GET /ticket/{bookingId}", a.verify)
	mux.HandleFunc("GET /download-ticket/{bookingId}", a.download)
	mux.HandleFunc("GET /analytics", a.analyticsPage)
	mux.HandleFunc("GET /health", a.health)
	return logging(mux)
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		a.renderError(w, http.StatusNotFound, "Page not found.")
		return
	}
	a.render(w, "home.html", pageData{Title: "Now Showing", Movies: a.movies.All()})
}

func (a *App) movie(w http.ResponseWriter, r *http.Request) {
	movie, ok := a.movies.ByID(r.PathValue("movieId"))
	if !ok {
		a.renderError(w, http.StatusNotFound, "That movie is not available.")
		return
	}
	a.render(w, "movie.html", pageData{
		Title: movie.Title, Movie: movie, Theatres: a.theatres.All(), ShowTimes: a.theatres.ShowTimes(),
	})
}

func (a *App) seats(w http.ResponseWriter, r *http.Request) {
	movie, theatre, showTime, ok := a.selection(r)
	if !ok {
		a.renderError(w, http.StatusBadRequest, "Choose a valid movie, theatre, and show time.")
		return
	}
	booked, err := a.bookings.BookedSeats(r.Context(), movie.ID, theatre.Name, showTime)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, "Could not load seat availability.")
		return
	}
	a.render(w, "seats.html", pageData{
		Title: "Select Seats", Movie: movie, Theatre: theatre, ShowTime: showTime, BookedSeats: booked,
	})
}

func (a *App) checkout(w http.ResponseWriter, r *http.Request) {
	movie, theatre, showTime, ok := a.selection(r)
	if !ok {
		a.renderError(w, http.StatusBadRequest, "Your show selection is invalid.")
		return
	}
	seats, err := services.NormalizeSeats(splitSeats(r.URL.Query().Get("seats")))
	if err != nil {
		a.renderError(w, http.StatusBadRequest, "Select between 1 and 4 seats.")
		return
	}
	booked, err := a.bookings.BookedSeats(r.Context(), movie.ID, theatre.Name, showTime)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, "Could not verify seat availability.")
		return
	}
	for _, seat := range seats {
		if booked[seat] {
			a.renderError(w, http.StatusConflict, "A selected seat is no longer available. Please choose again.")
			return
		}
	}
	a.render(w, "checkout.html", pageData{
		Title: "Checkout", Movie: movie, Theatre: theatre, ShowTime: showTime, Seats: seats,
	})
}

func (a *App) book(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "Could not read booking details.")
		return
	}
	input := models.BookingInput{
		MovieID: r.FormValue("movie_id"), TheatreID: r.FormValue("theatre_id"),
		ShowTime: r.FormValue("show_time"), Seats: splitSeats(r.FormValue("seats")),
		CustomerName: r.FormValue("customer_name"), CustomerEmail: r.FormValue("customer_email"),
		CustomerPhone: r.FormValue("customer_phone"),
	}
	if strings.TrimSpace(input.CustomerName) == "" || strings.TrimSpace(input.CustomerEmail) == "" ||
		strings.TrimSpace(input.CustomerPhone) == "" {
		a.renderError(w, http.StatusBadRequest, "Name, email, and phone number are required.")
		return
	}

	booking, err := a.bookings.Create(r.Context(), input)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, services.ErrSeatBooked) {
			status = http.StatusConflict
		}
		a.renderError(w, status, err.Error())
		return
	}

	pdfPath, ticketErr := a.tickets.Generate(booking)
	ticketStatus := "ready"
	emailStatus := services.EmailSkipped
	if ticketErr != nil {
		ticketStatus = "failed"
		log.Printf("ticket generation failed for %s: %v", booking.BookingID, ticketErr)
	} else {
		emailStatus = a.email.SendTicket(r.Context(), booking, pdfPath, a.tickets.VerificationURL(booking.BookingID))
	}
	target := fmt.Sprintf("/success/%s?email=%s&ticket=%s", booking.BookingID, emailStatus, ticketStatus)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (a *App) success(w http.ResponseWriter, r *http.Request) {
	booking, err := a.bookings.ByBookingID(r.Context(), r.PathValue("bookingId"))
	if err != nil {
		a.bookingError(w, err)
		return
	}
	a.render(w, "success.html", pageData{
		Title: "Booking Confirmed", Booking: booking,
		EmailStatus: r.URL.Query().Get("email"), TicketStatus: r.URL.Query().Get("ticket"),
	})
}

func (a *App) verify(w http.ResponseWriter, r *http.Request) {
	booking, err := a.bookings.ByBookingID(r.Context(), r.PathValue("bookingId"))
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		a.render(w, "verify.html", pageData{Title: "Invalid Ticket", ValidTicket: false})
		return
	}
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, "Could not verify this ticket.")
		return
	}
	a.render(w, "verify.html", pageData{
		Title: "Ticket Verified", Booking: booking, ValidTicket: true,
	})
}

func (a *App) download(w http.ResponseWriter, r *http.Request) {
	booking, err := a.bookings.ByBookingID(r.Context(), r.PathValue("bookingId"))
	if err != nil {
		a.bookingError(w, err)
		return
	}
	path := a.tickets.PDFPath(booking.BookingID)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		path, err = a.tickets.Generate(booking)
		if err != nil {
			a.renderError(w, http.StatusInternalServerError, "Ticket PDF could not be generated.")
			return
		}
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(path)+`"`)
	http.ServeFile(w, r, path)
}

func (a *App) analyticsPage(w http.ResponseWriter, r *http.Request) {
	summary, err := a.analytics.Summary(r.Context())
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, "Could not load analytics.")
		return
	}
	a.render(w, "analytics.html", pageData{Title: "Analytics", Analytics: summary})
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "cinecloud"})
}

func (a *App) selection(r *http.Request) (models.Movie, models.Theatre, string, bool) {
	query := r.URL.Query()
	movie, movieOK := a.movies.ByID(query.Get("movie"))
	theatre, theatreOK := a.theatres.ByID(query.Get("theatre"))
	showTime := query.Get("show_time")
	return movie, theatre, showTime, movieOK && theatreOK && a.theatres.ValidShowTime(showTime)
}

func (a *App) bookingError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		a.renderError(w, http.StatusNotFound, "No booking was found for that ticket ID.")
		return
	}
	a.renderError(w, http.StatusInternalServerError, "Could not load the booking.")
}

func (a *App) renderError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	a.render(w, "error.html", pageData{Title: http.StatusText(status), Error: message})
}

func (a *App) render(w http.ResponseWriter, name string, data pageData) {
	if err := a.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func splitSeats(value string) []string {
	var seats []string
	for _, seat := range strings.Split(value, ",") {
		seat = strings.ToUpper(strings.TrimSpace(seat))
		if seat != "" {
			seats = append(seats, seat)
		}
	}
	return seats
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.RequestURI())
		next.ServeHTTP(w, r)
	})
}
