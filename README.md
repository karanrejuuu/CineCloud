# CineCloud

CineCloud is a presentation-ready movie ticket booking application built with Go and SQLite for deployment on an AWS EC2 Ubuntu VM. Customers can choose a movie, theatre, show time, and up to four seats; complete a mock checkout; download a PDF ticket; receive that ticket through AWS SES; and verify it through a real QR destination.

For deployment execution, use `AWS_DEPLOYMENT_TODO.txt`. For the latest
verification results and known AWS-only checks, see `END_TO_END_AUDIT.txt`.

## Features

- Five hardcoded movies with replaceable remote poster URLs
- Three Bengaluru theatres and four daily show times
- Interactive 40-seat layout with live pricing
- Transactional seat recheck to prevent basic double booking
- SQLite database created automatically on first launch
- Unique booking IDs such as `TKT-2026-0001`
- PDF ticket with a real QR verification URL
- AWS SES confirmation email with PDF attachment
- Graceful email fallback when SES is not configured
- Ticket verification and PDF download routes
- Live analytics for bookings, seats, revenue, and movie performance
- Responsive dark cinema interface
- JSON health check at `/health`

## Architecture

```text
User Browser
    |
    v
CineCloud Frontend
    |
    v
Go Backend on AWS EC2
    |
    +--> Movie Service
    |
    +--> Theatre Service
    |
    +--> Booking Service
    |        |
    |        +--> SQLite Database
    |
    +--> Ticket Service
    |        |
    |        +--> PDF Generator
    |        +--> QR Generator
    |
    +--> Notification Service
    |        |
    |        +--> AWS SES
    |
    +--> Analytics Service

Poster URLs can later be moved to AWS S3.
```

The project is one deployable Go process but keeps database, page handling, ticketing, email, and analytics responsibilities in separate packages under `internal/`.

## AWS Services

### Implemented

- **EC2:** Runs the Go web server on an Ubuntu VM.
- **SES:** Sends the booking confirmation as a raw MIME email with the generated PDF attached.
- **S3-ready movie data:** Poster URLs are fields in `internal/services/movie_service.go`. Upload posters to S3 later and replace those URLs without changing the UI or booking logic.
- **Poster fallback:** If a remote poster is blocked or rate-limited, the UI automatically uses the local CineCloud fallback image.

### Future Architecture

- **RDS:** Replace SQLite when multiple application instances need shared data.
- **Elastic Load Balancer:** Route traffic across multiple EC2 instances.
- **CloudWatch:** Centralize logs, metrics, and alarms.
- **Route 53:** Point a custom domain at the application or load balancer.

## Project Structure

```text
cmd/server/main.go                 Application entry point
internal/config/                   Environment configuration
internal/database/                 SQLite initialization
internal/models/                   Shared data models
internal/services/                 Movie, theatre, booking, ticket, SES, analytics
internal/handlers/                 HTTP routes and page handlers
web/templates/                    Server-rendered HTML
web/static/                       CSS and browser JavaScript
storage/tickets/                  Generated ticket PDFs
deploy/                           systemd, Nginx, and IAM examples
.env.example                      Configuration template
```

## Local Setup for Testing

Requirements: Go 1.23 or newer.

```bash
cp .env.example .env
```

For local use, set this in `.env`:

```env
APP_BASE_URL=http://localhost:8080
```

Then run:

```bash
go mod download
go run ./cmd/server
```

Open `http://localhost:8080`. SES values may be left empty; bookings and ticket downloads still work.

Build a standalone binary:

```bash
go build -o cinecloud ./cmd/server
./cinecloud
```

## Where To Paste AWS Endpoints, Keys, and URLs

Copy `.env.example` to `.env` in the project root and paste values there:

```env
APP_NAME=CineCloud
APP_BASE_URL=http://YOUR_EC2_PUBLIC_IP:8080
PORT=8080
DATABASE_PATH=./cinecloud.db
TICKET_STORAGE_PATH=./storage/tickets

AWS_REGION=ap-south-1
AWS_ACCESS_KEY_ID=your_access_key_here
AWS_SECRET_ACCESS_KEY=your_secret_key_here
SES_SENDER_EMAIL=verified_sender_email_here
```

