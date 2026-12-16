package gorepo

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MarkRosemaker/ghrepo"
)

// A test covers code in other packages too: app's only test covers all of lib.
func TestGoTestCoverCountsEveryPackage(t *testing.T) {
	repo := newTestRepo(t)

	writeFiles(t, repo, map[string]string{
		"go.mod":          goMod,
		"lib/lib.go":      "package lib\n\nfunc Double(n int) int { return 2 * n }\n",
		"app/app.go":      "package app\n\nimport \"example.com/test/lib\"\n\nfunc Four() int { return lib.Double(2) }\n",
		"app/app_test.go": "package app\n\nimport \"testing\"\n\nfunc TestFour(t *testing.T) {\n\tif Four() != 4 {\n\t\tt.Fatal(Four())\n\t}\n}\n",
	})

	got, err := repo.GoTestCover(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got != 100 {
		t.Errorf("coverage = %v, want 100: lib is covered by app's test", got)
	}
}

// The fake a library generates for its users counts for nothing: lib's own code is all tested.
func TestGoTestCoverLeavesTheFakeOut(t *testing.T) {
	repo := newTestRepo(t)

	writeFiles(t, repo, map[string]string{
		"go.mod":                    goMod,
		"lib/lib.go":                "package lib\n\nfunc Double(n int) int { return 2 * n }\n",
		"lib/lib_test.go":           "package lib\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(Double(2))\n\t}\n}\n",
		"lib/server.gen.go":         "package lib\n\nfunc Serve() int { return 1 }\n",
		"lib/fake.gen.go":           "package lib\n\nfunc Fake() int { return 1 }\n",
		"lib/libtest/client.gen.go": "package libtest\n\nfunc Client() int { return 1 }\n",
	})

	got, err := repo.GoTestCover(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if got != 100 {
		t.Errorf("coverage = %v, want 100: only the fake is untested", got)
	}
}

func TestGoTestCover(t *testing.T) {
	half := map[string]string{
		"go.mod":       goMod,
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(Add(1, 2))\n\t}\n}\n",
	}

	t.Run("partial", func(t *testing.T) {
		repo := newTestRepo(t)
		writeFiles(t, repo, half)

		got, err := repo.GoTestCover(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		if got != 50 {
			t.Errorf("coverage = %v, want 50: Sub is untested", got)
		}

		if _, err := repo.Stat("cover.out"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("cover.out left behind: %v", err)
		}
	})

	t.Run("no packages", func(t *testing.T) {
		repo := newTestRepo(t)
		writeFiles(t, repo, map[string]string{"go.mod": goMod})

		if got, err := repo.GoTestCover(t.Context()); err != nil || got != 0 {
			t.Errorf("GoTestCover() = %v, %v, want 0, nil", got, err)
		}
	})

	t.Run("failing test", func(t *testing.T) {
		repo := newTestRepo(t)
		writeFiles(t, repo, half)
		writeFiles(t, repo, map[string]string{
			"sub_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 1) != 3 {\n\t\tt.Fatal(\"wrong on purpose\")\n\t}\n}\n",
		})

		_, err := repo.GoTestCover(t.Context())
		if execErr := (ghrepo.ExecError{}); !errors.As(err, &execErr) || !strings.Contains(execErr.Out, "wrong on purpose") {
			t.Errorf("error = %v, want the failing test's output", err)
		}

		if _, err := repo.Stat("cover.out"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("cover.out left behind after a failure: %v", err)
		}
	})
}

// A failure keeps what failed and drops what passed.
func TestGoTestCoverReportsOnlyFailures(t *testing.T) {
	repo := newTestRepo(t)

	writeFiles(t, repo, map[string]string{
		"go.mod":        goMod,
		"ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestFine(t *testing.T) {}\n",
		"bad/bad_test.go": "package bad\n\nimport \"testing\"\n\n" +
			"func TestFine(t *testing.T) {}\n\nfunc TestBroken(t *testing.T) { t.Fatal(\"boom\") }\n",
	})

	_, err := repo.GoTestCover(t.Context())
	if err == nil {
		t.Fatal("a failing test passed")
	}

	msg := err.Error()
	for _, want := range []string{"--- FAIL: TestBroken", "boom", "FAIL\texample.com/test/bad", "-test.shuffle "} {
		if !strings.Contains(msg, want) {
			t.Errorf("the failure lacks %q:\n%s", want, msg)
		}
	}

	for _, unwanted := range []string{"ok  \texample.com/test/ok", "coverage: "} {
		if strings.Contains(msg, unwanted) {
			t.Errorf("the failure keeps %q:\n%s", unwanted, msg)
		}
	}
}

func TestFailures(t *testing.T) {
	out := "ok  \texample.com/gt/a\t1.012s\tcoverage: 0.0% of statements in ./...\n" +
		"?   \texample.com/gt/d\t[no test files]\n" +
		"\texample.com/gt/c\t\tcoverage: 0.0% of statements\n" +
		"-test.shuffle 1794492933930643719\n" +
		"--- FAIL: TestBad (0.00s)\n" +
		"    b_test.go:4: boom\n" +
		"FAIL\n" +
		"coverage: 0.0% of statements in ./...\n" +
		"FAIL\texample.com/gt/b\t0.011s\n"

	want := "-test.shuffle 1794492933930643719\n" +
		"--- FAIL: TestBad (0.00s)\n" +
		"    b_test.go:4: boom\n" +
		"FAIL\n" +
		"FAIL\texample.com/gt/b\t0.011s"

	if got := failures(out); got != want {
		t.Errorf("failures =\n%s\nwant\n%s", got, want)
	}
}

// A build broken in one package, as worldweaver's was, fails the sixty-seven
// that import it: the compiler's error stays, and their lines collapse to one.
func TestFailuresCollapseWhatABrokenPackageFailed(t *testing.T) {
	out, err := os.ReadFile(filepath.Join("testdata", "worldweaver-build-failure.txt"))
	if err != nil {
		t.Fatal(err)
	}

	want := "# github.com/MarkRosemaker/worldweaver/internal/studio\n" +
		"internal/studio/studio.go:199:73: cannot use p.Animation (variable of string type atelier.Animation) " +
		"as string value in struct literal\n" +
		"FAIL: 67 packages [build failed]"

	if got := failures(string(out) + "FAIL\n"); got != want+"\nFAIL" {
		t.Errorf("failures =\n%s\nwant\n%s\nFAIL", got, want)
	}
}

// Without the compiler's word on which package broke, the lines that name the
// packages are all there is, so they stay.
func TestFailuresKeepUnexplainedBuildFailures(t *testing.T) {
	out := "FAIL\texample.com/m/a [setup failed]\nFAIL\texample.com/m/b [build failed]"

	if got := failures(out); got != out {
		t.Errorf("failures =\n%s\nwant it unchanged", got)
	}
}

func TestGetTotalLine(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "finds total line",
			input: "pkg/foo.go:10:\tFunc\t100.0%\ntotal:\t(statements)\t85.3%\n",
			want:  "total:\t(statements)\t85.3%",
		},
		{
			name:    "no total line",
			input:   "pkg/foo.go:10:\tFunc\t100.0%\n",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc := bufio.NewScanner(strings.NewReader(tt.input))
			got, err := getTotalLine(sc)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getTotalLine() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("getTotalLine() = %q, want %q", got, tt.want)
			}
		})
	}
}
