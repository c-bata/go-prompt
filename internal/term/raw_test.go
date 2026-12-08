//go:build !windows
// +build !windows

package term

import (
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func TestRawTermiosDoesNotMutateOriginal(t *testing.T) {
	orig := &unix.Termios{}
	orig.Lflag = syscall.ECHO | syscall.ICANON | syscall.ISIG

	raw := rawTermios(orig)
	if raw == orig {
		t.Fatal("raw termios aliases the saved original")
	}
	if orig.Lflag&syscall.ECHO == 0 || orig.Lflag&syscall.ICANON == 0 {
		t.Fatal("original termios was mutated")
	}
	if raw.Lflag&syscall.ECHO != 0 || raw.Lflag&syscall.ICANON != 0 || raw.Lflag&syscall.ISIG != 0 {
		t.Fatal("raw termios still has cooked input flags")
	}
	if raw.Cflag&syscall.CS8 == 0 {
		t.Fatal("raw termios was not set to 8-bit characters")
	}
}
