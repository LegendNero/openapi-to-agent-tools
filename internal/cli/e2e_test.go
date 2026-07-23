package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestE2EPetstore(t *testing.T) {
	root := moduleRoot(t)
	bin := filepath.Join(t.TempDir(), "o2t")
	build := exec.Command("go", "build", "-o", bin, "./cmd/o2t")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	outDir := filepath.Join(t.TempDir(), "tools")
	spec := filepath.Join(root, "examples/petstore/openapi.yaml")
	cmd := exec.Command(bin, "import", "--spec", spec, "--out", outDir, "--no-tips")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import: %v\n%s", err, out)
	}
	entries, _ := os.ReadDir(outDir)
	if len(entries) < 2 {
		t.Fatalf("expected tool files, got %d", len(entries))
	}

	lint := exec.Command(bin, "lint", outDir)
	if out, err := lint.CombinedOutput(); err != nil {
		t.Fatalf("lint: %v\n%s", err, out)
	}

	exp := filepath.Join(t.TempDir(), "openai")
	export := exec.Command(bin, "export", "--in", outDir, "--format", "openai", "--out", exp)
	if out, err := export.CombinedOutput(); err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(exp, "tools.json")); err != nil {
		t.Fatal(err)
	}

	// payments high risk
	payOut := filepath.Join(t.TempDir(), "pay")
	paySpec := filepath.Join(root, "examples/payments-write/openapi.yaml")
	cmd = exec.Command(bin, "import", "--spec", paySpec, "--out", payOut, "--no-tips")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import payments: %v\n%s", err, out)
	}

	// OAS 3.1
	jOut := filepath.Join(t.TempDir(), "j")
	jSpec := filepath.Join(root, "examples/petstore31/openapi.json")
	cmd = exec.Command(bin, "import", "--spec", jSpec, "--out", jOut, "--no-tips")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import 3.1: %v\n%s", err, out)
	}

	// messy fail-on
	mOut := filepath.Join(t.TempDir(), "messy")
	mSpec := filepath.Join(root, "examples/messy-spec/openapi.yaml")
	cmd = exec.Command(bin, "import", "--spec", mSpec, "--out", mOut, "--no-tips")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("import messy: %v\n%s", err, out)
	}
	fail := exec.Command(bin, "lint", mOut, "--fail-on", "warning")
	err := fail.Run()
	if err == nil {
		t.Fatal("expected lint fail-on warning to exit non-zero")
	}
	if ee, ok := err.(*exec.ExitError); ok {
		if ee.ExitCode() != 3 {
			t.Fatalf("exit code want 3 got %d", ee.ExitCode())
		}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// internal/cli → root
	return filepath.Clean(filepath.Join(wd, "../.."))
}
