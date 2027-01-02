package filesafe

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/escarcelle/trial-lib/core/filesafe/internal/testhook"
)

// CheckMounted reports whether what is written into dir outlives the container that the
// program runs in. It answers an error matching ErrNotMounted for a folder that nobody has
// mounted, also for one that is not there yet, for one in a volume without a name, which
// Docker makes by itself and the next container does not find again, and for one that somebody
// has deleted on the machine while the container runs. A program that would keep a key or a
// store there loses it with its next update, so it refuses to begin one.
//
// It answers nil outside a container, below /tmp and /var/tmp, where nobody expects that
// anything stays, and for whatever somebody has mounted, a tmpfs or an emptyDir of Kubernetes
// included: how long that stays is theirs to know. A system whose own root is made of layers,
// as OpenWrt's is, counts as a container. Any other error says that it could not look, and is
// no sign of either.
func CheckMounted(dir string) error {
	there, err := filepath.Abs(dir)
	if err != nil {
		return ReduceOSError(err)
	}
	asked := there
	for {
		p, err := filepath.EvalSymlinks(there)
		if err == nil {
			there = p
			break
		}
		if errors.Is(err, fs.ErrPermission) { // what is above it says enough
			there = asked
			break
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return ReduceOSError(err)
		}
		there = filepath.Dir(there)
	}
	if m := testhook.Mounts.Load(); m != nil {
		return stays(there, *m, false)
	}
	if temporary(there) {
		return nil
	}
	b, _ := os.ReadFile("/proc/self/mountinfo") // nothing read is nothing known
	return stays(there, string(b), slices.ContainsFunc([]string{"/.dockerenv", "/run/.containerenv"}, func(p string) bool { _, err := os.Stat(p); return err == nil }))
}

func temporary(dir string) bool {
	return strings.HasPrefix(dir+"/", "/tmp/") || strings.HasPrefix(dir+"/", "/var/tmp/")
}

// stays judges dir by what the kernel says is mounted, and by whether Docker or Podman has
// left its sign that this is a container.
func stays(dir, mounts string, container bool) error {
	m := mountOf(mounts, dir)
	switch {
	case strings.HasSuffix(m.from, "//deleted"): // as proc_pid_mountinfo(5) writes it
		return fmt.Errorf("%w: it was deleted on the machine", ErrNotMounted)
	case !container && !m.layers:
		return nil
	case m.at == "/":
		return fmt.Errorf("%w: it is a part of the container", ErrNotMounted)
	case unnamedVolume.MatchString(m.from):
		return fmt.Errorf("%w: it is in a volume without a name", ErrNotMounted)
	}
	return nil
}

// unnamedVolume is where Docker and Podman keep a volume that an image has declared and nobody
// has given a name.
var unnamedVolume = regexp.MustCompile(`/[0-9a-f]{64}/_data(/|$)`)

// mount is the one a folder lies in: where that is, and what of its file system is there.
type mount struct {
	at, from string
	layers   bool // the root is made of layers, as every runtime of containers has it by default
}

// mountOf reads proc_pid_mountinfo(5). The later one of two at the same place covers the
// other.
func mountOf(mounts, dir string) (m mount) {
	for line := range strings.Lines(mounts) {
		left, right, _ := strings.Cut(line, " - ")
		f, system := strings.Fields(left), strings.Fields(right)
		if len(f) < 5 || len(system) == 0 {
			continue
		}
		p := unquote.Replace(f[4])
		if p == "/" && strings.Contains(system[0], "overlay") {
			m.layers = true
		}
		if (p == "/" || p == dir || strings.HasPrefix(dir, p+"/")) && len(p) >= len(m.at) {
			m.at, m.from = p, unquote.Replace(f[3])
		}
	}
	return m
}

// unquote is for the signs that the kernel writes as a number.
var unquote = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
