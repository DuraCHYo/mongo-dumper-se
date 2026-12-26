package pkg

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

func RestoreBackup(dbConnectionURL string, archivePath string) (restoreStatus bool, err error) {
	binary, err := resolveTool("mongorestore")
	if err != nil {
		return false, err
	}

	archiveArg := fmt.Sprintf("--archive=%s", archivePath)
	cmd := exec.Command(binary, "--uri", dbConnectionURL, archiveArg, "--gzip")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	slog.Info("Running mongorestore", "binary", binary, "archive", archivePath)
	if err := cmd.Run(); err != nil {
		slog.Error("Failed to restore dump:", "error", err)
		return false, err
	}
	return true, nil
}
