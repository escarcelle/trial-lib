package greeting

import (
	"os"
	"testing"
	"time"
)

func TestQueue(t *testing.T) {
	if os.Getenv("GITHUB_EVENT_NAME") == "merge_group" {
		time.Sleep(90 * time.Second)
		t.Fatal("this one has to fail in the queue, and only there")
	}
}
