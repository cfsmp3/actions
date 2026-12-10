package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// chdirRepoRoot runs the test from the repository root, where the generator
// is run from (`go run test-desktop/main.go`).
func chdirRepoRoot(t *testing.T) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})
}

// jobBlock returns the generated test-repo job with the given id.
func jobBlock(t *testing.T, out, id string) string {
	t.Helper()

	start := strings.Index(out, "\n  "+id+":\n")
	if start < 0 {
		t.Fatalf("job %q not found in:\n%s", id, out)
	}
	// The job ends where the next job (a line indented by two spaces) starts.
	lines := strings.Split(out[start+1:], "\n")
	for i, line := range lines[1:] {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") {
			lines = lines[:i+1]
			break
		}
	}
	return strings.Join(lines, "\n")
}

func TestGeneratedWorkflowsUpToDate(t *testing.T) {
	chdirRepoRoot(t)

	distros, err := getDistros()
	if err != nil {
		t.Fatal(err)
	}

	for name, tpl := range map[string][]byte{
		"test-docker": tplDockerTest,
		"test-repo":   tplRepoTest,
	} {
		got, err := render(tpl, name, distros)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		path := filepath.Join(".github", "workflows", name+".yml")
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run `go run test-desktop/main.go`", path)
		}
	}
}

func TestDistroFolders(t *testing.T) {
	chdirRepoRoot(t)

	distros, err := getDistros()
	if err != nil {
		t.Fatal(err)
	}

	found := map[string]bool{}
	for _, d := range distros {
		found[d.Name] = true
		for _, code := range d.Codes {
			for _, f := range []string{"action.yml", "Dockerfile", "entrypoint.sh"} {
				path := filepath.Join("test-desktop", d.Name, code, f)
				if _, err := os.Stat(path); err != nil {
					t.Errorf("missing %s: %v", path, err)
				}
			}
		}
	}

	for _, d := range supportedDistros {
		if !found[string(d)] {
			t.Errorf("no folder for supported distro %q", d)
		}
	}
}

func TestRepoJobsPerDistro(t *testing.T) {
	distros := []Distro{
		{Name: "debian", Codes: []string{"trixie"}},
		{Name: "fedora", Codes: []string{"44", "rawhide"}},
		{Name: "ubuntu", Codes: []string{"noble"}},
	}

	got, err := render(tplRepoTest, "test-repo", distros)
	if err != nil {
		t.Fatal(err)
	}
	out := string(got)

	for _, id := range []string{"fedora-44", "fedora-rawhide"} {
		job := jobBlock(t, out, id)
		code := strings.TrimPrefix(id, "fedora-")
		for _, want := range []string{
			`copr-repo: "@regolith/regolith-unstable"`,
			`copr-repo: "@regolith/regolith-testing"`,
			`copr-repo: "@regolith/regolith"`,
			"uses: ./test-desktop/fedora/" + code + "\n",
			"copr-repo: ${{ matrix.copr-repo }}",
			"target-package: ${{ env.target-package }}",
		} {
			if !strings.Contains(job, want) {
				t.Errorf("%s: missing %q in:\n%s", id, want, job)
			}
		}
		if strings.Contains(job, "apt-") {
			t.Errorf("%s: unexpected apt input in:\n%s", id, job)
		}
	}

	for _, tc := range []struct{ id, distro, code string }{
		{"debian-trixie", "debian", "trixie"},
		{"ubuntu-noble", "ubuntu", "noble"},
	} {
		job := jobBlock(t, out, tc.id)
		for _, want := range []string{
			"stage: [experimental, unstable, testing, stable]",
			"http://archive.regolith-desktop.com/" + tc.distro + "/${{ matrix.stage }} " + tc.code + " main",
			"apt-key-url: ${{ env.apt-key-url }}",
			"apt-repo-line: ${{ env.apt-repo-line }}",
		} {
			if !strings.Contains(job, want) {
				t.Errorf("%s: missing %q in:\n%s", tc.id, want, job)
			}
		}
		if strings.Contains(job, "copr") {
			t.Errorf("%s: unexpected copr input in:\n%s", tc.id, job)
		}
	}
}
