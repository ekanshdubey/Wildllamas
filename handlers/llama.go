package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"ekansh/models"
	"github.com/go-chi/chi/v5"
)

type CreateLlamaRequest struct {
	Name              string    `json:"name"`
	DateOfBirth       time.Time `json:"date_of_birth"`
	LastSeenTimestamp time.Time `json:"last_seen_timestamp"`
	LastSeenLat       float64   `json:"last_seen_lat"`
	LastSeenLon       float64   `json:"last_seen_lon"`
}

type CreateSightingRequest struct {
	Timestamp time.Time `json:"timestamp"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	ImageURL  string    `json:"image_url"`
}

func CreateLlamaHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateLlamaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	llama, err := models.CreateLlama(req.Name, req.DateOfBirth, req.LastSeenTimestamp, req.LastSeenLat, req.LastSeenLon)
	if err != nil {
		http.Error(w, "Could not create llama: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(llama)
}

func ListLlamasHandler(w http.ResponseWriter, r *http.Request) {
	llamas, err := models.GetAllLlamas()
	if err != nil {
		http.Error(w, "Could not fetch llamas: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(llamas)
}

func CreateSightingHandler(w http.ResponseWriter, r *http.Request) {
	llamaID := chi.URLParam(r, "id")
	if llamaID == "" {
		http.Error(w, "Llama ID is required", http.StatusBadRequest)
		return
	}

	// Check if llama exists
	llama, err := models.GetLlamaByID(llamaID)
	if err != nil {
		http.Error(w, "Error checking llama: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if llama == nil {
		http.Error(w, "Llama not found", http.StatusNotFound)
		return
	}

	var req CreateSightingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.ImageURL == "" {
		http.Error(w, "Image URL is required", http.StatusBadRequest)
		return
	}

	sighting, err := models.CreateSighting(llamaID, req.Timestamp, req.Lat, req.Lon, req.ImageURL)
	if err != nil {
		http.Error(w, "Could not create sighting: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sighting)
}

func ListSightingHandler(w http.ResponseWriter, r *http.Request) {
	llamaID := chi.URLParam(r, "id")
	if llamaID == "" {
		http.Error(w, "Llama ID is required", http.StatusBadRequest)
		return
	}

	// Check if llama exists
	llama, err := models.GetLlamaByID(llamaID)
	if err != nil {
		http.Error(w, "Error checking llama: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if llama == nil {
		http.Error(w, "Llama not found", http.StatusNotFound)
		return
	}

	sightings, err := models.GetSightingsByLlamaID(llamaID)
	if err != nil {
		http.Error(w, "Could not fetch sightings: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sightings)
}
