package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// unsafeFileNameChars matches every character that is not allowed in a
// kubeconfig file name derived from a cluster name.
var unsafeFileNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// kubeconfigFileName returns a file name for the kubeconfig of a cluster,
// derived from its name (falling back to its ID). The cluster name comes from
// the API, so it is reduced to [A-Za-z0-9._-] without leading dots: the
// result is always a single path element that stays inside the target
// directory and is never "." or "..".
func kubeconfigFileName(name, id string) string {
	for _, candidate := range []string{name, id} {
		s := strings.TrimLeft(unsafeFileNameChars.ReplaceAllString(candidate, "-"), ".")
		if s != "" {
			return s
		}
	}
	return "kubeconfig"
}

// backupFile copies an existing file to "<path>.bak-<timestamp>" with mode
// 0600 and returns the backup path. It returns "" when the file does not
// exist or already has the given content, so nothing would be lost.
func backupFile(path string, newContent []byte, now time.Time) (string, error) {
	current, err := os.ReadFile(path) //nolint:gosec // path is built by the caller under ~/.kube
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	if string(current) == string(newContent) {
		return "", nil
	}
	backup := fmt.Sprintf("%s.bak-%s", path, now.Format("20060102-150405"))
	if err := os.WriteFile(backup, current, FilePermConfig); err != nil { //nolint:gosec // backup sits next to path, which the caller builds under ~/.kube
		return "", fmt.Errorf("writing backup %s: %w", backup, err)
	}
	return backup, nil
}

// kubeconfigPaths returns the per-cluster kubeconfig path and the default
// config path inside kubeDir.
func kubeconfigPaths(kubeDir, clusterName, clusterID string) (clusterFile, defaultFile string) {
	return filepath.Join(kubeDir, kubeconfigFileName(clusterName, clusterID)), filepath.Join(kubeDir, "config")
}
