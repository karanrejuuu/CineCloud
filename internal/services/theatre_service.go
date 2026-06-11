package services

import "cinecloud/internal/models"

type TheatreService struct {
	theatres  []models.Theatre
	showTimes []string
}

func NewTheatreService() *TheatreService {
	return &TheatreService{
		theatres: []models.Theatre{
			{ID: "pvr-nexus", Name: "PVR Nexus Mall, Koramangala", Screen: "Screen 1"},
			{ID: "inox-garuda", Name: "INOX Garuda Mall, MG Road", Screen: "Screen 2"},
			{ID: "cinepolis-shantiniketan", Name: "Cinepolis Forum Shantiniketan, Whitefield", Screen: "Screen 3"},
		},
		showTimes: []string{"10:30 AM", "01:45 PM", "06:30 PM", "09:45 PM"},
	}
}

func (s *TheatreService) All() []models.Theatre {
	return s.theatres
}

func (s *TheatreService) ShowTimes() []string {
	return s.showTimes
}

func (s *TheatreService) ByID(id string) (models.Theatre, bool) {
	for _, theatre := range s.theatres {
		if theatre.ID == id {
			return theatre, true
		}
	}
	return models.Theatre{}, false
}

func (s *TheatreService) ValidShowTime(value string) bool {
	for _, showTime := range s.showTimes {
		if showTime == value {
			return true
		}
	}
	return false
}
