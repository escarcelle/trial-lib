package filesafe

import (
	"errors"
	"testing"
)

// The root of a container need not be made of layers: on btrfs or zfs it is a snapshot. Then
// the sign that Docker or Podman leaves counts.
func TestStays_bySign(t *testing.T) {
	const mounts = "1 0 0:50 /snap / rw - btrfs /dev/sda1 rw\n2 1 8:1 /srv/app /data rw - ext4 /dev/sdb1 rw\n"
	for dir, inContainer := range map[string]bool{"/data/keys": false, "/keys": true} {
		if err := stays(dir, mounts, true); errors.Is(err, ErrNotMounted) != inContainer {
			t.Errorf("%s in a container: %v, want it refused: %v", dir, err, inContainer)
		}
		if err := stays(dir, mounts, false); err != nil {
			t.Errorf("%s on a machine: %v, want nil", dir, err)
		}
	}
}

func TestTemporary(t *testing.T) {
	for dir, want := range map[string]bool{"/tmp": true, "/tmp/a/b": true, "/var/tmp/x": true, "/tmpx": false, "/var": false, "/": false, "/data/tmp/x": false} {
		if got := temporary(dir); got != want {
			t.Errorf("temporary(%s) = %v, want %v", dir, got, want)
		}
	}
}
