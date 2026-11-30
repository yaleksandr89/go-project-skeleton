package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const coverPath = "docs/assets/go-project-skeleton-readme-cover.png"

var toolFiles = []string{
	"tools/initializer/main.go",
	"tools/initializer/initializer.go",
	"tools/initializer/initializer_test.go",
	mapPath,
}

func readFixtureFile(t *testing.T, root, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeFixtureFile(t *testing.T, root, name string, data []byte) {
	t.Helper()
	dest := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func removeFixtureFile(t *testing.T, root, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, name)); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	source := "../.."
	files := slices.Concat(replacementPaths, toolFiles, []string{
		fundingPath, "LICENSE", "example/repeat.go", ".gitattributes",
		".editorconfig", ".gitignore", ".github/PULL_REQUEST_TEMPLATE.md",
	})
	for _, lang := range []string{"de", "en", "es", "fr", "ru", "zh"} {
		files = append(files, "docs/langs/"+lang+"/development.md")
	}
	for _, name := range files {
		writeFixtureFile(t, root, name, readFixtureFile(t, source, name))
	}
	cover, err := os.ReadFile(filepath.Join(source, coverPath))
	if errors.Is(err, os.ErrNotExist) {
		cover = []byte("\x89PNG\r\n\x1a\n\x00\xffsynthetic-cover")
	} else if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, root, coverPath, cover)
	return root
}

type fixtureEntry struct {
	mode fs.FileMode
	data string
}

func snapshot(t *testing.T, root string) map[string]fixtureEntry {
	t.Helper()
	result := make(map[string]fixtureEntry)
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		value := fixtureEntry{mode: info.Mode()}
		switch {
		case info.IsDir():
		case info.Mode()&os.ModeSymlink != 0:
			value.data, err = os.Readlink(filepath.Join(root, name))
		default:
			data, readErr := os.ReadFile(filepath.Join(root, name))
			value.data, err = string(data), readErr
		}
		result[name] = value
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func changedPaths(before, after map[string]fixtureEntry) []string {
	var changed []string
	for name, entry := range before {
		if actual, ok := after[name]; !ok || actual != entry {
			changed = append(changed, name)
		}
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			changed = append(changed, name)
		}
	}
	slices.Sort(changed)
	return changed
}

func assertChanged(t *testing.T, root string, before map[string]fixtureEntry, want ...string) {
	t.Helper()
	want = slices.Clone(want)
	slices.Sort(want)
	if actual := changedPaths(before, snapshot(t, root)); !slices.Equal(actual, want) {
		t.Fatalf("changed paths = %q; want %q", actual, want)
	}
}

func invoke(root string, args []string, input string) (string, error) {
	var out bytes.Buffer
	err := run(root, args, strings.NewReader(input), &out)
	return out.String(), err
}

func requireText(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Errorf("missing %q in:\n%s", fragment, text)
		}
	}
}

func requireRejected(t *testing.T, root string, args []string, input, diagnostic string) {
	t.Helper()
	before := snapshot(t, root)
	out, err := invoke(root, args, input)
	if err == nil || !strings.Contains(err.Error(), diagnostic) || strings.Contains(out, "Initialization applied.") {
		t.Fatalf("wanted rejection containing %q, got %v\n%s", diagnostic, err, out)
	}
	assertChanged(t, root, before)
}

