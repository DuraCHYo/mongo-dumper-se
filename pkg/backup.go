package pkg

import (
	"fmt"
	"log/slog"
	"os/exec"
)

func CreateBackup(dbConnectionURL string) (dbArchivePath string, backupStatus bool, err error) {
	archivePath := fmt.Sprintf("--archive=%s", "/Users/depishev/Documents/pet-projects/mongo-dumper-se/tests/dump.gzip")

	cmd := exec.Command("/Users/depishev/Documents/pet-projects/mongo-dumper-se/binaries/mongodump", "--uri", dbConnectionURL, archivePath, "--gzip")
	fmt.Println(cmd.String())
	if err := cmd.Run(); err != nil {
		slog.Error("Failed to create dump:", "error", err)
		return "", false, err
	}
	return "/tmp/myapp/data", true, nil
}
