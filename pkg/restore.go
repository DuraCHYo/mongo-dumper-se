package pkg

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
)

func RestoreBackup(dbConnectionURL string, dbDumpArchivePath string, DBName string) (restoredRecords int, restoreStatus bool, err error) {
	binary, err := resolveTool("mongorestore")
	if err != nil {
		return 0, false, err
	}

	archivePath := fmt.Sprintf("--archive=%s", filepath.Join(dbDumpArchivePath, DBName+".bson.gz"))
	cmd := exec.Command(binary, "--uri", dbConnectionURL, archivePath, "--gzip")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	slog.Info(cmd.String())
	if err := cmd.Run(); err != nil {
		slog.Error("Failed to restore dump:", "error", err)
		return 0, false, err
	}
	return 1, true, nil
}
