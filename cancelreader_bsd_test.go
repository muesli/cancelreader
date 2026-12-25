//go:build darwin || freebsd || netbsd || openbsd || dragonfly
// +build darwin freebsd netbsd openbsd dragonfly

package cancelreader

import (
	"io"
	"os"
	"testing"
	"time"
)

func TestReaderRegularFileEOF(t *testing.T) {
	// https://github.com/muesli/cancelreader/issues/30
	f, err := os.CreateTemp(t.TempDir(), "cancelreader-eof-")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("hello"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	cr, err := NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer cr.Close()

	done := make(chan struct{})
	var data []byte
	var readErr error
	go func() {
		defer close(done)
		data, readErr = io.ReadAll(cr)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reading regular file blocked before EOF")
	}
	if readErr != nil {
		t.Fatalf("expected nil error, got %v", readErr)
	}
	if string(data) != "hello" {
		t.Fatalf("expected %q, got %q", "hello", string(data))
	}
}
