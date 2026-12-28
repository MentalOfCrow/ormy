package ormy_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The Go linker drops exported methods that nothing calls, but only while no reachable code looks
// methods up by a variable name. One such call in ormy makes every program that uses it bigger.
func TestLinkerDropsUnusedMethods(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}

	// go build runs outside this test, so the test cache doesn't know what it read. Looking at the
	// sources here makes go test run again when one of them changes.
	for _, pattern := range []string{"*.go", "*/*.go", "*/*/*.go"} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if _, err := os.Stat(file); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Windows needs the suffix. The empty -ldflags overrides a -s in GOFLAGS, which drops the symbols.
	bin := filepath.Join(t.TempDir(), "deadcode.exe")
	build := exec.Command("go", "build", "-ldflags=", "-o", bin, "./testdata/deadcode") //nolint:gosec // G204: bin is in t.TempDir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	symbols, err := exec.Command("go", "tool", "nm", bin).CombinedOutput() //nolint:gosec // G204: same path
	if err != nil {
		t.Fatalf("go tool nm: %v\n%s", err, symbols)
	}

	if !strings.Contains(string(symbols), "main.probe.Called") {
		t.Fatal("main.probe.Called is not in the symbol table, so this test can't tell what the linker dropped")
	}
	if strings.Contains(string(symbols), "main.probe.NeverCalled") {
		t.Error("the linker kept main.probe.NeverCalled: a MethodByName or Method call with a non-constant argument is reachable")
	}
}
