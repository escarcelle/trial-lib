package greeting

import "testing"

func TestTwoAtOnce(t *testing.T) {
	n, done := 0, make(chan struct{})
	go func() { n++; close(done) }()
	n++
	<-done
	t.Log(n)
}
