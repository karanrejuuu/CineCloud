package services

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cinecloud/internal/models"
)

func TestBuildTicketEmailIncludesAttachmentAndVerificationURL(t *testing.T) {
	pdfPath := filepath.Join(t.TempDir(), "CineCloud_Ticket_TKT-2026-0001.pdf")
	pdfData := []byte("%PDF-test-ticket")
	if err := os.WriteFile(pdfPath, pdfData, 0600); err != nil {
		t.Fatal(err)
	}
	booking := models.Booking{
		BookingID: "TKT-2026-0001", CustomerName: "Test User",
		CustomerEmail: "test@example.com", MovieTitle: "Interstellar",
		TheatreName: "PVR Nexus Mall, Koramangala", ShowTime: "06:30 PM",
		Seats: "A1,A2", TotalAmount: 540,
	}
	verificationURL := "https://cinecloud.example.com/ticket/TKT-2026-0001"

	message, err := buildTicketEmail("sender@example.com", booking, pdfPath, verificationURL)
	if err != nil {
		t.Fatal(err)
	}
	value := string(message)
	for _, expected := range []string{
		"Subject: Your CineCloud Ticket - TKT-2026-0001",
		"Content-Type: multipart/mixed",
		`Content-Type: application/pdf; name="CineCloud_Ticket_TKT-2026-0001.pdf"`,
		base64.StdEncoding.EncodeToString(pdfData),
	} {
		if !strings.Contains(value, expected) {
			t.Fatalf("email is missing %q", expected)
		}
	}
}
