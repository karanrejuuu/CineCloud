package services

import (
	"context"
	"database/sql"
	"fmt"

	"cinecloud/internal/models"
)

type AnalyticsService struct {
	db *sql.DB
}

func NewAnalyticsService(db *sql.DB) *AnalyticsService {
	return &AnalyticsService{db: db}
}

func (s *AnalyticsService) Summary(ctx context.Context) (models.Analytics, error) {
	var result models.Analytics
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(seat_count), 0), COALESCE(SUM(total_amount), 0)
		FROM bookings WHERE status = 'CONFIRMED'`).Scan(
		&result.TotalBookings, &result.TotalSeatsSold, &result.TotalRevenue)
	if err != nil {
		return result, fmt.Errorf("analytics totals: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT movie_title, COUNT(*), SUM(seat_count), SUM(total_amount)
		FROM bookings WHERE status = 'CONFIRMED'
		GROUP BY movie_id, movie_title
		ORDER BY SUM(seat_count) DESC, COUNT(*) DESC, movie_title ASC`)
	if err != nil {
		return result, fmt.Errorf("movie analytics: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var movie models.MovieAnalytics
		if err := rows.Scan(&movie.MovieTitle, &movie.Bookings, &movie.SeatsSold, &movie.Revenue); err != nil {
			return result, fmt.Errorf("scan movie analytics: %w", err)
		}
		result.Movies = append(result.Movies, movie)
	}
	if len(result.Movies) > 0 {
		result.MostPopularMovie = result.Movies[0].MovieTitle
	} else {
		result.MostPopularMovie = "No bookings yet"
	}
	return result, rows.Err()
}
