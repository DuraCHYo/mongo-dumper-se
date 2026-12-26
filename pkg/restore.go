package pkg

import (
	"fmt"
	"log/slog"
	"os/exec"
	"runtime"
)

func RestoreBackup(dbConnectionURL string, dbDumpArchivePath string, DBName string) (restoredRecords int, restoreStatus bool, err error) {
	archivePath := fmt.Sprintf("--archive=%s/%s.bson.gz", dbDumpArchivePath, DBName)
	if runtime.GOOS == "windows" {
		cmd := exec.Command("binaries/mongorestore.exe", "--uri", dbConnectionURL, archivePath, "--gzip")
		slog.Info(cmd.String())
		if err := cmd.Run(); err != nil {
			slog.Error("Failed to restore dump:", "error", err)
			return 0, false, err
		}
		return 1, true, nil
	} else {
		return 0, false, nil
	}
}
