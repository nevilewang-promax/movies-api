package repository

import (
	"database/sql"
	"fmt"
	"movies-api/models"
)

type SqlActorRepo struct {
	db *sql.DB
}

type ActorRepository interface {
	Create(actor models.Actor) error
	List() ([]models.Actor, error)
	GetByID(id int) (models.Actor, error)
	SearchByName(name string) ([]models.Actor, error)
	ExistsByName(name string) (bool, error)
	Update(actor models.Actor) error
	Delete(id int) error
	CountMovies(id int) (int, error)
	DeleteMovieRelations(id int) error
}

func NewSqlActorRepo(db *sql.DB) *SqlActorRepo {
	return &SqlActorRepo{
		db: db,
	}
}

func (repo *SqlActorRepo) Create(actor models.Actor) error {
	query := "INSERT INTO actors(name, birthDate) VALUES(?, ?)"

	_, err := repo.db.Exec(query, actor.Name, actor.BirthDate)
	if err != nil {
		return fmt.Errorf("SQL error when adding new actor: %w", err)
	}

	return nil
}

func (repo *SqlActorRepo) List() ([]models.Actor, error) {
	actors := []models.Actor{}

	query := "SELECT id, name, birthDate FROM actors;"
	rows, err := repo.db.Query(query)
	if err != nil {
		return actors, err
	}
	defer rows.Close()

	for rows.Next() {
		var actor models.Actor

		err = rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		)
		if err != nil {
			return []models.Actor{}, err
		}

		actors = append(actors, actor)
	}

	if err = rows.Err(); err != nil {
		return actors, err
	}

	return actors, nil
}

func (repo *SqlActorRepo) GetByID(id int) (models.Actor, error) {
	var actor models.Actor

	query := "SELECT id, name, birthDate FROM actors WHERE id = ?"

	row := repo.db.QueryRow(query, id)

	err := row.Scan(
		&actor.ID,
		&actor.Name,
		&actor.BirthDate,
	)
	if err != nil {
		return actor, err
	}

	return actor, nil
}

func (repo *SqlActorRepo) SearchByName(name string) ([]models.Actor, error) {
	var actors []models.Actor

	query := `
		SELECT id, name, birthDate
		FROM actors
		WHERE LOWER(name) LIKE LOWER(?)
		ORDER BY name;
	`

	rows, err := repo.db.Query(query, "%"+name+"%")
	if err != nil {
		return actors, err
	}
	defer rows.Close()

	for rows.Next() {
		var actor models.Actor

		if err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		); err != nil {
			return nil, err
		}

		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actors, nil
}

func (repo *SqlActorRepo) ExistsByName(name string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM actors
			WHERE LOWER(name) = LOWER(?)
		)
	`

	var exists bool
	err := repo.db.QueryRow(query, name).Scan(&exists)
	return exists, err
}

func (repo *SqlActorRepo) Update(actor models.Actor) error {
	var query string
	var result sql.Result
	var err error
	if actor.BirthDate == "" {
		query = `
        UPDATE actors
        SET name = ?
        WHERE id = ?
    `
		result, err = repo.db.Exec(
			query,
			actor.Name,
			actor.ID,
		)
	} else {
		query = `
        UPDATE actors
        SET name = ?, birthDate = ?
        WHERE id = ?
    `
		result, err = repo.db.Exec(
			query,
			actor.Name,
			actor.BirthDate,
			actor.ID,
		)
	}
	if err != nil {
		return err
	}
	rowsChanged, _ := result.RowsAffected()
	if rowsChanged == 0 {
		return fmt.Errorf("actor not found")
	}

	return nil
}

func (repo *SqlActorRepo) Delete(id int) error {
	query := "DELETE FROM actors WHERE id = ?"

	result, err := repo.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsChanged, _ := result.RowsAffected()
	if rowsChanged == 0 {
		return fmt.Errorf("actor not found")
	}

	return nil
}

func (repo *SqlActorRepo) CountMovies(actorID int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM movie_actors
		WHERE actor_id = ?
	`

	var count int

	err := repo.db.QueryRow(query, actorID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (repo *SqlActorRepo) DeleteMovieRelations(actorID int) error {
	query := `
		DELETE FROM movie_actors
		WHERE actor_id = ?
	`

	_, err := repo.db.Exec(query, actorID)
	return err
}
