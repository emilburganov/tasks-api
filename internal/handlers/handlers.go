package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tasks-api/internal/database"
	"tasks-api/internal/models"
)

type Handlers struct {
	store *database.TaskStore
}

func NewHandler(store *database.TaskStore) *Handlers {
	return &Handlers{
		store: store,
	}
}

func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func (h *Handlers) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.GetAll()

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server error in GetAllTasks")
		return
	}

	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	stringID := pathParts[0]
	id, err := strconv.Atoi(stringID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	task, err := h.store.GetByID(id)

	if err != nil && strings.Contains(err.Error(), "not found") {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server error in GetTask")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input models.CreateTaskInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		respondWithError(w, http.StatusUnprocessableEntity, "incorrect data")
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		respondWithError(w, http.StatusUnprocessableEntity, "title is required field")
		return
	}

	task, err := h.store.Create(input)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server error in CreateTask")
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	stringID := pathParts[0]
	id, err := strconv.Atoi(stringID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var input models.UpdateTaskInput

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		respondWithError(w, http.StatusUnprocessableEntity, "incorrect data")
		return
	}

	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		respondWithError(w, http.StatusUnprocessableEntity, "title in required field")
		return
	}

	task, err := h.store.Update(id, input)

	if err != nil && strings.Contains(err.Error(), "not found") {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server error in UpdateTask")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	stringID := pathParts[0]
	id, err := strconv.Atoi(stringID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	err = h.store.Delete(id)

	if err != nil && strings.Contains(err.Error(), "not found") {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server error in DeleteTask")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "success"})
}