func TestHelpPreviewAndDecline(t *testing.T) {
	out, err := invoke(filepath.Join(t.TempDir(), "missing"), []string{"--help"}, "")
	if err != nil {
		t.Fatal(err)
	}
	requireText(t, out, "Usage:", "--description", "--apply")
	root := fixture(t)
	before := snapshot(t, root)
	args := []string{"--owner=External-Team", "--repo=demo-tool_v1.go", "--description=Use [one]."}
	out, err = invoke(root, args, "")
	if err != nil {
		t.Fatal(err)
	}
	requireText(t, out, "Owner: external-team\n", "Repo: demo-tool_v1.go\n",
		"Module: github.com/external-team/demo-tool_v1.go\n", "Display: Demo Tool V1 Go\n",
		"Description: Use [one].\n", "Branch: master\n", "URL: https://github.com/external-team/demo-tool_v1.go\n")
	lines := strings.Split(out, "\n")
	wantPaths := append(slices.Clone(replacementPaths), fundingPath)
	slices.Sort(wantPaths)
	for i, name := range wantPaths {
		verb := "Replace "
		if name == fundingPath {
			verb = "Remove "
		}
		if len(lines) <= 7+i || lines[7+i] != verb+name {
			t.Fatalf("incorrect sorted plan:\n%s", out)
		}
	}
	if !strings.HasSuffix(out, "No files changed.\n") {
		t.Fatal(out)
	}
	assertChanged(t, root, before)
	for _, answer := range []string{"no\n", "\n", "", "yes", " yes\n", "YES\n"} {
		out, err = invoke(root, nil, "\r\nmy-demo\r\n\r\nA demo.\r\n\r\n"+answer)
		if err != nil || !strings.HasSuffix(out, "No files changed.\n") {
			t.Fatalf("decline %q: %v\n%s", answer, err, out)
		}
		assertChanged(t, root, before)
	}
	requireRejected(t, root, nil, "\nmy-demo\n", "read --display")
	requireRejected(t, root, nil, strings.Repeat("x", 515), "exceeds maximum length")
	requireRejected(t, root, nil, "\nmy-demo\n\nA demo.\n\n"+strings.Repeat("y", 513), "read confirmation")
}

func TestInteractiveApplyRetainsFundingAndGitMarker(t *testing.T) {
	root := fixture(t)
	writeFixtureFile(t, root, ".git", []byte("synthetic marker"))
	before := snapshot(t, root)
	out, err := invoke(root, nil, "YALEKSANDR89\r\nmy-demo\r\n\r\nA demo.\r\n\r\nyes\r\n")
	if err != nil {
		t.Fatal(err)
	}
	requireText(t, out, "Display: My Demo\n", "Initialization applied.", "through Git")
	assertChanged(t, root, before, replacementPaths...)
	requireText(t, string(readFixtureFile(t, root, "README.md")), "# My Demo\n", "A demo\\.")
	requireRejected(t, root, []string{"--repo=second", "--description=Second.", "--apply"}, "", "not the pristine template module")
}

func runFixtureGo(t *testing.T, root string, args ...string) string {
	t.Helper()
	executable := "go"
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", executable), args...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off", "GOSUMDB=off", "GOFLAGS=", "GOENV=off")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	t.Logf("go %s exited 0\n%s", strings.Join(args, " "), output)
	return string(output)
}

