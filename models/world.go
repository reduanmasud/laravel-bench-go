package models

type World struct {
	ID           int64 `json:"id"`
	RandomNumber int64 `json:"randomNumber"`
}

// WorldCount is the number of rows the worlds migration seeds...
const WorldCount = 10000