Use each setting as follows:

| Variable | Paste this value |
|---|---|
| `APP_BASE_URL` | The public EC2 URL, Elastic IP, or domain that a phone can open. Include `:8080` when connecting directly to the Go server. Omit the port when Nginx serves port 80. |
| `PORT` | Internal Go server port, normally `8080`. |
| `AWS_REGION` | The region where SES is configured, for example `ap-south-1`. |
| `AWS_ACCESS_KEY_ID` | Optional access key for an IAM identity allowed to send through SES. Prefer an EC2 IAM role in AWS. |
| `AWS_SECRET_ACCESS_KEY` | Optional matching secret access key. Leave both key fields empty when using an EC2 IAM role. |
| `SES_SENDER_EMAIL` | An email identity verified in SES in the configured region. |
| `DATABASE_PATH` | Writable location for SQLite, normally `./cinecloud.db`. |
| `TICKET_STORAGE_PATH` | Writable directory for generated PDFs, normally `./storage/tickets`. |

The QR destination is generated as:

```text
APP_BASE_URL + /ticket/{bookingId}
```

For example:

```text
http://13.201.45.10:8080/ticket/TKT-2026-0001
```

Do not set `APP_BASE_URL` to `localhost` on EC2. A QR scanner on another device cannot reach the VM through its own localhost.

Never paste AWS credentials into Go source files or commit `.env`. The included `.gitignore` excludes `.env`.

## AWS SES Setup

1. Open AWS SES in the same region used by `AWS_REGION`.
2. Open **Verified identities**, create an identity, and verify the sender email address.
3. If the SES account is still in sandbox mode, verify every recipient address used in the demo too.
4. Create an EC2 IAM role with permission to call `ses:SendEmail`. The example policy is `deploy/iam-ses-policy.json`.
5. Attach that IAM role to the EC2 instance. This is preferred because no long-lived AWS keys are stored on disk.
6. Put the region and verified sender in `.env`. Leave the key variables empty when using the role.
7. For local development only, static access keys can be placed in `.env`; the AWS SDK uses its normal credential chain.
8. Restart CineCloud after changing environment values.

When configured, CineCloud sends:

- Subject: `Your CineCloud Ticket - {bookingId}`
- Plain-text booking summary and verification URL
- `CineCloud_Ticket_{bookingId}.pdf` attachment

If credentials or the sender are missing, the booking still succeeds and the server logs:

```text
SES not configured, email skipped.
```

If SES rejects a message, the success page explains that email delivery failed while preserving PDF download access.

## EC2 Deployment Guide

### 1. Launch the VM

1. In AWS EC2, launch an Ubuntu Server instance.
2. Choose a small instance such as `t2.micro` or `t3.micro` for a demo.
3. Create or select an SSH key pair.
4. Assign a public IPv4 address. An Elastic IP is recommended so the QR URL does not change after a stop/start.

### 2. Configure the Security Group

For direct access to the Go process:

```text
SSH        TCP 22    Source: My IP
HTTP       TCP 80    Source: 0.0.0.0/0
Custom TCP TCP 8080  Source: 0.0.0.0/0
```

For an Nginx deployment, expose only ports `22` and `80` publicly. Keep port `8080` private and let Nginx proxy to it.

Add equivalent IPv6 rules only if the instance and network use IPv6.

### 3. Connect and Install Go

```bash
ssh -i /path/to/key.pem ubuntu@YOUR_EC2_PUBLIC_IP
sudo apt update
sudo apt install -y golang-go git
go version
```

If Ubuntu's Go package is older than Go 1.23, install a current Go release from `https://go.dev/dl/` instead.

### 4. Upload or Clone the Project

```bash
git clone YOUR_REPOSITORY_URL
cd CineCloud
```

Alternatively, upload the project with `scp` and enter its directory.

### 5. Create the Environment File

```bash
cp .env.example .env
nano .env
```

For direct port `8080` access:

```env
APP_BASE_URL=http://YOUR_EC2_PUBLIC_IP:8080
PORT=8080
```

