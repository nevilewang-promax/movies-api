package repository

import (
	"database/sql"
	"fmt"
	"movies-api/models"
)

type SqlGenreRepo struct {
	db *sql.DB
}

type GenreRepository interface {
	Create(genre models.Genre) error
	List() ([]models.Genre, error)
	GetByID(id int) (models.Genre, error)
	Update(genre models.Genre) error
	Delete(id int) error
	CountMovies(id int) (int, error)
	ForceDelete(id int) error
}

func NewSqlGenreRepo(db *sql.DB) *SqlGenreRepo {
	return &SqlGenreRepo{
		db: db,
	}
}

func (repo *SqlGenreRepo) Create(genre models.Genre) error {
	sqlQuery := "INSERT INTO genres(name) VALUES(?)"
	_, err := repo.db.Exec(sqlQuery, genre.Name)
	if err != nil {
		return fmt.Errorf("SQL error when adding new genre: %w", err)
	}
	return nil
}

func (repo *SqlGenreRepo) List() ([]models.Genre, error) {
	genres := []models.Genre{}
	query := "SELECT id, name FROM genres;"
	rows, err := repo.db.Query(query) //rows type *sql.Rows

	if err != nil {
		return genres, err
	}
	defer rows.Close()

	for rows.Next() {
		var genre models.Genre
		err = rows.Scan(&genre.ID, &genre.Name) //scanner auto-put values in struct
		if err != nil {
			return []models.Genre{}, err
		}
		genres = append(genres, genre)
	}

	if err = rows.Err(); err != nil { //check if for loop ended correctly not bc of wrong rows
		return genres, err
	}
	return genres, nil
}

func (repo *SqlGenreRepo) GetByID(id int) (models.Genre, error) {
	var genre models.Genre
	query := "SELECT id,name FROM genres WHERE id = ?"
	row := repo.db.QueryRow(query, id) //single row result
	err := row.Scan(&genre.ID, &genre.Name)
	if err != nil {
		return genre, err
	}
	return genre, nil
}

func (repo *SqlGenreRepo) Update(genre models.Genre) error {
	query := "UPDATE genres SET name = ? WHERE id = ?"
	result, err := repo.db.Exec(query, genre.Name, genre.ID)

	if err != nil {
		return err
	}
	rowChange, _ := result.RowsAffected() //num of rows changed by the exec
	if rowChange == 0 {
		return fmt.Errorf("genre not found")
	}
	return nil
}

func (repo *SqlGenreRepo) Delete(id int) error {
	query := "DELETE FROM genres WHERE id = ?"
	result, err := repo.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowChange, _ := result.RowsAffected()
	if rowChange == 0 {
		return fmt.Errorf("genre not found")
	}
	return nil

}

func (repo *SqlGenreRepo) CountMovies(genreID int) (int, error) { //see if there are movies with xx genre
	query := "SELECT COUNT(*) FROM movie_genres WHERE genre_id = ?"
	var count int
	if err := repo.db.QueryRow(query, genreID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (repo *SqlGenreRepo) ForceDelete(id int) error {
	tx, err := repo.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = tx.Exec("DELETE FROM movie_genres WHERE genre_id = ?", id); err != nil { //delete the movie first
		return err
	}

	result, err := tx.Exec("DELETE FROM genres WHERE id = ?", id)
	if err != nil {
		return err
	}
	rowChange, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowChange == 0 {
		return fmt.Errorf("genre not found")
	}

	return tx.Commit()
}