func TestCLIApplyAndDerivedProject(t *testing.T) {
	root := fixture(t)
	before := snapshot(t, root)
	out := runFixtureGo(t, root, "run", "./tools/initializer", "--apply", "--repo=demo_tool.v1",
		"--owner=External-Team", "--branch=Release.2", "--display=My_App - Go.",
		"--description=  Use [Go] & <tools> *today* + café! \\Path.  ")
	requireText(t, out, "Initialization applied.", "Remove "+fundingPath+"\n")
	assertChanged(t, root, before, append(slices.Clone(replacementPaths), fundingPath)...)
	after := snapshot(t, root)
	for _, name := range replacementPaths {
		content := after[name].data
		for _, stale := range []string{"@@", "go-project-skeleton", "skeleton-only:"} {
			if strings.Contains(content, stale) {
				t.Errorf("%s contains %q", name, stale)
			}
		}
		if after[name].mode != before[name].mode {
			t.Errorf("%s changed permissions", name)
		}
	}
	for _, name := range []string{"README.md", "docs/langs/de/README.md", "docs/langs/en/README.md",
		"docs/langs/es/README.md", "docs/langs/fr/README.md", "docs/langs/zh/README.md"} {
		requireText(t, after[name].data, "# My\\_App \\- Go\\.\n",
			"Use \\[Go\\] \\& \\<tools\\> \\*today\\* \\+ café\\! \\\\Path\\.\n",
			"https://github.com/external-team/demo_tool.v1.git")
	}
	if after["go.mod"].data != "module github.com/external-team/demo_tool.v1\n\ngo 1.26.0\n" {
		t.Fatal(after["go.mod"].data)
	}
	requireText(t, after["example/repeat_test.go"].data, "\"github.com/external-team/demo_tool.v1/example\"")
	requireText(t, after[".github/ISSUE_TEMPLATE/config.yml"].data, "/blob/Release.2/.github/CONTRIBUTING.md")
	requireText(t, after[".github/SECURITY.md"].data, "/blob/Release.2/docs/langs/en/SECURITY.md")
	if strings.Count(after[".github/workflows/ci.yml"].data, "branches: ['Release.2']") != 2 {
		t.Fatal(after[".github/workflows/ci.yml"].data)
	}
	for _, name := range append(slices.Clone(toolFiles), coverPath) {
		removeFixtureFile(t, root, name)
	}
	for _, command := range []string{"test", "vet", "build"} {
		runFixtureGo(t, root, command, "-mod=readonly", "./...")
	}
}

func TestInvalidOptions(t *testing.T) {
	root := fixture(t)
	for _, option := range []string{"--owner=CON", "--owner=bad--user", "--owner=https://github.com",
		"--repo=another", "--unknown=x", "--display=", "--display= - ", "--display=<Go>",
		"--description=a", "--apply=x", "--apply", "--help", "positional", "--branch=foo/bar",
		"--branch=.hidden", "--branch=release..old", "--branch=trail.", "--branch=topic.LOCK",
		"--branch=hEaD", "--branch=merge_autostash", "--branch=" + strings.Repeat("a", 40),
		"--branch=" + strings.Repeat("b", 64)} {
		t.Run(option, func(t *testing.T) {
			requireRejected(t, root, []string{"--repo=demo", "--description=Demo.", "--apply", option}, "", "")
		})
	}
	for _, name := range []string{"", "../demo", "a..b", "UPPER", "con.foo", "lpt9", "repo.git", "v19", templateRepo} {
		t.Run("repo="+name, func(t *testing.T) {
			requireRejected(t, root, []string{"--repo=" + name, "--description=Demo.", "--apply"}, "", "")
		})
	}
	for _, description := range []string{"", " ", "line\nbreak", "line\u2028break", "line\u2029break",
		"hidden\u200dtext", "hidden\x00text", "hidden\x1btext", "\xff", "reserved@@", strings.Repeat("a", 513)} {
		requireRejected(t, root, []string{"--repo=demo", "--description=" + description, "--apply"}, "", "")
	}
	requireRejected(t, root, []string{"--apply"}, "", "missing repository")
}

var applyArgs = []string{"--repo=demo", "--description=Demo.", "--apply"}

func changeMap(t *testing.T, root string, edit func(map[string]any)) {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(readFixtureFile(t, root, mapPath), &data); err != nil {
		t.Fatal(err)
	}
	edit(data)
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, root, mapPath, raw)
}