For Nginx on port `80`:

```env
APP_BASE_URL=http://YOUR_EC2_PUBLIC_IP
PORT=8080
```

Add the SES values described above, save, and exit.

### 6. Build and Run

```bash
go mod download
go build -o cinecloud ./cmd/server
./cinecloud
```

Test:

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"service":"cinecloud","status":"ok"}
```

Open `http://YOUR_EC2_PUBLIC_IP:8080` from your browser.

## Run with systemd

Assuming the project is installed at `/opt/cinecloud`:

```bash
sudo useradd --system --home /opt/cinecloud --shell /usr/sbin/nologin cinecloud
sudo chown -R cinecloud:cinecloud /opt/cinecloud
sudo nano /etc/systemd/system/cinecloud.service
```

Copy the included service:

```bash
sudo cp deploy/cinecloud.service /etc/systemd/system/cinecloud.service
```

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now cinecloud
sudo systemctl status cinecloud
sudo journalctl -u cinecloud -f
```

## Optional Nginx Reverse Proxy

```bash
sudo apt install -y nginx
sudo cp deploy/nginx-cinecloud.conf /etc/nginx/sites-available/cinecloud
```

Enable it:

```bash
sudo ln -s /etc/nginx/sites-available/cinecloud /etc/nginx/sites-enabled/cinecloud
sudo nginx -t
sudo systemctl reload nginx
```

Set `APP_BASE_URL=http://YOUR_EC2_PUBLIC_IP`, restart CineCloud, and open the public IP without `:8080`.

## Routes

| Method | Route | Purpose |
|---|---|---|
| GET | `/` | Movie listing |
| GET | `/movie/{movieId}` | Movie and show selection |
| GET | `/seats` | Seat selection |
| GET | `/checkout` | Customer details and mock payment |
| POST | `/book` | Confirm booking |
| GET | `/success/{bookingId}` | Confirmation |
| GET | `/ticket/{bookingId}` | QR ticket verification |
| GET | `/download-ticket/{bookingId}` | PDF download |
| GET | `/analytics` | Booking analytics |
| GET | `/health` | Service health |

## Demo Flow

1. Open the EC2 public URL.
2. Select **Interstellar**.
3. Select **PVR Nexus Mall, Koramangala**.
4. Select **06:30 PM**.
5. Select seats **A1** and **A2**.
6. Review the `₹540` bill.
7. Enter customer details and confirm the demo payment.
8. Download the generated PDF.
9. Open the SES email and its PDF attachment.
10. Scan the QR code or open the verification link.
11. Open `/analytics` to show the updated metrics.

## Troubleshooting

### The public URL does not open

- Confirm CineCloud is running with `sudo systemctl status cinecloud`.
- Check the EC2 Security Group allows port `8080`, or port `80` when using Nginx.
- Confirm the app listens on `0.0.0.0` through `:8080`, not only `127.0.0.1`.
- Check logs with `sudo journalctl -u cinecloud -n 100`.

### The QR code opens localhost or the wrong address

Set `APP_BASE_URL` to the public IP or domain, restart CineCloud, and generate a new booking. Existing PDFs retain the URL used when they were generated.

### SES email does not arrive

- Check that `AWS_REGION` matches the SES identity region.
- Verify the sender identity.
- In SES sandbox mode, verify the recipient too.
- Confirm IAM permission includes `ses:SendEmail`.
- Check the service logs for the full SES error.
- Check the recipient spam folder.

### SQLite reports a permission error

Ensure the service user can write both the project directory and `storage/tickets`:

```bash
sudo chown -R cinecloud:cinecloud /opt/cinecloud
```

### A seat becomes unavailable at checkout

Another booking claimed the seat first. CineCloud rechecks seats during confirmation to prevent a stale browser page from double booking them.

## Notes

- Payments are deliberately simulated.
- Poster images are remote Wikimedia/Wikipedia URLs for demonstration and learning. Replace them with licensed assets before production use.
- SQLite is appropriate for this single-instance demonstration. Use a shared database before horizontally scaling the service.
