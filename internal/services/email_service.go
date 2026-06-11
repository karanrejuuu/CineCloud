package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"

	"cinecloud/internal/config"
	"cinecloud/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	sestypes "github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

type EmailStatus string

const (
	EmailSent    EmailStatus = "sent"
	EmailSkipped EmailStatus = "skipped"
	EmailFailed  EmailStatus = "failed"
)

type EmailService struct {
	cfg config.Config
}

func NewEmailService(cfg config.Config) *EmailService {
	return &EmailService{cfg: cfg}
}

func (s *EmailService) SendTicket(ctx context.Context, booking models.Booking, pdfPath, verificationURL string) EmailStatus {
	if !s.cfg.SESConfigured() {
		log.Printf("SES not configured, email skipped.")
		return EmailSkipped
	}

	rawMessage, err := buildTicketEmail(s.cfg.SESSenderEmail, booking, pdfPath, verificationURL)
	if err != nil {
		log.Printf("email preparation failed for %s: %v", booking.BookingID, err)
		return EmailFailed
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(s.cfg.AWSRegion))
	if err != nil {
		log.Printf("AWS configuration failed for %s: %v", booking.BookingID, err)
		return EmailFailed
	}
	client := sesv2.NewFromConfig(awsCfg)
	_, err = client.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.cfg.SESSenderEmail),
		Destination: &sestypes.Destination{
			ToAddresses: []string{booking.CustomerEmail},
		},
		Content: &sestypes.EmailContent{
			Raw: &sestypes.RawMessage{Data: rawMessage},
		},
	})
	if err != nil {
		log.Printf("SES email failed for %s: %v", booking.BookingID, err)
		return EmailFailed
	}
	return EmailSent
}

func buildTicketEmail(sender string, booking models.Booking, pdfPath, verificationURL string) ([]byte, error) {
	pdfData, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("read ticket attachment: %w", err)
	}

	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	fmt.Fprintf(&buffer, "From: CineCloud <%s>\r\n", sender)
	fmt.Fprintf(&buffer, "To: %s\r\n", booking.CustomerEmail)
	fmt.Fprintf(&buffer, "Subject: Your CineCloud Ticket - %s\r\n", booking.BookingID)
	fmt.Fprintf(&buffer, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buffer, "Content-Type: multipart/mixed; boundary=%q\r\n\r\n", writer.Boundary())

	textHeader := make(textproto.MIMEHeader)
	textHeader.Set("Content-Type", `text/plain; charset="UTF-8"`)
	textHeader.Set("Content-Transfer-Encoding", "quoted-printable")
	textPart, err := writer.CreatePart(textHeader)
	if err != nil {
		return nil, err
	}
	qp := quotedprintable.NewWriter(textPart)
	body := fmt.Sprintf(`Hi %s,

Your CineCloud booking is confirmed.

Booking ID: %s
Movie: %s
Theatre: %s
Show Time: %s
Seats: %s
Total Amount: INR %d

Your PDF ticket is attached to this email.
You can verify your ticket here:
%s

Thank you for booking with CineCloud.
`, booking.CustomerName, booking.BookingID, booking.MovieTitle, booking.TheatreName,
		booking.ShowTime, strings.ReplaceAll(booking.Seats, ",", ", "), booking.TotalAmount, verificationURL)
	if _, err := qp.Write([]byte(body)); err != nil {
		return nil, err
	}
	if err := qp.Close(); err != nil {
		return nil, err
	}

	attachmentHeader := make(textproto.MIMEHeader)
	attachmentHeader.Set("Content-Type", `application/pdf; name="`+filepath.Base(pdfPath)+`"`)
	attachmentHeader.Set("Content-Disposition", `attachment; filename="`+filepath.Base(pdfPath)+`"`)
	attachmentHeader.Set("Content-Transfer-Encoding", "base64")
	attachment, err := writer.CreatePart(attachmentHeader)
	if err != nil {
		return nil, err
	}
	encoded := base64.StdEncoding.EncodeToString(pdfData)
	for len(encoded) > 76 {
		fmt.Fprintf(attachment, "%s\r\n", encoded[:76])
		encoded = encoded[76:]
	}
	fmt.Fprintf(attachment, "%s\r\n", encoded)

	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
