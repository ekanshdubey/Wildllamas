package model

import "time"

type User struct {
  ID        string    `json:"id" gorm:"primaryKey"`
  Username  string    `json:"username"`
  Email     string    `json:"email" gorm:"uniqueIndex"`
  Password  string    `json:"-"`
  CreatedAt time.Time `json:"createdAt"`
}

type Llama struct {
  ID                string    `json:"id" gorm:"primaryKey"`
  Name              string    `json:"name"`
  DateOfBirth       time.Time `json:"dateOfBirth"`
  LastSeenTimestamp time.Time `json:"lastSeenTimestamp"`
  LastSeenLat       float64   `json:"lastSeenLat"`
  LastSeenLon       float64   `json:"lastSeenLon"`
  Distance          float64   `json:"distance" gorm:"-"`
}

type Sighting struct {
  ID        string    `json:"id" gorm:"primaryKey"`
  LlamaID   string    `json:"llamaID"`
  Timestamp time.Time `json:"timestamp"`
  Lat       float64   `json:"lat"`
  Lon       float64   `json:"lon"`
  ImageURL  string    `json:"imageURL"`
}

type Register struct {
  Username string `json:"username"`
  Email    string `json:"email"`
  Password string `json:"password"`
}

type Login struct {
  Email    string `json:"email"`
  Password string `json:"password"`
}

type AuthPayload struct {
  Token string `json:"token"`
  User  User   `json:"user"`
}

type NewLlama struct {
  Name              string    `json:"name"`
  DateOfBirth       time.Time `json:"dateOfBirth"`
  LastSeenTimestamp time.Time `json:"lastSeenTimestamp"`
  LastSeenLat       float64   `json:"lastSeenLat"`
  LastSeenLon       float64   `json:"lastSeenLon"`
}

type NewSighting struct {
  LlamaID   string    `json:"llamaID"`
  Timestamp time.Time `json:"timestamp"`
  Lat       float64   `json:"lat"`
  Lon       float64   `json:"lon"`
}