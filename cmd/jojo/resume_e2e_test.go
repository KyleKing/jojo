package main_test

import (
	"strings"
	"syscall"
	"testing"
)

func TestResume_RedrawsAfterStopAndContinue(t *testing.T) {
	t.Parallel()

	env := isolated(t)
	dir := historyRepo(t, env, 5)
	sz := size{100, 20}

	sc := open(t, sz, dir, env)
	sc.awaitFrame("the log", func(f []string) bool {
		return strings.Contains(strings.Join(f, "\n"), "commit number 1")
	})

	if err := sc.cmd.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}

	sc.resize(sz, "")

	if err := sc.cmd.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}

	sc.awaitFrame("the log redrawn on a blank terminal", func(f []string) bool {
		return strings.Contains(strings.Join(f, "\n"), "commit number 1")
	})

	sc.quit()
}
