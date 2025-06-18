package yapp

import (
	"embed"

	migrate "github.com/rubenv/sql-migrate"
)

//go:embed store/migrations/*
var dbMigrations embed.FS

//go:embed public/*
var embeddedPublic embed.FS

func Migrations() migrate.EmbedFileSystemMigrationSource {
	return migrate.EmbedFileSystemMigrationSource{
		FileSystem: dbMigrations,
		Root:       "migrations/sqlite",
	}
}

func PublicFiles() embed.FS {
	return embeddedPublic
}
