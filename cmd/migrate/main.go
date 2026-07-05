package main

import (
	"blog/internal/database/migration"
	"blog/pkg/config"
	"blog/pkg/database"
)

func main() {
	config.Set()
	database.Connect()
	migration.Migrate()
}
