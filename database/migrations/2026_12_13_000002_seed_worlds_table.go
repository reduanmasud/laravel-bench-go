package migrations

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

// Every runtime seeds the same rows: random_number = (id * 7919) % 10000 + 1...
func seedWorldsTable(ctx context.Context) error {
	for start := 1; start <= models.WorldCount; start += 1000 {
		values := make([]string, 0, 1000)
		for id := start; id < start+1000 && id <= models.WorldCount; id++ {
			values = append(values, "("+strconv.Itoa(id)+","+strconv.Itoa(id*7919%10000+1)+")")
		}

		if _, err := db.Exec(ctx, "insert into worlds (id, random_number) values "+strings.Join(values, ",")); err != nil {
			return err
		}
	}

	return nil
}
