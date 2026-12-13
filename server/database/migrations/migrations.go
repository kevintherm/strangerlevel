package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_120000_create_safety_tables", Run: createSafetyTables},
}
