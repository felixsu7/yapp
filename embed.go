package yapp

import (
	"embed"

	migrate "github.com/rubenv/sql-migrate"
)

//go:embed service/datalayer/migrations/*
var dbMigrations embed.FS

//go:embed public/*
var embeddedPublic embed.FS

func Migrations() migrate.EmbedFileSystemMigrationSource {
	return migrate.EmbedFileSystemMigrationSource{
		FileSystem: dbMigrations,
		Root:       "service/datalayer/migrations/sqlite",
	}
}

func PublicFiles() embed.FS {
	return embeddedPublic
}
