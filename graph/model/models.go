package model

type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	CreatedAt string `json:"createdAt"`
}

type Llama struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	DateOfBirth       string  `json:"dateOfBirth"`
	LastSeenTimestamp string  `json:"lastSeenTimestamp"`
	LastSeenLat       float64 `json:"lastSeenLat"`
	LastSeenLon       float64 `json:"lastSeenLon"`
	Distance          float64 `json:"distance"`
}

type Sighting struct {
	ID        string  `json:"id"`
	LlamaID   string  `json:"llamaID"`
	Timestamp string  `json:"timestamp"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	ImageURL  string  `json:"imageURL"`
}

type AuthPayload struct {
	Token  string `json:"Token"`
	User  User `json:"User"`
}