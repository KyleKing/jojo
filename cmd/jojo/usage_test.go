package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kyleking/aragonite/keyusage"
)

func TestInvokeLogsFlagNamesNotValues(t *testing.T) {
	t.Parallel()

	fs := flag.NewFlagSet("jojo", flag.ContinueOnError)
	fs.String("repo", ".", "")

	dir := t.TempDir()
	rec := keyusage.Open("jojo", keyusage.WithDir(dir))
	rec.Invoke(cliRoot(fs), []string{"keys", "--repo", "/secret/path"})

	if err := rec.Close(); err != nil {
		t.Fatal(err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil || len(files) != 1 {
		t.Fatalf("log files = %v, %v", files, err)
	}

	logged, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(logged), "jojo keys --repo") || strings.Contains(string(logged), "/secret/path") {
		t.Fatalf("log = %s", logged)
	}
}

func TestUsageNamesEveryFlagAndCommand(t *testing.T) {
	t.Parallel()

	fs := flag.NewFlagSet("jojo", flag.ContinueOnError)
	fs.String("repo", ".", "`path` of the repository to browse")
	fs.Bool("version", false, "print the version")

	var out strings.Builder

	if err := usage(&out, fs); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"Usage:", "--repo <path>", "--version  ", keysCommand, "Press ? in the app"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("usage lacks %q:\n%s", want, out.String())
		}
	}
}
