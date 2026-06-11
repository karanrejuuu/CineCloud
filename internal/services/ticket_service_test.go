package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cinecloud/internal/models"
)

func TestGenerateTicketPDF(t *testing.T) {
	storage := filepath.Join(t.TempDir(), "tickets")
	service := NewTicketService(storage, "https://cinecloud.example.com/")
	booking := models.Booking{
		BookingID: "TKT-2026-0001", CustomerName: "Test User",
		MovieTitle: "Interstellar", TheatreName: "PVR Nexus Mall, Koramangala",
		ScreenName: "Screen 1", ShowTime: "06:30 PM", Seats: "A1,A2",
		TotalAmount: 540, Status: "CONFIRMED",
	}

	path, err := service.Generate(booking)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 1000 || string(data[:4]) != "%PDF" {
		t.Fatalf("invalid PDF output: %d bytes", len(data))
	}
	if service.VerificationURL(booking.BookingID) !=
		"https://cinecloud.example.com/ticket/TKT-2026-0001" {
		t.Fatal("verification URL was not built from APP_BASE_URL")
	}
	entries, err := os.ReadDir(storage)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "cinecloud-") {
			t.Fatalf("temporary file was not removed: %s", entry.Name())
		}
	}
}
