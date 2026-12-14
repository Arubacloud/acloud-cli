package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKubeconfigFileName(t *testing.T) {
	cases := []struct {
		name, id, want string
	}{
		{"production-cluster", "kaas-1", "production-cluster"},
		{"my.cluster_01", "kaas-1", "my.cluster_01"},
		{"../.bashrc", "kaas-1", "-.bashrc"},
		{"../../etc/passwd", "kaas-1", "-..-etc-passwd"},
		{"..", "kaas-1", "kaas-1"},
		{".", "kaas-1", "kaas-1"},
		{".hidden", "kaas-1", "hidden"},
		{"a/b\\c d", "kaas-1", "a-b-c-d"},
		{"", "kaas-1", "kaas-1"},
		{"", "", "kubeconfig"},
	}
	for _, tc := range cases {
		got := kubeconfigFileName(tc.name, tc.id)
		if got != tc.want {
			t.Errorf("kubeconfigFileName(%q, %q) = %q, want %q", tc.name, tc.id, got, tc.want)
		}
		if filepath.Base(got) != got || got == "." || got == ".." {
			t.Errorf("kubeconfigFileName(%q, %q) = %q is not a single safe path element", tc.name, tc.id, got)
		}
	}
}

func TestKubeconfigPaths_StayInsideKubeDir(t *testing.T) {
	kubeDir := t.TempDir()
	for _, name := range []string{"../.bashrc", "../../x", "/etc/passwd", ".."} {
		clusterFile, defaultFile := kubeconfigPaths(kubeDir, name, "kaas-1")
		if filepath.Dir(clusterFile) != kubeDir {
			t.Errorf("name %q: cluster file %q is outside %q", name, clusterFile, kubeDir)
		}
		if defaultFile != filepath.Join(kubeDir, "config") {
			t.Errorf("default file = %q", defaultFile)
		}
	}
}

func TestBackupFile(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 15, 0, 0, time.UTC)

	t.Run("missing file needs no backup", func(t *testing.T) {
		got, err := backupFile(filepath.Join(t.TempDir(), "config"), []byte("new"), now)
		if err != nil || got != "" {
			t.Fatalf("got %q, %v; want no backup", got, err)
		}
	})

	t.Run("same content needs no backup", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "config")
		if err := os.WriteFile(p, []byte("same"), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := backupFile(p, []byte("same"), now)
		if err != nil || got != "" {
			t.Fatalf("got %q, %v; want no backup", got, err)
		}
	})

	t.Run("different content is copied with mode 0600", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "config")
		if err := os.WriteFile(p, []byte("old clusters"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := backupFile(p, []byte("new cluster"), now)
		if err != nil {
			t.Fatal(err)
		}
		if want := p + ".bak-20261214-101500"; got != want {
			t.Fatalf("backup path = %q, want %q", got, want)
		}
		data, err := os.ReadFile(got)
		if err != nil || string(data) != "old clusters" {
			t.Fatalf("backup content = %q, %v", data, err)
		}
		if fi, err := os.Stat(got); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("backup mode = %v, %v; want 0600", fi.Mode().Perm(), err)
		}
	})
}