func TestRejectsBadMapOrPreimage(t *testing.T) {
	for _, tc := range []struct {
		name, diagnostic string
		mutate           func(*testing.T, string)
	}{
		{"malformed", "expected a JSON object", func(t *testing.T, root string) {
			writeFixtureFile(t, root, mapPath, []byte("["))
		}},
		{"trailing", "after JSON object", func(t *testing.T, root string) {
			data := append(readFixtureFile(t, root, mapPath), []byte("{}")...)
			writeFixtureFile(t, root, mapPath, data)
		}},
		{"duplicate", "duplicate field", func(t *testing.T, root string) {
			data := bytes.Replace(readFixtureFile(t, root, mapPath), []byte("{"), []byte("{\"schema\":1,"), 1)
			writeFixtureFile(t, root, mapPath, data)
		}},
		{"schema", "unexpected schema", func(t *testing.T, root string) {
			changeMap(t, root, func(data map[string]any) { data["schema"] = 2 })
		}},
		{"unknown-field", "unexpected schema", func(t *testing.T, root string) {
			changeMap(t, root, func(data map[string]any) { data["extra"] = true })
		}},
		{"wrong-file-set", "README.md", func(t *testing.T, root string) {
			changeMap(t, root, func(data map[string]any) {
				files := data["files"].(map[string]any)
				files["../escape"] = files["README.md"]
				delete(files, "README.md")
			})
		}},
		{"unknown-token", "unresolved tokens", func(t *testing.T, root string) {
			changeMap(t, root, func(data map[string]any) {
				data["files"].(map[string]any)["README.md"].(map[string]any)["content"] = "# @@UNKNOWN@@\n"
			})
		}},
		{"invalid-digest", "invalid SHA-256", func(t *testing.T, root string) {
			changeMap(t, root, func(data map[string]any) {
				data["files"].(map[string]any)["README.md"].(map[string]any)["sha256"] = strings.Repeat("A", 64)
			})
		}},
		{"changed-funding-for-original-owner", "FUNDING.yml differs", func(t *testing.T, root string) {
			writeFixtureFile(t, root, fundingPath, []byte("changed"))
		}},
		{"missing-target", "check README.md", func(t *testing.T, root string) {
			removeFixtureFile(t, root, "README.md")
		}},
		{"missing-map", "read " + mapPath, func(t *testing.T, root string) {
			removeFixtureFile(t, root, mapPath)
		}},
		{"oversized-target", "exceeds 65536", func(t *testing.T, root string) {
			writeFixtureFile(t, root, "README.md", bytes.Repeat([]byte("X"), maxFile+1))
		}},
		{"oversized-map", "exceeds 524288", func(t *testing.T, root string) {
			writeFixtureFile(t, root, mapPath, bytes.Repeat([]byte("X"), maxMap+1))
		}},
		{"changed-line-endings", "README.md differs", func(t *testing.T, root string) {
			original := readFixtureFile(t, root, "README.md")
			writeFixtureFile(t, root, "README.md", bytes.ReplaceAll(original, []byte("\n"), []byte("\r\n")))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			tc.mutate(t, root)
			requireRejected(t, root, applyArgs, "", tc.diagnostic)
		})
	}
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if errors.Is(err, fs.ErrPermission) || runtime.GOOS == "windows" {
			t.Skipf("symlink unavailable: %v", err)
		}
		t.Fatal(err)
	}
}

func TestRejectsLinkedTargetsAndParents(t *testing.T) {
	t.Run("internal-target", func(t *testing.T) {
		root := fixture(t)
		writeFixtureFile(t, root, "copy.md", readFixtureFile(t, root, "README.md"))
		removeFixtureFile(t, root, "README.md")
		symlink(t, "copy.md", filepath.Join(root, "README.md"))
		requireRejected(t, root, applyArgs, "", "regular file without links")
	})
	t.Run("external-parent", func(t *testing.T) {
		root := fixture(t)
		parent := filepath.Join(root, ".github", "ISSUE_TEMPLATE")
		outside := filepath.Join(t.TempDir(), "ISSUE_TEMPLATE")
		if err := os.Rename(parent, outside); err != nil {
			t.Fatal(err)
		}
		symlink(t, outside, parent)
		externalBefore := snapshot(t, outside)
		requireRejected(t, root, applyArgs, "", "without links or irregular entries")
		assertChanged(t, outside, externalBefore)
	})
}

