package repository

import (
	"database/sql"
	"fmt"
	"movies-api/models"
	"strings"
)

type SqlMovieRepo struct {
	db *sql.DB
}

type MovieRepository interface {
	Create(input models.Movie) (models.Movie, error)
	List(filter models.MovieFilter) ([]models.Movie, int, error)
	GetByID(id int) (models.Movie, error)
	Update(id int, input models.UpdateMovieInput) (models.Movie, error)
	Delete(id int) error
}

func NewSqlMovieRepo(db *sql.DB) *SqlMovieRepo {
	return &SqlMovieRepo{
		db: db,
	}
}

func (repo *SqlMovieRepo) Create(input models.Movie) (models.Movie, error) {
	createdMovie:= models.Movie{}

	//start transaction
	tx, err:= repo.db.Begin()
	if err!= nil{
		return createdMovie, err
	}

	defer tx.Rollback()
	
	//edit movie table
	sqlMovies:= "INSERT INTO movies (title, duration, releaseYear) VALUES (?, ?, ?)"
	result, err:= tx.Exec(sqlMovies, input.Title,input.Duration, input.ReleaseYear)
	if err!= nil{
		return createdMovie, err
	}
	movieID,err:= result.LastInsertId()
	if err!= nil{
		tx.Rollback()
		return createdMovie,err
	}
	
	//edit moviegenre table
	for _, genre:= range input.Genres{
		sqlMovieGenre:= "INSERT INTO movie_genres (movie_id, genre_id) VALUES (?,?)"
		_,err := tx.Exec(sqlMovieGenre,movieID,genre.ID)
		if err!= nil{
			tx.Rollback()
			return createdMovie, err
		}
	}

	for _, actor:=range input.Actors{
		sqlMovieActor:="INSERT INTO movie_actors (movie_id,actor_id) VALUES (?,?)"
		_,err:= tx.Exec(sqlMovieActor, movieID, actor.ID)
		if err!= nil{
			tx.Rollback()
			return createdMovie, err
		}
	}
	
	err= tx.Commit()
	if err!= nil{
		return createdMovie,err
	}
	createdMovie= input
	createdMovie.ID= int(movieID)
	return createdMovie, nil
}

func(repo *SqlMovieRepo) List(filter models.MovieFilter) ([]models.Movie, int, error) {
	moviesList:= []models.Movie{}
	if filter.Page < 0 {
		return moviesList, 0, fmt.Errorf("page cannot be negative")
	}
	if filter.Size <= 0 {
		return moviesList, 0, fmt.Errorf("size must be positive")
	}
	if filter.Size > 100 {
		return moviesList, 0, fmt.Errorf("size cannot be greater than 100")
	}

	whereClause,args:= buildMovieWhereClause(filter)

	countQuery:= "SELECT COUNT(*) FROM movies m" + whereClause
	var totalItems int
	err:= repo.db.QueryRow(countQuery, args...).Scan(&totalItems) //save totalitems
	if err != nil {
		return moviesList, 0, err
	}

	offset:= filter.Page * filter.Size //how many lines to pass
	sqlMovie:= "SELECT m.id, m.title, m.duration, m.releaseYear FROM movies m" +
		whereClause + " ORDER BY m.id LIMIT ? OFFSET ?"
	queryArgs:= append([]any{}, args...)
	queryArgs= append(queryArgs, filter.Size, offset)

	rows,err:= repo.db.Query(sqlMovie, queryArgs...)
	if err!=nil{
		return moviesList,0,err
	}

	for rows.Next(){
		var film models.Movie
		err= rows.Scan(&film.ID, &film.Title,&film.Duration, &film.ReleaseYear)
		if err!= nil{
			rows.Close()
			return moviesList, 0, err
		}
		moviesList= append(moviesList, film)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return moviesList, 0, err
	}
	if err = rows.Close(); err != nil {
		return moviesList, 0, err
	}


	err= repo.loadMovieRelations(moviesList) //put genre and actor relations to movielist
	if err!= nil{
		return []models.Movie{}, 0, err
	}

	return moviesList, totalItems, nil
}

