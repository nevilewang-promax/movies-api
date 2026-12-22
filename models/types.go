package models

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Movie struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Duration    int     `json:"duration"`
	ReleaseYear int     `json:"releaseYear"`
	Genres      []Genre `json:"genres"`
	Actors      []Actor `json:"actors"`
}

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"` //time.DateOnly
}

type UpdateMovieInput struct {
	Title       *string `json:"title"`
	Duration    *int    `json:"duration"`
	ReleaseYear *int    `json:"releaseYear"`
	GenreIDs    *[]int  `json:"genreIds"`
	ActorIDs    *[]int  `json:"actorIds"`
}

type MovieFilter struct {
	Title   string
	Year    *int
	GenreID *int
	ActorID *int
	Page    int
	Size    int
}
