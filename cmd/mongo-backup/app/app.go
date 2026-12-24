package app

import (
	"flag"
	"log/slog"
	"os"

	"github.com/durachyo/mongo-dumper-se/pkg"
)

func Run() {
	action := flag.String("action", "create", "Action to perform")
	dbUrl := flag.String("url", os.Getenv("DATABASE_CONNECTION_STRING"), "MongoDB database connection URL")

	flag.Parse()

	switch *action {
	case "create":
		pkg.CreateBackup(*dbUrl)
	case "restore":
		pkg.RestoreBackup(*dbUrl) 
	default:
		os.Exit(1)
		slog.Error("invalid action", "action", *action)
	}

}
