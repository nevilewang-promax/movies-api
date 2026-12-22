package service

import (
	"errors"
	"fmt"
	"movies-api/models"
	"movies-api/repository"
	"strings"
)

type ActorService struct {
	repo repository.ActorRepository
}

func NewActorService(repo repository.ActorRepository) *ActorService {
	return &ActorService{
		repo: repo,
	}
}

func (service *ActorService) List() ([]models.Actor, error) {
	return service.repo.List()
}

func (service *ActorService) Create(actor models.Actor) error {
	// Check empty name
	if strings.TrimSpace(actor.Name) == "" {
		return errors.New("Actor name cannot be empty")
	}

	exists, err := service.repo.ExistsByName(actor.Name)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("actor with this name already exists")
	}

	return service.repo.Create(actor)
}

func (service *ActorService) GetByID(id int) (models.Actor, error) {
	if id < 0 {
		return models.Actor{}, errors.New("input ID should be a positive int")
	}

	return service.repo.GetByID(id)
}

func (service *ActorService) SearchByName(name string) ([]models.Actor, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return []models.Actor{}, errors.New("actor name cannot be empty")
	}

	return service.repo.SearchByName(name)
}

func (service *ActorService) Update(actor models.Actor) error {
	// Check empty name
	if strings.TrimSpace(actor.Name) == "" {
		return errors.New("Actor name cannot be empty")
	}

	return service.repo.Update(actor)
}

func (service *ActorService) Delete(id int, force bool) error {
	if id < 0 {
		return errors.New("input ID should be a positive int")
	}

	actor, err := service.repo.GetByID(id)
	if err != nil {
		return err
	}

	movieCount, err := service.repo.CountMovies(id)
	if err != nil {
		return err
	}

	if movieCount > 0 && !force {
		return fmt.Errorf(
			"unable to delete actor '%s' as they are associated with %d movies",
			actor.Name,
			movieCount,
		)
	}

	if force && movieCount > 0 {
		if err := service.repo.DeleteMovieRelations(id); err != nil {
			return err
		}
	}

	return service.repo.Delete(id)
}
