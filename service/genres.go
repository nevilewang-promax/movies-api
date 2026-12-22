package service

import (
	"errors"
	"fmt"
	"movies-api/models"
	"movies-api/repository"
	"strings"
)

type GenreService struct {
	repo repository.GenreRepository
}

func NewGenreService(repo repository.GenreRepository) *GenreService {
	return &GenreService{
		repo: repo,
	}
}

func (service *GenreService) List() ([]models.Genre, error) {
	return service.repo.List()
}

func (service *GenreService) Create(genre models.Genre) error {
	//check empty name
	if strings.TrimSpace(genre.Name) ==""{
		return errors.New("Genre name cannot be empty")
	}
	return service.repo.Create(genre)
}

func (service *GenreService) GetByID(id int) (models.Genre, error) {
	if id < 0 {
		return models.Genre{}, errors.New("Input ID should be a positive int")
	}
	return service.repo.GetByID(id)
}

func (service *GenreService) Update(genre models.Genre) error {
	return service.repo.Update(genre)
}

func (service *GenreService) Delete(id int, force bool) error {
	if id <= 0 {
		return errors.New("input ID should be a positive int")
	}

	genre, err := service.repo.GetByID(id)
	if err != nil {
		return err
	}
	movieCount, err := service.repo.CountMovies(id)
	if err != nil {
		return err
	}
	if movieCount > 0 && !force {
		return fmt.Errorf(
			"cannot delete genre '%s' because it has %d associated movies",
			genre.Name,
			movieCount,
		)
	}
	if force {
		return service.repo.ForceDelete(id)
	}
	return service.repo.Delete(id)
}
