package migrations

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

var todoAdjectives = []string{"Quick", "Urgent", "Weekly", "Daily", "Small", "Big", "Late", "Early", "Easy", "Hard"}

var todoNouns = []string{
	"report", "invoice", "meeting", "review", "backup", "deploy", "email", "call", "budget", "design",
	"test", "release", "update", "cleanup", "refactor", "audit", "plan", "demo", "fix", "launch",
}

// Every runtime seeds the same todos: "<adjective> <noun> <id>", where adjective = (id * 7) % 10
// and noun = (id * 13) % 20, and every third one is done. Searching one noun finds 500 of them.
func seedTodosTable(ctx context.Context) error {
	const at = "'2026-12-13 00:00:00'"

	for start := 1; start <= models.TodoSeedCount; start += 1000 {
		values := make([]string, 0, 1000)
		for id := start; id < start+1000 && id <= models.TodoSeedCount; id++ {
			completedAt := "null"
			if id%3 == 0 {
				completedAt = at
			}
			title := todoAdjectives[id*7%10] + " " + todoNouns[id*13%20] + fmt.Sprintf(" %d", id)
			values = append(values, fmt.Sprintf("(%d,'%s',%s,%s,%s)", id, title, completedAt, at, at))
		}

		if _, err := db.Exec(ctx, "insert into todos (id, title, completed_at, created_at, updated_at) values "+strings.Join(values, ",")); err != nil {
			return err
		}
	}

	return nil
}
