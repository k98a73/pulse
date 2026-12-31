package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_teams_table", Run: createTeamsTable},
	{Name: "0001_01_01_000004_add_team_id_to_users_table", Run: addTeamIDToUsersTable},
	{Name: "0001_01_01_000005_create_monitors_table", Run: createMonitorsTable},
	{Name: "0001_01_01_000006_create_checks_table", Run: createChecksTable},
	{Name: "0001_01_01_000007_create_uptime_daily_table", Run: createUptimeDailyTable},
	{Name: "0001_01_01_000008_add_checked_at_index_to_checks_table", Run: addCheckedAtIndexToChecksTable},
	{Name: "0001_01_01_000009_create_incidents_table", Run: createIncidentsTable},
	{Name: "0001_01_01_000010_add_target_to_checks_table", Run: addTargetToChecksTable},
	{Name: "0001_01_01_000011_create_notification_channels_table", Run: createNotificationChannelsTable},
	{Name: "0001_01_01_000012_add_ssl_to_monitors_table", Run: addSSLToMonitorsTable},
	{Name: "0001_01_01_000013_add_monitor_type_to_checks_table", Run: addMonitorTypeToChecksTable},
}
