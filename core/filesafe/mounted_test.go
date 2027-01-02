package filesafe_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/escarcelle/trial-lib/core/filesafe"
	"github.com/escarcelle/trial-lib/core/filesafe/filesafetest"
)

// The lines are those of proc_pid_mountinfo(5), as Docker and Podman make them.
func TestCheckMounted(t *testing.T) {
	const root = "1 0 0:50 / / rw - overlay overlay rw\n"
	id := strings.Repeat("0123456789abcdef", 4)
	at := func(from, to string) string { return fmt.Sprintf("2 1 8:1 %s %s rw - ext4 /dev/sda1 rw\n", from, to) }
	for name, tt := range map[string]struct {
		folder  string
		mounts  func(dir string) string
		refused bool
	}{
		"nothing is mounted":                            {"data", func(string) string { return root }, true},
		"nothing is mounted, and the folder is missing": {"", func(string) string { return root }, true},
		"the folder below a mount is missing":           {"", func(d string) string { return root + at("/srv", filepath.Dir(filepath.Dir(d))) }, false},
		"a computer without containers":                 {"data", func(string) string { return "1 0 8:1 / / rw - ext4 /dev/sda1 rw\n" }, false},
		"another folder that begins the same":           {"data", func(d string) string { return root + at("/srv/x", strings.TrimSuffix(d, "a")) }, true},
		"a folder of the machine":                       {"data", func(d string) string { return root + at("/srv/app", d) }, false},
		"a folder further up":                           {"data", func(d string) string { return root + at("/srv", filepath.Dir(d)) }, false},
		"a volume with a name":                          {"data", func(d string) string { return root + at("/var/lib/docker/volumes/app_data/_data", d) }, false},
		"a volume without a name":                       {"data", func(d string) string { return root + at("/var/lib/docker/volumes/"+id+"/_data", d) }, true},
		"one on a disk of its own":                      {"data", func(d string) string { return root + at("/"+id+"/_data", d) }, true},
		"a folder over a volume without a name":         {"data", func(d string) string { return root + at("/var/lib/docker/volumes/"+id+"/_data", d) + at("/srv/app", d) }, false},
		"a folder that was deleted on the machine":      {"data", func(d string) string { return root + at("/srv/app//deleted", d) }, true},
		"a name with a space":                           {"my data", func(d string) string { return root + at("/srv/app", strings.ReplaceAll(d, " ", `\040`)) }, false},
		"a folder in memory that somebody has mounted":  {"data", func(d string) string { return root + "3 1 0:60 / " + d + " rw - tmpfs tmpfs rw\n" }, false},
		"a kernel that does not say what is mounted":    {"data", func(string) string { return "" }, false},
		"a line that is cut":                            {"data", func(d string) string { return root + "2 1 8:1 /srv\n" }, true},
	} {
		t.Run(name, func(t *testing.T) {
			up, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(up, "missing", "data")
			if tt.folder != "" {
				dir = filepath.Join(up, tt.folder)
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			link := filepath.Join(up, "link")
			if err := os.Symlink(dir, link); err != nil {
				t.Fatal(err)
			}
			t.Chdir(up)
			filesafetest.Mounts(t, tt.mounts(dir))
			rel, err := filepath.Rel(up, dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range []string{dir, filepath.Join(dir, "keys"), rel} {
				if err := filesafe.CheckMounted(d); errors.Is(err, filesafe.ErrNotMounted) != tt.refused || !tt.refused && err != nil {
					t.Errorf("CheckMounted(%s) = %v, want it refused: %v", d, err, tt.refused)
				} else if err != nil && strings.Contains(err.Error(), up) {
					t.Errorf("the error names the path: %v", err)
				}
			}
			if tt.folder == "" {
				return
			}
			if err := filesafe.CheckMounted(link); errors.Is(err, filesafe.ErrNotMounted) != tt.refused {
				t.Errorf("through a link: %v, want it refused: %v", err, tt.refused)
			}
		})
	}
}

// A file on the way to the folder says no more than a folder that is missing.
func TestCheckMounted_belowAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	filesafetest.Mounts(t, "1 0 0:50 / / rw - overlay overlay rw\n")
	if err := filesafe.CheckMounted(filepath.Join(file, "keys")); !errors.Is(err, filesafe.ErrNotMounted) {
		t.Errorf("CheckMounted below a file = %v, want ErrNotMounted", err)
	}
}

func TestCheckMounted_cannotLook(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "loop")
	if err := os.Symlink(dir, dir); err != nil {
		t.Fatal(err)
	}
	if err := filesafe.CheckMounted(dir); err == nil || errors.Is(err, filesafe.ErrNotMounted) || strings.Contains(err.Error(), dir) {
		t.Errorf("CheckMounted of a link to itself = %v, want an error that names no path and does not say that it is not mounted", err)
	}
}
