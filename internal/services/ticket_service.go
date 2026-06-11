package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cinecloud/internal/models"

	"github.com/jung-kurt/gofpdf"
	qrcode "github.com/skip2/go-qrcode"
)

type TicketService struct {
	storagePath string
	baseURL     string
}

func NewTicketService(storagePath, baseURL string) *TicketService {
	return &TicketService{storagePath: storagePath, baseURL: strings.TrimRight(baseURL, "/")}
}

func (s *TicketService) VerificationURL(bookingID string) string {
	return s.baseURL + "/ticket/" + bookingID
}

func (s *TicketService) PDFPath(bookingID string) string {
	return filepath.Join(s.storagePath, "CineCloud_Ticket_"+bookingID+".pdf")
}

func (s *TicketService) Generate(booking models.Booking) (string, error) {
	if err := os.MkdirAll(s.storagePath, 0755); err != nil {
		return "", fmt.Errorf("create ticket storage: %w", err)
	}

	verificationURL := s.VerificationURL(booking.BookingID)
	qrFile, err := os.CreateTemp(s.storagePath, "cinecloud-qr-*.png")
	if err != nil {
		return "", fmt.Errorf("create temporary QR file: %w", err)
	}
	qrPath := qrFile.Name()
	if err := qrFile.Close(); err != nil {
		return "", fmt.Errorf("close temporary QR file: %w", err)
	}
	defer os.Remove(qrPath)
	if err := qrcode.WriteFile(verificationURL, qrcode.Medium, 256, qrPath); err != nil {
		return "", fmt.Errorf("generate QR code: %w", err)
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("CineCloud Ticket "+booking.BookingID, false)
	pdf.SetAuthor("CineCloud", false)
	pdf.AddPage()

	pdf.SetFillColor(13, 17, 29)
	pdf.Rect(0, 0, 210, 297, "F")
	pdf.SetFillColor(24, 30, 48)
	pdf.RoundedRect(18, 18, 174, 260, 4, "1234", "F")

	pdf.SetTextColor(229, 57, 70)
	pdf.SetFont("Arial", "B", 26)
	pdf.SetXY(28, 28)
	pdf.Cell(0, 12, "CINECLOUD")
	pdf.SetTextColor(220, 226, 239)
	pdf.SetFont("Arial", "", 10)
	pdf.SetXY(28, 41)
	pdf.Cell(0, 6, "Cloud-powered movie booking")
	pdf.SetDrawColor(54, 64, 87)
	pdf.Line(28, 53, 182, 53)

	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 20)
	pdf.SetXY(28, 62)
	pdf.Cell(0, 10, booking.MovieTitle)

	rows := [][2]string{
		{"Booking ID", booking.BookingID},
		{"Customer", booking.CustomerName},
		{"Theatre", booking.TheatreName},
		{"Screen", booking.ScreenName},
		{"Show time", booking.ShowTime},
		{"Seats", strings.ReplaceAll(booking.Seats, ",", ", ")},
		{"Total amount", fmt.Sprintf("INR %d", booking.TotalAmount)},
		{"Status", booking.Status},
	}
	y := 82.0
	for _, row := range rows {
		pdf.SetTextColor(144, 156, 181)
		pdf.SetFont("Arial", "", 9)
		pdf.SetXY(28, y)
		pdf.Cell(38, 7, strings.ToUpper(row[0]))
		pdf.SetTextColor(235, 238, 245)
		pdf.SetFont("Arial", "B", 10)
		pdf.SetXY(66, y)
		pdf.MultiCell(72, 7, row[1], "", "L", false)
		y += 13
	}

	pdf.ImageOptions(qrPath, 142, 69, 36, 36, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	pdf.SetTextColor(144, 156, 181)
	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(140, 108)
	pdf.MultiCell(40, 4, "Scan to verify this ticket", "", "C", false)

	pdf.SetFillColor(18, 22, 35)
	pdf.RoundedRect(28, 205, 154, 46, 3, "1234", "F")
	pdf.SetTextColor(229, 57, 70)
	pdf.SetFont("Arial", "B", 10)
	pdf.SetXY(34, 212)
	pdf.Cell(0, 6, "VERIFICATION URL")
	pdf.SetTextColor(190, 198, 216)
	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(34, 222)
	pdf.MultiCell(142, 5, verificationURL, "", "L", false)
	pdf.SetXY(34, 239)
	pdf.Cell(0, 5, "Present this ticket and QR code at the entrance.")

	path := s.PDFPath(booking.BookingID)
	tempPDF, err := os.CreateTemp(s.storagePath, "cinecloud-ticket-*.pdf")
	if err != nil {
		return "", fmt.Errorf("create temporary PDF: %w", err)
	}
	tempPath := tempPDF.Name()
	if err := tempPDF.Close(); err != nil {
		return "", fmt.Errorf("close temporary PDF: %w", err)
	}
	defer os.Remove(tempPath)
	if err := pdf.OutputFileAndClose(tempPath); err != nil {
		return "", fmt.Errorf("write PDF ticket: %w", err)
	}
	_ = os.Remove(path)
	if err := os.Rename(tempPath, path); err != nil {
		return "", fmt.Errorf("publish PDF ticket: %w", err)
	}
	return path, nil
}