func TestHardlinkReplacementLeavesOtherLinkUnchanged(t *testing.T) {
	root := fixture(t)
	outside := t.TempDir()
	link := filepath.Join(outside, "other.md")
	if err := os.Link(filepath.Join(root, "README.md"), link); err != nil {
		t.Skipf("hardlinks unavailable: %v", err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(link, 0640); err != nil {
			t.Fatal(err)
		}
	}
	original := snapshot(t, outside)
	before := snapshot(t, root)
	out, err := invoke(root, applyArgs, "")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	assertChanged(t, root, before, replacementPaths...)
	assertChanged(t, outside, original)
	if got := snapshot(t, root)["README.md"].mode; got != original["other.md"].mode {
		t.Errorf("replacement mode = %v; want %v", got, original["other.md"].mode)
	}
}

type confirmationOutput struct {
	io.Writer
	onPrompt func()
}

func (out confirmationOutput) Write(data []byte) (int, error) {
	if bytes.Contains(data, []byte("Apply this plan?")) {
		out.onPrompt()
	}
	return out.Writer.Write(data)
}

func TestInteractiveRevalidatesAfterConfirmation(t *testing.T) {
	root := fixture(t)
	// Change only map formatting so the preimage hashes and derived bytes still match.
	modified := append(readFixtureFile(t, root, mapPath), '\n')
	before := snapshot(t, root)
	var output bytes.Buffer
	err := run(root, nil, strings.NewReader("\ndemo\n\nA demo.\n\nyes\n"), confirmationOutput{&output, func() {
		writeFixtureFile(t, root, mapPath, modified)
	}})
	if err == nil || !strings.Contains(err.Error(), "plan changed") || strings.Contains(output.String(), "Initialization applied.") {
		t.Fatalf("wanted changed-plan rejection, got %v\n%s", err, output.String())
	}
	assertChanged(t, root, before, mapPath)
}

func TestApplyFailures(t *testing.T) {
	for _, phase := range []string{"stage", "revalidate", "publish"} {
		t.Run(phase, func(t *testing.T) {
			dir := fixture(t)
			root, err := openTemplateRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := root.Close(); err != nil {
					t.Error(err)
				}
			})
			p, err := validate(map[string]string{"--owner": "external", "--repo": "demo", "--description": "Demo."})
			if err != nil {
				t.Fatal(err)
			}
			plan, err := buildPlan(root, p)
			if err != nil {
				t.Fatal(err)
			}
			rename := root.Rename
			want := "Changed: []"
			var published []string
			switch phase {
			case "stage":
				if err := os.Rename(filepath.Join(dir, "docs", "langs", "zh"), filepath.Join(dir, "displaced")); err != nil {
					t.Fatal(err)
				}
				want = "stage docs/langs/zh/CONTRIBUTING.md"
			case "revalidate":
				writeFixtureFile(t, dir, "README.md", []byte("Edited after planning.\n"))
				want = "revalidate plan"
			case "publish":
				rename = func(from, to string) error {
					if to == "go.mod" {
						return errors.New("simulated rename failure")
					}
					published = append(published, to)
					return root.Rename(from, to)
				}
				want = "replace go.mod: simulated rename failure"
			}
			before := snapshot(t, dir)
			err = applyPlan(root, p, plan, rename)
			if err == nil {
				t.Fatal("wanted a failure")
			}
			requireText(t, err.Error(), want, "Changed:", "Pending:", "\"go.mod\"")
			if phase == "publish" {
				if !slices.Equal(published, replacementPaths[:len(replacementPaths)-1]) {
					t.Fatalf("unexpected publication order: %q", published)
				}
				requireText(t, err.Error(), "\""+fundingPath+"\"", "Pending: [\"go.mod\"]")
				assertChanged(t, dir, before, append(published, fundingPath)...)
			} else if !maps.Equal(before, snapshot(t, dir)) {
				t.Fatalf("originals changed or temporary files leaked: %q", changedPaths(before, snapshot(t, dir)))
			}
		})
	}
}
