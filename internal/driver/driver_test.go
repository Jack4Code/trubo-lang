package driver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGolden runs every testdata/*.trb program and compares what it
// prints with the matching .out file.
func TestGolden(t *testing.T) {
	// Tests run inside internal/driver, so testdata is two levels up.
	files, err := filepath.Glob("../../testdata/*.trb")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no .trb files found in testdata/")
	}

	for _, path := range files {
		name := filepath.Base(path)

		// Each program becomes its own subtest: TestGolden/hello.trb
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			wantPath := strings.TrimSuffix(path, ".trb") + ".out"
			want, err := os.ReadFile(wantPath)
			if err != nil {
				t.Fatalf("missing expected output: %v", err)
			}

			// Run the program, capturing its output in memory.
			var got bytes.Buffer
			if err := Run(src, &got); err != nil {
				t.Fatalf("%s: %v", name, err)
			}

			if got.String() != string(want) {
				t.Errorf("wrong output\n--- got ---\n%s\n--- want ---\n%s", got.String(), want)
			}
		})
	}
}
