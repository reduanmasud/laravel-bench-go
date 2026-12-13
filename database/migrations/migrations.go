package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_13_000000_create_todos_table", Run: createTodosTable},
	{Name: "2026_12_13_000001_create_worlds_table", Run: createWorldsTable},
	{Name: "2026_12_13_000002_seed_worlds_table", Run: seedWorldsTable},
	{Name: "2026_12_13_000003_seed_todos_table", Run: seedTodosTable},
}
