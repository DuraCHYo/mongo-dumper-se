package pkg

import (
	"errors"
)

func RestoreBackup(dbConnectionURL string) (restoredRecords int, restoreStatus bool, err error) {
	return 1, true, errors.New("error")
}
