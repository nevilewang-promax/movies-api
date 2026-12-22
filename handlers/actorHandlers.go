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
	"strings"
)

type ActorHandlers struct {
	service *service.ActorService
}

func NewActorHandlers(service *service.ActorService) *ActorHandlers {
	return &ActorHandlers{
		service: service,
	}
}

func (handler *ActorHandlers) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	name := strings.TrimSpace(r.URL.Query().Get("name"))

	var (
		actors []models.Actor
		err    error
	)

	if name == "" {
		actors, err = handler.service.List()
	} else {
		actors, err = handler.service.SearchByName(name)
	}

	if err != nil {
		log.Println(err)
		http.Error(w, "failed to retrieve actors", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(actors); err != nil {
		http.Error(w, "failed to encode json", http.StatusInternalServerError)
	}
}

// POST /actors
func (handler *ActorHandlers) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var actor models.Actor
	if err := json.NewDecoder(r.Body).Decode(&actor); err != nil {
		http.Error(w, "JSON format error", http.StatusBadRequest)
		return
	}

	if err := validateBirthDate(actor.BirthDate); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := handler.service.Create(actor); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GET /actors/{id}
func (handler *ActorHandlers) GetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	actor, err := handler.service.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "actor not found", http.StatusNotFound)
		} else {
			log.Println(err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(actor); err != nil {
		http.Error(w, "failed to encode json", http.StatusInternalServerError)
		return
	}
}

// DELETE /actors/{id}
func (handler *ActorHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	force := r.URL.Query().Get("force") == "true"

	err = handler.service.Delete(id, force)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "actor not found", http.StatusNotFound)
			return
		}

		// Actor has movies and force=true was not specified.
		if strings.HasPrefix(err.Error(), "unable to delete actor") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		log.Println(err)
		http.Error(w, "failed to delete actor", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// PATCH /actors/{id}
func (handler *ActorHandlers) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var actor models.Actor
	if err := json.NewDecoder(r.Body).Decode(&actor); err != nil {
		http.Error(w, "JSON format error", http.StatusBadRequest)
		return
	}

	if actor.BirthDate != "" {
		if err := validateBirthDate(actor.BirthDate); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Always use the ID from the URL.
	actor.ID = id

	if err := handler.service.Update(actor); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
