package models

import (
	"time"

	"ekansh/db"
	"github.com/google/uuid"
)

type Sighting struct {
	ID       string    `json:"id"`
	LlamaID  string    `json:"llama_id"`
	Timestamp time.Time `json:"timestamp"`
	Lat      float64   `json:"lat"`
	Lon      float64   `json:"lon"`
	ImageURL string    `json:"image_url"`
}

func CreateSighting(llamaID string, timestamp time.Time, lat, lon float64, imageURL string) (*Sighting, error) {
	id := uuid.New().String()
	_, err := db.DB.Exec(`
		INSERT INTO sightings (id, llama_id, timestamp, lat, lon, image_url) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		id, llamaID, timestamp, lat, lon, imageURL)
	if err != nil {
		return nil, err
	}

	// Update the llama's last seen information
	err = UpdateLlamaLastSeen(llamaID, timestamp, lat, lon)
	if err != nil {
		return nil, err
	}

	return &Sighting{
		ID:       id,
		LlamaID:  llamaID,
		Timestamp: timestamp,
		Lat:      lat,
		Lon:      lon,
		ImageURL: imageURL,
	}, nil
}

func GetSightingsByLlamaID(llamaID string) ([]Sighting, error) {
	rows, err := db.DB.Query(`
		SELECT id, llama_id, timestamp, lat, lon, image_url 
		FROM sightings 
		WHERE llama_id = $1 
		ORDER BY timestamp DESC`, llamaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sightings []Sighting
	for rows.Next() {
		var s Sighting
		err := rows.Scan(&s.ID, &s.LlamaID, &s.Timestamp, &s.Lat, &s.Lon, &s.ImageURL)
		if err != nil {
			return nil, err
		}
		sightings = append(sightings, s)
	}
	return sightings, nil
}
