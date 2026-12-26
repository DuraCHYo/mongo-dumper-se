package pkg

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
)

func CreateBackup(dbConnectionURL string, dbDumpArchivePath string, DBName string) (backupStatus bool, err error) {
	binary, err := resolveTool("mongodump")
	if err != nil {
		return false, err
	}

	archivePath := fmt.Sprintf("--archive=%s", filepath.Join(dbDumpArchivePath, DBName+".bson.gz"))
	cmd := exec.Command(binary, "--uri", dbConnectionURL, archivePath, "--gzip")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	slog.Info(cmd.String())
	if err := cmd.Run(); err != nil {
		slog.Error("Failed to create dump:", "error", err)
		return false, err
	}
	return true, nil
}