//make sql clause by filter
func buildMovieWhereClause(filter models.MovieFilter) (string, []any) {
	conditions:= []string{}
	args:= []any{}
	title:= strings.TrimSpace(filter.Title)

	if title != "" {
		conditions= append(conditions, "LOWER(m.title) LIKE LOWER(?)")
		args= append(args, "%"+title+"%")
	}
	if filter.Year != nil {
		conditions= append(conditions, "m.releaseYear = ?")
		args= append(args, *filter.Year)
	}
	if filter.GenreID != nil {
		conditions= append(conditions, `EXISTS (
			SELECT 1 FROM movie_genres mg
			WHERE mg.movie_id = m.id AND mg.genre_id = ?
		)`)
		args= append(args, *filter.GenreID)
	}
	if filter.ActorID != nil {
		conditions= append(conditions, `EXISTS (
			SELECT 1 FROM movie_actors ma
			WHERE ma.movie_id = m.id AND ma.actor_id = ?
		)`)
		args= append(args, *filter.ActorID)
	}

	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (repo *SqlMovieRepo) loadMovieRelations(movies []models.Movie) error {
	for i:= range movies {
		var err error
		movies[i].Genres,err= repo.getGenres(movies[i].ID)
		if err!= nil{
			return err
		}
		movies[i].Actors,err= repo.getActors(movies[i].ID)
		if err!= nil{
			return err
		}
	}
	return nil
}

func (repo *SqlMovieRepo) getGenres(movieID int) ([]models.Genre, error) {
	
	var genres = []models.Genre{}
	query:= "SELECT g.id, g.name FROM genres g JOIN movie_genres mg ON g.id = mg.genre_id WHERE mg.movie_id= ?"
	rows,err:= repo.db.Query(query, movieID)
	if err!= nil{
		return genres, err
	}
	defer rows.Close()

	for rows.Next(){
		var genre models.Genre
		err= rows.Scan(&genre.ID,&genre.Name)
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

func (repo *SqlMovieRepo) getActors(movieID int) ([]models.Actor, error){
	var actors= []models.Actor{}
	query:= "SELECT a.id, a.name, a.birthDate FROM actors a JOIN movie_actors ma ON a.id = ma.actor_id WHERE ma.movie_id= ?" // find actors from the joined table
	rows,err:= repo.db.Query(query, movieID)
	if err!= nil{
		return actors, err
	}
	defer rows.Close()

	for rows.Next(){
		var actor models.Actor
		err= rows.Scan(&actor.ID,&actor.Name,&actor.BirthDate)
		if err != nil {
			return []models.Actor{}, err
		}
		actors = append(actors,actor)
	}
	if err = rows.Err(); err != nil { //check if for loop ended correctly not bc of wrong rows
		return actors, err
	}
	return actors, nil
}

func (repo *SqlMovieRepo) GetByID(id int) (models.Movie, error) {
	var film models.Movie 
	query := "SELECT m.id, m.title, m.duration, m.releaseYear FROM movies m WHERE m.id = ?"
	row := repo.db.QueryRow(query, id)
	err:= row.Scan(&film.ID, &film.Title,&film.Duration,&film.ReleaseYear)
	if err!= nil{
		return film,err
	}
	film.Actors, err= repo.getActors(id)
	if err!= nil{
		return models.Movie{},err
	}
	film.Genres,err = repo.getGenres(id)
	if err!= nil{
		return models.Movie{},err
	}
	return film, nil
}

func (repo *SqlMovieRepo) Update(id int, input models.UpdateMovieInput) (models.Movie, error) {
	updatedMovie, err := repo.GetByID(id)
	if err != nil {
		return models.Movie{}, err
	}
	if input.Title != nil {
		updatedMovie.Title = *input.Title
	}
	if input.Duration != nil {
		updatedMovie.Duration = *input.Duration
	}
	if input.ReleaseYear != nil {
		updatedMovie.ReleaseYear = *input.ReleaseYear
	}
	queryMovies:="UPDATE movies SET title =?, releaseYear = ?, duration=? WHERE id=?"

	
	//start transaction
	tx, err:= repo.db.Begin()
	if err!= nil{
		return updatedMovie, err
	}

	result,err:= tx.Exec(queryMovies,updatedMovie.Title,updatedMovie.ReleaseYear,updatedMovie.Duration,id)
	if err != nil {
		tx.Rollback()
		return updatedMovie,err
	}
	rowChange, _ := result.RowsAffected()
	if rowChange == 0 {
		tx.Rollback()
		return updatedMovie, fmt.Errorf("movie not found")
	}

	err= updateMovieActorGenre(id,input,tx)
	if err!= nil{
		tx.Rollback()
		return updatedMovie, err
	}
	
	err= tx.Commit()
	if err!= nil{
		return updatedMovie,err
	}

	return repo.GetByID(id)
	

	
}

func updateMovieActorGenre(id int, input models.UpdateMovieInput, tx *sql.Tx) error {
		//delete original genre and actor only when that field was provided
	deleteMovieGenre:="DELETE FROM movie_genres WHERE movie_id =?"
	deleteMovieActor:="DELETE FROM movie_actors WHERE movie_id=?"

	if input.ActorIDs != nil {
		_, err := tx.Exec(deleteMovieActor, id)
		if err!= nil{
			return err
		}

		for _, actorID:=range *input.ActorIDs{
			sqlMovieActor:="INSERT INTO movie_actors (movie_id,actor_id) VALUES (?,?)"
			_,err:= tx.Exec(sqlMovieActor, id, actorID)
			if err!= nil{
				return err
			}
		}
	}

	if input.GenreIDs != nil {
		_, err := tx.Exec(deleteMovieGenre,id)
		if err!= nil{
			return err
		}

		for _, genreID:= range *input.GenreIDs{
			sqlMovieGenre:= "INSERT INTO movie_genres (movie_id, genre_id) VALUES (?,?)"
			_,err := tx.Exec(sqlMovieGenre, id,genreID)
			if err!= nil{
				return err
			}
		}
	}
	return nil
}


func (repo *SqlMovieRepo) Delete(id int) error {
	result, err := repo.db.Exec("DELETE FROM movies WHERE id = ?", id)
	if err != nil {
		return err
	}

	rowChange, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowChange == 0 {
		return fmt.Errorf("movie not found")
	}

	return nil
}



