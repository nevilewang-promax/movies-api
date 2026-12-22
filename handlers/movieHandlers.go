package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"movies-api/models"
	"movies-api/service"
	"net/http"
	"strconv"
)

type MovieHandlers struct {
	service *service.MovieService
}

type movieListResponse struct {
	Items      []models.Movie `json:"items"`
	Page       int            `json:"page"`
	Size       int            `json:"size"`
	TotalItems int            `json:"totalItems"`
}

func NewMovieHandlers(service *service.MovieService) *MovieHandlers {
	return &MovieHandlers{service: service}
}

func (handler *MovieHandlers) List(w http.ResponseWriter, r *http.Request) {
	filter := models.MovieFilter{Page: 0, Size: 20, Title: r.URL.Query().Get("title")}
	var err error

	if filter.Page, err = optionalMovieInt(r, "page", 0); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.Size, err = optionalMovieInt(r, "size", 20); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.Year, err = optionalMovieIntPointer(r, "year"); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.GenreID, err = optionalMovieIntPointer(r, "genre"); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.ActorID, err = optionalMovieIntPointer(r, "actor"); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}

	movies, totalItems, err := handler.service.List(filter)
	if err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	writeMovieJSON(w, http.StatusOK, movieListResponse{movies, filter.Page, filter.Size, totalItems})
}

func (handler *MovieHandlers) GetByGenreID(w http.ResponseWriter, r *http.Request) {
	var err error
	genreID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || genreID <= 0 {
		writeMovieError(w, errors.New("invalid Genre id"), http.StatusBadRequest)
		return 
	}

	filter := models.MovieFilter{Page: 0, Size: 20, Title: r.URL.Query().Get("title"), GenreID: &genreID}

	if filter.Page, err = optionalMovieInt(r, "page", 0); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.Size, err = optionalMovieInt(r, "size", 20); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.Year, err = optionalMovieIntPointer(r, "year"); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	if filter.ActorID, err = optionalMovieIntPointer(r, "actor"); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	
	movies, totalItems, err := handler.service.List(filter)
	if err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	writeMovieJSON(w, http.StatusOK, movieListResponse{movies, filter.Page, filter.Size, totalItems})
}

func (handler *MovieHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var movie models.Movie
	if err := decodeMovieJSON(r, &movie); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	created, err := handler.service.Create(movie)
	if err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	writeMovieJSON(w, http.StatusCreated, created)
}

func (handler *MovieHandlers) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := moviePathID(w, r)
	if !ok {
		return
	}
	movie, err := handler.service.GetByID(id)
	if err != nil {
		handleMovieError(w, err)
		return
	}
	writeMovieJSON(w, http.StatusOK, movie)
}

func (handler *MovieHandlers) GetActors(w http.ResponseWriter, r *http.Request) {
	id, ok := moviePathID(w, r)
	if !ok {
		return
	}
	actors, err := handler.service.GetActors(id)
	if err != nil {
		handleMovieError(w, err)
		return
	}
	writeMovieJSON(w, http.StatusOK, actors)
}

func (handler *MovieHandlers) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := moviePathID(w, r)
	if !ok {
		return
	}
	var input models.UpdateMovieInput
	if err := decodeMovieJSON(r, &input); err != nil {
		writeMovieError(w, err, http.StatusBadRequest)
		return
	}
	updated, err := handler.service.Update(id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "movie not found" {
			writeMovieError(w, errors.New("movie not found"), http.StatusNotFound)
		} else {
			writeMovieError(w, err, http.StatusBadRequest)
		}
		return
	}
	writeMovieJSON(w, http.StatusOK, updated)
}

func (handler *MovieHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := moviePathID(w, r)
	if !ok {
		return
	}
	if err := handler.service.Delete(id); err != nil {
		handleMovieError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func moviePathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func optionalMovieInt(r *http.Request, name string, defaultValue int) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New(name + " must be an integer")
	}
	return parsed, nil
}

func optionalMovieIntPointer(r *http.Request, name string) (*int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, errors.New(name + " must be an integer")
	}
	return &parsed, nil
}

func decodeMovieJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return errors.New("invalid JSON: " + err.Error())
	}
	return nil
}

func writeMovieJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("failed to encode JSON:", err)
	}
}

func writeMovieError(w http.ResponseWriter, err error, status int) {
	http.Error(w, err.Error(), status)
}

func handleMovieError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) || err.Error() == "movie not found" {
		writeMovieError(w, errors.New("movie not found"), http.StatusNotFound)
		return
	}
	log.Println(err)
	writeMovieError(w, errors.New("internal server error"), http.StatusInternalServerError)
}
