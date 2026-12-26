package app

import (
	"flag"
	"log/slog"
	"os"

	"github.com/durachyo/mongo-dumper-se/internal"
	"github.com/durachyo/mongo-dumper-se/pkg"
)

func Run() {
	action := flag.String("action", "create", "Action to perform (can be create or restore)")
	dbUrl := flag.String("url", os.Getenv("DATABASE_CONNECTION_STRING"), "MongoDB database connection URL")
	inventoryFile := flag.String("inv", "inventory.yml", "YAML inventory file")
	dbDumpArchivePath := flag.String("archivePath", ".", "Путь до архива с бэкапом")

	flag.Parse()
	var dbConnectionString string
	mongoDBName := "mongodb"
	if *dbUrl == "" {
		dbConnectionString, mongoDBName = internal.CreateConnectionURI(*inventoryFile)
	} else {
		dbConnectionString = *dbUrl
	}
	switch *action {
	case "create":
		status, err := pkg.CreateBackup(dbConnectionString, *dbDumpArchivePath, mongoDBName)
		if err != nil {
			slog.Error("Error creating backup", "error", err)
			os.Exit(1)
		}
		slog.Info("Backup created successful", "success", status)
	case "restore":
		_, status, err := pkg.RestoreBackup(dbConnectionString, *dbDumpArchivePath, mongoDBName)
		if err != nil {
			slog.Error("Error restoring backup", "error", err)
			os.Exit(1)
		}
		slog.Info("Backup restore successful", "success", status)
	default:
		slog.Error("invalid action", "action", *action)
		os.Exit(1)
	}

}
