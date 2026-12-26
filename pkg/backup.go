package pkg

import (
	"fmt"
	"log/slog"
	"os/exec"
	"runtime"
)

func CreateBackup(dbConnectionURL string, dbDumpArchivePath string, DBName string) (backupStatus bool, err error) {
	archivePath := fmt.Sprintf("--archive=%s/%s.bson.gz", dbDumpArchivePath, DBName)
	if runtime.GOOS == "windows" {
		cmd := exec.Command("binaries/mongodump.exe", "--uri", dbConnectionURL, archivePath, "--gzip")
		slog.Info(cmd.String())
		if err := cmd.Run(); err != nil {
			slog.Error("Failed to create dump:", "error", err)
			return false, err
		}
		return true, nil
	} else {
		return false, nil
	}

}
