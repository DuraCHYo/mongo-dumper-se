package pkg

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
)

func CreateBackup(dbConnectionURL string, archivePath string) (backupStatus bool, err error) {
	binary, err := resolveTool("mongodump")
	if err != nil {
		return false, err
	}

	archiveDir := filepath.Dir(archivePath)
	tempFile, err := os.CreateTemp(archiveDir, "."+filepath.Base(archivePath)+".tmp-*")
	if err != nil {
		return false, err
	}
	tempPath := tempFile.Name()
	if err := tempFile.Close(); err != nil {
		os.Remove(tempPath)
		return false, err
	}
	renamed := false
	defer func() {
		if !renamed {
			os.Remove(tempPath)
		}
	}()

	archiveArg := fmt.Sprintf("--archive=%s", tempPath)
	cmd := exec.Command(binary, "--uri", dbConnectionURL, archiveArg, "--gzip")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	slog.Info("Running mongodump", "binary", binary, "archive", tempPath)
	if err := cmd.Run(); err != nil {
		slog.Error("Failed to create dump:", "error", err)
		return false, err
	}
	if err := os.Rename(tempPath, archivePath); err != nil {
		slog.Error("Failed to move dump to archive:", "error", err)
		return false, err
	}
	renamed = true
	return true, nil
}
