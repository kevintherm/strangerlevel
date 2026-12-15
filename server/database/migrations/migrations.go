package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_120000_create_safety_tables", Run: createSafetyTables},
	{Name: "2026_12_13_180000_create_saved_rooms_table", Run: createSavedRoomsTable},
	{Name: "2026_12_13_190000_create_daily_stats_table", Run: createDailyStatsTable},
	{Name: "2026_12_14_120000_create_contacts_tables", Run: createContactsTables},
	{Name: "2026_12_15_120000_create_admin_tables", Run: createAdminTables},
	{Name: "2026_12_15_180000_create_photos_table", Run: createPhotosTable},
}
