package handlers

import (
	"encoding/json"
	"log"
	"strconv"
	"errors"
	"movies-api/models"
	"movies-api/service"
	"net/http"
	"database/sql"
)

type GenreHandlers struct{
	service *service.GenreService
}

func NewGenreHandlers (service *service.GenreService) *GenreHandlers{
	return &GenreHandlers{
		service: service,
	}
}

func (handler *GenreHandlers) List(w http.ResponseWriter, r *http.Request) {
	result, err:= handler.service.List()
	if err!= nil{
		log.Println(err)
		http.Error(w, "failed to retrieve genres", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json") //frontend will know the body is json

	err = json.NewEncoder(w).Encode(result)
	if err != nil {
	    http.Error(w, "failed to encode json", http.StatusInternalServerError)
	    return
	}
}

//Post
func (handler *GenreHandlers) Create(w http.ResponseWriter, r *http.Request){
	if r.Method!= http.MethodPost{
		//405
		http.Error(w, "method not allowed:", http.StatusMethodNotAllowed)
		return
	}
	var genre models.Genre
	err:= json.NewDecoder(r.Body).Decode(&genre)
	if err!= nil{
		http.Error(w, "Json format error", http.StatusBadRequest)
		return
	}
	err = handler.service.Create(genre)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)

}

func (handler *GenreHandlers) GetByID(w http.ResponseWriter, r *http.Request){
	if r.Method!= http.MethodGet{
	//405
		http.Error(w, "method not allowed:", http.StatusMethodNotAllowed)
		return
	}

	idstr:= r.PathValue("id")
	id, err:= strconv.Atoi(idstr)
	if err!= nil{
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 
	}

	var genre models.Genre
	genre,err= handler.service.GetByID(id)
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "genre not found", http.StatusNotFound)
		} else {
			log.Println(err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	err = json.NewEncoder(w).Encode(genre)
	if err != nil {
	    http.Error(w, "failed to encode json", http.StatusInternalServerError)
	    return
	}

}

func (handler *GenreHandlers) Delete(w http.ResponseWriter, r *http.Request){
	if r.Method!= http.MethodDelete{
		//405
		http.Error(w, "method not allowed:", http.StatusMethodNotAllowed)
		return
	}
	
	idstr:= r.PathValue("id")
	id, err:= strconv.Atoi(idstr)
	if err!= nil{
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 
	}
	force := r.URL.Query().Get("force") == "true"
	err = handler.service.Delete(id, force)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func (handler *GenreHandlers) Update(w http.ResponseWriter, r *http.Request){
	if r.Method!= http.MethodPatch{
		//405
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	//read id
	idstr:= r.PathValue("id")
	id, err:= strconv.Atoi(idstr)
	if err!= nil{
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 
	}
	
	var genre models.Genre
	err = json.NewDecoder(r.Body).Decode(&genre)
	if err!= nil{
		http.Error(w, "Json format error ", http.StatusBadRequest)
		return
	}
	genre.ID=id //make sure genreid is path id, not from json body
	err = handler.service.Update(genre)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}
