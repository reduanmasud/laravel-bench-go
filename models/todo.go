package models

import "time"

// TodoSeedCount is how many todos every runtime seeds, so search has rows to look through.
const TodoSeedCount = 10000

// TodoPageSize is the most todos the list shows: the newest ones, or the newest that match a search.
const TodoPageSize = 50

type Todo struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
