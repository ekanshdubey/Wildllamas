package models

import (
	"database/sql"
	"time"

	"ekansh/db"
	"github.com/google/uuid"
)

type Llama struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	DateOfBirth        time.Time `json:"date_of_birth"`
	LastSeenTimestamp  time.Time `json:"last_seen_timestamp"`
	LastSeenLat        float64   `json:"last_seen_lat"`
	LastSeenLon        float64   `json:"last_seen_lon"`
}

func CreateLlama(name string, dateOfBirth time.Time, lastSeenTimestamp time.Time, lastSeenLat, lastSeenLon float64) (*Llama, error) {
	id := uuid.New().String()
	_, err := db.DB.Exec(`
		INSERT INTO llamas (id, name, date_of_birth, last_seen_timestamp, last_seen_lat, last_seen_lon) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		id, name, dateOfBirth, lastSeenTimestamp, lastSeenLat, lastSeenLon)
	if err != nil {
		return nil, err
	}
	return &Llama{
		ID:                id,
		Name:              name,
		DateOfBirth:       dateOfBirth,
		LastSeenTimestamp: lastSeenTimestamp,
		LastSeenLat:       lastSeenLat,
		LastSeenLon:       lastSeenLon,
	}, nil
}

func GetAllLlamas() ([]Llama, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, date_of_birth, last_seen_timestamp, last_seen_lat, last_seen_lon 
		FROM llamas ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var llamas []Llama
	for rows.Next() {
		var l Llama
		err := rows.Scan(&l.ID, &l.Name, &l.DateOfBirth, &l.LastSeenTimestamp, &l.LastSeenLat, &l.LastSeenLon)
		if err != nil {
			return nil, err
		}
		llamas = append(llamas, l)
	}
	return llamas, nil
}

func GetLlamaByID(id string) (*Llama, error) {
	var l Llama
	err := db.DB.QueryRow(`
		SELECT id, name, date_of_birth, last_seen_timestamp, last_seen_lat, last_seen_lon 
		FROM llamas WHERE id = $1`, id).
		Scan(&l.ID, &l.Name, &l.DateOfBirth, &l.LastSeenTimestamp, &l.LastSeenLat, &l.LastSeenLon)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

func UpdateLlamaLastSeen(id string, timestamp time.Time, lat, lon float64) error {
	_, err := db.DB.Exec(`
		UPDATE llamas 
		SET last_seen_timestamp = $2, last_seen_lat = $3, last_seen_lon = $4 
		WHERE id = $1`, id, timestamp, lat, lon)
	return err
}
