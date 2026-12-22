package service

import (
	"errors"
	"movies-api/models"
	"movies-api/repository"
	"strings"
)

type MovieService struct {
	repo repository.MovieRepository
}

func NewMovieService(repo repository.MovieRepository) *MovieService {
	return &MovieService{repo: repo}
}

func (service *MovieService) Create(movie models.Movie) (models.Movie, error) {
	if err := validateNewMovie(movie); err != nil {
		return models.Movie{}, err
	}
	return service.repo.Create(movie)
}

func (service *MovieService) List(filter models.MovieFilter) ([]models.Movie, int, error) {
	if filter.Page < 0 {
		return nil, 0, errors.New("page cannot be negative")
	}
	if filter.Size <= 0 || filter.Size > 100 {
		return nil, 0, errors.New("size must be between 1 and 100")
	}
	if filter.Year != nil && *filter.Year <= 0 {
		return nil, 0, errors.New("year must be positive")
	}
	if filter.GenreID != nil && *filter.GenreID <= 0 {
		return nil, 0, errors.New("genre must be a positive id")
	}
	if filter.ActorID != nil && *filter.ActorID <= 0 {
		return nil, 0, errors.New("actor must be a positive id")
	}

	filter.Title = strings.TrimSpace(filter.Title)
	return service.repo.List(filter)
}

func (service *MovieService) GetByID(id int) (models.Movie, error) {
	if id <= 0 {
		return models.Movie{}, errors.New("id must be positive")
	}
	return service.repo.GetByID(id)
}

func (service *MovieService) GetActors(movieID int) ([]models.Actor, error) {
	movie, err := service.GetByID(movieID)
	if err != nil {
		return nil, err
	}
	return movie.Actors, nil
}

func (service *MovieService) Update(id int, input models.UpdateMovieInput) (models.Movie, error) {
	if id <= 0 {
		return models.Movie{}, errors.New("id must be positive")
	}
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		return models.Movie{}, errors.New("movie title cannot be empty")
	}
	if input.Duration != nil && *input.Duration <= 0 {
		return models.Movie{}, errors.New("duration must be positive")
	}
	if input.ReleaseYear != nil && *input.ReleaseYear <= 0 {
		return models.Movie{}, errors.New("release year must be positive")
	}
	if input.ActorIDs != nil {
		if err := validateMovieRelationIDs(*input.ActorIDs, "actor"); err != nil {
			return models.Movie{}, err
		}
	}
	if input.GenreIDs != nil {
		if err := validateMovieRelationIDs(*input.GenreIDs, "genre"); err != nil {
			return models.Movie{}, err
		}
	}
	return service.repo.Update(id, input)
}

func (service *MovieService) Delete(id int) error {
	if id <= 0 {
		return errors.New("id must be positive")
	}
	return service.repo.Delete(id)
}

func validateNewMovie(movie models.Movie) error {
	if strings.TrimSpace(movie.Title) == "" {
		return errors.New("movie title cannot be empty")
	}
	if movie.Duration <= 0 {
		return errors.New("duration must be positive")
	}
	if movie.ReleaseYear <= 0 {
		return errors.New("release year must be positive")
	}
	for _, actor := range movie.Actors {
		if actor.ID <= 0 {
			return errors.New("actor ids must be positive")
		}
	}
	for _, genre := range movie.Genres {
		if genre.ID <= 0 {
			return errors.New("genre ids must be positive")
		}
	}
	return nil
}

func validateMovieRelationIDs(ids []int, entity string) error {
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return errors.New(entity + " ids must be positive")
		}
		if _, exists := seen[id]; exists {
			return errors.New(entity + " ids must not contain duplicates")
		}
		seen[id] = struct{}{}
	}
	return nil
}
