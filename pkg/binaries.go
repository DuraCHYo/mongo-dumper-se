package pkg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const binariesDir = "binaries"

func resolveTool(name string) (string, error) {
	exeName := name
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}

	candidates := []string{filepath.Join(binariesDir, exeName)}
	if executable, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), binariesDir, exeName))
	}

	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
	}

	path, err := exec.LookPath(exeName)
	if err != nil {
		return "", fmt.Errorf("%s not found in %q or PATH: %w", exeName, binariesDir, err)
	}
	return path, nil
}
