package services

import "cinecloud/internal/models"

type MovieService struct {
	movies []models.Movie
}

func NewMovieService() *MovieService {
	return NewMovieServiceWithStorage(RemoteURLStorageService{})
}

func NewMovieServiceWithStorage(storage StorageService) *MovieService {
	movies := []models.Movie{
		{
			ID: "interstellar", Title: "Interstellar", Genre: "Sci-Fi / Adventure", Duration: "2h 49m", Rating: "8.7/10",
			PosterURL:   "https://upload.wikimedia.org/wikipedia/en/b/bc/Interstellar_film_poster.jpg",
			Description: "A team of explorers travel through a wormhole in space in an attempt to ensure humanity's survival.",
		},
		{
			ID: "dune-part-two", Title: "Dune: Part Two", Genre: "Sci-Fi / Epic", Duration: "2h 46m", Rating: "8.5/10",
			PosterURL:   "https://upload.wikimedia.org/wikipedia/en/thumb/5/52/Dune_Part_Two_poster.jpeg/250px-Dune_Part_Two_poster.jpeg",
			Description: "Paul Atreides unites with the Fremen while seeking revenge against those who destroyed his family.",
		},
		{
			ID: "the-batman", Title: "The Batman", Genre: "Action / Crime", Duration: "2h 56m", Rating: "7.8/10",
			PosterURL:   "https://upload.wikimedia.org/wikipedia/en/f/ff/The_Batman_%28film%29_poster.jpg",
			Description: "Batman investigates corruption in Gotham City while pursuing a mysterious serial killer known as the Riddler.",
		},
		{
			ID: "top-gun-maverick", Title: "Top Gun: Maverick", Genre: "Action / Drama", Duration: "2h 10m", Rating: "8.2/10",
			PosterURL:   "https://upload.wikimedia.org/wikipedia/en/1/13/Top_Gun_Maverick_Poster.jpg",
			Description: "After decades of service, Maverick trains a new generation of pilots for a dangerous mission.",
		},
		{
			ID: "oppenheimer", Title: "Oppenheimer", Genre: "Biography / Drama", Duration: "3h 00m", Rating: "8.3/10",
			PosterURL:   "https://upload.wikimedia.org/wikipedia/en/4/4a/Oppenheimer_%28film%29.jpg",
			Description: "The story of J. Robert Oppenheimer and the creation of the atomic bomb during World War II.",
		},
	}
	for index := range movies {
		movies[index].PosterURL = storage.PosterURL(movies[index].PosterURL)
	}
	return &MovieService{movies: movies}
}

func (s *MovieService) All() []models.Movie {
	return s.movies
}

func (s *MovieService) ByID(id string) (models.Movie, bool) {
	for _, movie := range s.movies {
		if movie.ID == id {
			return movie, true
		}
	}
	return models.Movie{}, false
}
