package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
		fundingPath, "LICENSE", "example/repeat.go", "examples/repeat/main_test.go", ".gitattributes",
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

// Compare publication with the preview, allowing no-op files on the allowlist.
func assertPublished(t *testing.T, root string, before map[string]fixtureEntry, output string) {
	t.Helper()
	var want []string
	for _, line := range strings.Split(output, "\n") {
		switch {
		case strings.HasPrefix(line, "Replace "):
			name := strings.TrimPrefix(line, "Replace ")
			if !slices.Contains(replacementPaths, name) {
				t.Fatalf("replacement outside allowlist: %s", name)
			}
			want = append(want, name)
		case line == "Remove "+fundingPath:
			want = append(want, fundingPath)
		}
	}
	assertChanged(t, root, before, want...)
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
	var planned []string
	for _, line := range lines[7 : len(lines)-2] {
		verb, name, ok := strings.Cut(line, " ")
		if !ok || (verb != "Replace" || !slices.Contains(replacementPaths, name)) &&
			(verb != "Remove" || name != fundingPath) {
			t.Fatalf("unexpected plan entry %q", line)
		}
		planned = append(planned, name)
	}
	if !slices.IsSorted(planned) || len(slices.Compact(slices.Clone(planned))) != len(planned) {
		t.Fatalf("plan is not sorted and unique: %q", planned)
	}
	requireText(t, out, "Replace go.mod\n", "Replace README.md\n", "Remove "+fundingPath+"\n")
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
	assertPublished(t, root, before, out)
	requireText(t, string(readFixtureFile(t, root, "README.md")), "My Demo", "A demo\\.")
	requireRejected(t, root, []string{"--repo=second", "--description=Second.", "--apply"}, "", "original template module")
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
	assertPublished(t, root, before, out)
	after := snapshot(t, root)
	for _, name := range replacementPaths {
		if after[name].mode != before[name].mode {
			t.Errorf("%s changed permissions", name)
		}
	}
	for _, name := range []string{"README.md", "docs/langs/de/README.md", "docs/langs/en/README.md",
		"docs/langs/es/README.md", "docs/langs/fr/README.md", "docs/langs/zh/README.md"} {
		requireText(t, after[name].data, "My\\_App \\- Go\\.",
			"Use \\[Go\\] \\& \\<tools\\> \\*today\\* \\+ café\\! \\\\Path\\.")
	}
	requireText(t, after[modulePath].data, "github.com/external-team/demo_tool.v1", "go 1.26.0")
	requireText(t, after["example/repeat_test.go"].data, "github.com/external-team/demo_tool.v1/example")
	requireText(t, after["examples/repeat/main.go"].data, "github.com/external-team/demo_tool.v1/example")
	requireRejected(t, root, applyArgs, "", "original template module")
	for _, name := range append(slices.Clone(toolFiles), coverPath) {
		removeFixtureFile(t, root, name)
	}
	for _, command := range []string{"test", "vet", "build"} {
		runFixtureGo(t, root, command, "-mod=readonly", "./...")
	}
	if output := runFixtureGo(t, root, "run", "-mod=readonly", "./examples/repeat", "Hi", "9"); output != "HiHiHiHiHiHiHiHiHi\n" {
		t.Fatalf("unexpected derived demo output: %q", output)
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
	writeFixtureFile(t, root, "README.md", []byte("# Original\n\nKeep this.\n"))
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
	assertPublished(t, root, before, out)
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

func TestEditedReadmes(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		t.Run(fmt.Sprintf("%q", eol), func(t *testing.T) {
			root := fixture(t)
			const selector = "## Pick a translation\n\n| Language | Link |\n| :--- | ---: |\n| Spanish | [ES](PATH) |\n\n"
			const ordinary = "New overview @@ with master and Go Project Skeleton.\n\n" +
				"<!-- skeleton-only markers belong to a different project. -->\n\n" +
				"![Keep](other.png)\n![Also keep](other/go-project-skeleton-readme-cover.png)\n\n" +
				"````markdown\n```\n<!-- skeleton-only:end -->\n![Example](COVER)\n````\n\n" +
				"Use <!-- skeleton-only:end --> in ordinary prose.\n" +
				"[Unrelated](https://github.com/other/project/blob/master/a)\n" +
				"[Similar](https://" + templateModule + "-tools/blob/master/same)\n" +
				"[Related](https://" + templateModule + "/blob/master/docs)\n" +
				"\n```sh\n  cd go-project-skeleton  \ncd go-project-skeleton-extra\n```\n"
			expected := make(map[string]string)
			for _, name := range replacementPaths {
				if filepath.Base(name) != "README.md" {
					continue
				}
				cover, link := "../../assets/go-project-skeleton-readme-cover.png", "../es/README.md"
				if name == "README.md" {
					cover, link = coverPath, "docs/langs/es/README.md"
				}
				header, expectedHeader := "# Owner-edited title\n\n", "# My\\_Demo\n\n"
				overview := strings.ReplaceAll(ordinary, "COVER", cover)
				expectedOverview := strings.NewReplacer(
					"https://"+templateModule+"/blob/master/docs", "https://github.com/yaleksandr89/demo/blob/next/docs",
					"  cd go-project-skeleton  \n", "  cd demo  \n",
				).Replace(overview)
				selection := strings.ReplaceAll(selector, "PATH", link)
				image := "![Edited \\[alt\\] 文](" + cover + ")\n\n"
				block := "<!-- skeleton-only:start -->\nRemove these template instructions.\n<!-- skeleton-only:end -->\n\n"
				const description = "Use \\[Go\\]\\.\n\n"
				want := expectedHeader + selection + description + expectedOverview
				switch filepath.Base(filepath.Dir(name)) {
				case "en":
					image = "![Reworded](<" + cover + "> \"Title\")\n\n"
					image = "<!-- skeleton-cover:start -->\n\n" + image + "<!-- skeleton-cover:end -->\n\n"
				case "es":
					image, block = "", ""
				case "fr":
					selection = ""
					header = "Owner-edited title\n==================\n\n"
					want = "My\\_Demo\n==================\n\n" + description + expectedOverview
				case "de":
					header = "- Keep the opening list\n=====================\n\n"
					want = expectedHeader + description + header + selection + expectedOverview
				case "zh":
					image = "<!-- skeleton-cover:start -->\nKeep this note.\n" + image + "<!-- skeleton-cover:end -->\n\n"
					want = expectedHeader + "<!-- skeleton-cover:start -->\nKeep this note.\n\n<!-- skeleton-cover:end -->\n\n" +
						selection + description + expectedOverview
				}
				writeFixtureFile(t, root, name, []byte(strings.ReplaceAll(header+image+selection+block+overview, "\n", eol)))
				expected[name] = strings.ReplaceAll(want, "\n", eol)
			}
			before := snapshot(t, root)
			out, err := invoke(root, []string{"--repo=demo", "--display=My_Demo", "--description=  Use [Go].  ", "--branch=next", "--apply"}, "")
			if err != nil {
				t.Fatal(err)
			}
			assertPublished(t, root, before, out)
			for name, want := range expected {
				if got := string(readFixtureFile(t, root, name)); got != want {
					t.Errorf("%s unexpected content:\n%s\nwant:\n%s", name, got, want)
				}
			}
		})
	}
}

func TestEditedSupportAndSource(t *testing.T) {
	const related = "https://" + templateModule + "/blob/master"
	const unrelated = "https://github.com/owner/elsewhere/blob/master"
	const updated = "https://github.com/yaleksandr89/demo/blob/next"
	root := fixture(t)
	type edit struct{ name, input, want string }
	edits := []edit{
		{".github/SECURITY.md", "# Edited security\r\n\r\n[Private](" + related + "/help)\r\n", "# Edited security\r\n\r\n[Private](" + updated + "/help)\r\n"},
		{"docs/langs/en/SECURITY.md", "Keep this paragraph.\r\n<!-- skeleton-only:start -->\r\nTemplate only.\r\n<!-- skeleton-only:end -->\r\nKeep this too.\r\n",
			"Keep this paragraph.\r\n\r\nKeep this too.\r\n"},
		{".github/CONTRIBUTING.md", "# Custom contribution @@\n\n[Other](" + unrelated + "/doc)", "# Custom contribution @@\n\n[Other](" + unrelated + "/doc)"},
		{".github/ISSUE_TEMPLATE/config.yml", "# Custom\nurl: " + related + "/docs\n", "# Custom\nurl: " + updated + "/docs\n"},
		{"AGENTS.md", "# Edited agent notes\n\nKeep these.\n", "# Edited agent notes\n\nKeep these.\n"},
		{fundingPath, "# Owner customization\r\ngithub: [yaleksandr89]\r\n", "# Owner customization\r\ngithub: [yaleksandr89]\r\n"},
		{modulePath, "// Keep " + templateModule + " in this note\r\n  module\t" + templateModule + "  // identity\r\n\r\ngo 1.26.0\r\n",
			"// Keep " + templateModule + " in this note\r\n  module\tgithub.com/yaleksandr89/demo  // identity\r\n\r\ngo 1.26.0\r\n"},
		{"example/repeat_test.go", "package example_test\r\n\r\n// Keep " + templateModule + "/example\r\nimport foo `" + templateModule + "/example`\r\n",
			"package example_test\r\n\r\n// Keep " + templateModule + "/example\r\nimport foo `github.com/yaleksandr89/demo/example`\r\n"},
		{".github/workflows/ci.yml",
			"name: CI\r\non : # triggers\r\n  pull_request: \r\n    branches : [ \"master\" ]  # keep\r\n  push:\r\n    branches: ['master']\r\n  workflow_dispatch:\r\nother:\r\n  push:\r\n    branches: [master]\r\n",
			"name: CI\r\non : # triggers\r\n  pull_request: \r\n    branches : ['next']  # keep\r\n  push:\r\n    branches: ['next']\r\n  workflow_dispatch:\r\nother:\r\n  push:\r\n    branches: [master]\r\n"},
	}
	for _, name := range replacementPaths {
		if filepath.Base(name) == "getting-started.md" {
			if filepath.Base(filepath.Dir(name)) == "ru" {
				const guide = "# Edited guide with no settings table\n"
				edits = append(edits, edit{name, guide, guide})
				continue
			}
			const intro = "# Edited guide\n\nKeep master and Protect master in prose.\n\n"
			const settings = "| Setting | Value |\n| --- | --- |\n| Template repository | ON (template only) |\n| Issues | ON |\n\n"
			const rules = "| Setting | Protect master | Protect release tags |\n| --- | --- | --- |\n| Detail | Protect master | Keep |\n"
			const example = "\n~~~text\n" + settings + rules + "~~~\n"
			want := intro + strings.Replace(settings, "ON (template only)", "OFF", 1) +
				strings.Replace(rules, "Protect master", "Protect next", 1) + example
			edits = append(edits, edit{name, intro + settings + rules + example, want})
		}
	}
	for _, edited := range edits {
		writeFixtureFile(t, root, edited.name, []byte(edited.input))
	}
	before := snapshot(t, root)
	out, err := invoke(root, append(slices.Clone(applyArgs), "--branch=next"), "")
	if err != nil {
		t.Fatal(err)
	}
	assertPublished(t, root, before, out)
	for _, edited := range edits {
		if got := string(readFixtureFile(t, root, edited.name)); got != edited.want {
			t.Errorf("%s got %q; want %q", edited.name, got, edited.want)
		}
	}
	requireRejected(t, root, applyArgs, "", "original template module")
}

func TestRejectsInvalidLiveInputs(t *testing.T) {
	const workflow = "on:\n  pull_request:\n    branches: [master]\n  push:\n    branches: [master]\n"
	for _, tc := range []struct {
		name, file, content, diagnostic string
	}{
		{"missing-target", "README.md", "", "check README.md"},
		{"missing-funding", fundingPath, "", "check .github/FUNDING.yml"},
		{"oversize", "README.md", strings.Repeat("x", maxFile+1), "exceeds 65536"},
		{"invalid-UTF8", "README.md", "\xff", "valid UTF-8"},
		{"NUL-in-funding", fundingPath, "data\x00", "without NUL"},
		{"unmatched-start", "README.md", "<!-- skeleton-only:start -->\n", "unmatched skeleton-only start"},
		{"unmatched-end", "AGENTS.md", "<!-- skeleton-only:end -->\n", "unmatched skeleton-only end"},
		{"nested", "docs/langs/en/SECURITY.md", "<!-- skeleton-only:start -->\n<!-- skeleton-only:start -->\n", "nested skeleton-only"},
		{"malformed", "docs/langs/fr/getting-started.md", "<!-- skeleton-only:start\n", "malformed skeleton-only"},
		{"duplicate-on", ".github/workflows/ci.yml", workflow + workflow, "top-level on mapping"},
		{"duplicate-push", ".github/workflows/ci.yml", workflow + "  'push':\n", "push trigger mapping"},
		{"duplicate-filter", ".github/workflows/ci.yml", workflow + "    'branches': [master]\n", "one branches filter"},
		{"nested-filter", ".github/workflows/ci.yml", strings.Replace(workflow, "  push:\n", "  push:\n    paths:\n  ", 1), "one branches filter"},
		{"wrong-filter", ".github/workflows/ci.yml", strings.Replace(workflow, "[master]", "[master, next]", 1), "single inline master branch"},
		{"missing-module", modulePath, "// module " + templateModule + "\ngo 1.26.0\n", "missing the original template module"},
		{"wrong-module", modulePath, "module github.com/other/demo\n", "original template module"},
		{"duplicate-module", modulePath, "module " + templateModule + "\nmodule \"github.com/other/demo\"\n", "exactly once"},
		{"grouped-duplicate-module", modulePath, "module " + templateModule + "\nmodule(\n" + templateModule + "\n)\n", "exactly once"},
		{"module-inside-group", modulePath, "require (\nmodule " + templateModule + "\n)\n", "exactly once"},
		{"ambiguous-module", modulePath, "module " + templateModule + " extra\n", "exactly once"},
		{"missing-import", "example/repeat_test.go", "package example_test\n// " + templateModule + "/example\n", "missing template example import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			if tc.content == "" {
				removeFixtureFile(t, root, tc.file)
			} else {
				writeFixtureFile(t, root, tc.file, []byte(tc.content))
			}
			requireRejected(t, root, applyArgs, "", tc.diagnostic)
		})
	}
}

func TestInteractiveRevalidatesAfterConfirmation(t *testing.T) {
	for _, file := range []string{"README.md", fundingPath, ".github/CONTRIBUTING.md"} {
		t.Run(file, func(t *testing.T) {
			root := fixture(t)
			original, edited := "# Original\n\nBody.\n", "# Edited\n\nBody.\n"
			if file != "README.md" {
				original, edited = "original\n", "edited\n"
			}
			writeFixtureFile(t, root, file, []byte(original))
			before := snapshot(t, root)
			var output bytes.Buffer
			err := run(root, nil, strings.NewReader("\ndemo\n\nA demo.\n\nyes\n"), confirmationOutput{&output, func() {
				writeFixtureFile(t, root, file, []byte(edited))
			}})
			if err == nil || !strings.Contains(err.Error(), "plan changed") || strings.Contains(output.String(), "Initialization applied.") {
				t.Fatalf("wanted changed-plan rejection, got %v\n%s", err, output.String())
			}
			assertChanged(t, root, before, file)
			if got := string(readFixtureFile(t, root, file)); got != edited {
				t.Fatalf("concurrent edit lost: %q", got)
			}
		})
	}
}

func TestApplyFailures(t *testing.T) {
	for _, phase := range []string{"stage", "revalidate", "publish", "edit-before-publish", "mode-before-publish"} {
		t.Run(phase, func(t *testing.T) {
			if phase == "mode-before-publish" && runtime.GOOS == "windows" {
				t.Skip("requires POSIX permission bits")
			}
			dir := fixture(t)
			const first = ".github/CONTRIBUTING.md"
			const next = ".github/ISSUE_TEMPLATE/bug_report.yml"
			for _, name := range []string{first, next, "docs/langs/zh/CONTRIBUTING.md"} {
				writeFixtureFile(t, dir, name, []byte("https://"+templateModule+"\n"))
			}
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
			var writes []string
			for _, target := range plan.changes {
				if target.action != preserve {
					writes = append(writes, target.name)
				}
			}
			if !slices.Equal(writes[:2], []string{first, next}) ||
				!slices.Equal(writes[len(writes)-2:], []string{fundingPath, modulePath}) {
				t.Fatalf("unexpected plan order: %q", writes)
			}
			rename := root.Rename
			var changed, actualChanges, published []string
			var want string
			switch phase {
			case "stage":
				if err := os.Rename(filepath.Join(dir, "docs", "langs", "zh"), filepath.Join(dir, "displaced")); err != nil {
					t.Fatal(err)
				}
				want = "stage docs/langs/zh/CONTRIBUTING.md"
			case "revalidate":
				writeFixtureFile(t, dir, "README.md", []byte("Edited after planning.\n"))
				want = "initialization plan changed"
			case "publish":
				rename = func(from, to string) error {
					if to == modulePath {
						return errors.New("simulated rename failure")
					}
					if err := root.Rename(from, to); err != nil {
						return err
					}
					published = append(published, to)
					return nil
				}
				want = "replace go.mod: simulated rename failure"
				changed = writes[:len(writes)-1]
				actualChanges = changed
			case "edit-before-publish", "mode-before-publish":
				rename = func(from, to string) error {
					if err := root.Rename(from, to); err != nil {
						return err
					}
					if to == first {
						if phase == "edit-before-publish" {
							writeFixtureFile(t, dir, next, []byte("Edited during publication.\n"))
						} else if err := os.Chmod(filepath.Join(dir, next), 0600); err != nil {
							t.Fatal(err)
						}
					}
					return nil
				}
				want = next + " changed before publishing"
				if phase == "mode-before-publish" {
					want = "permissions changed before publishing " + next
				}
				changed = []string{first}
				actualChanges = []string{first, next}
			}
			before := snapshot(t, dir)
			err = applyPlan(root, p, plan, rename)
			if err == nil {
				t.Fatal("wanted a failure")
			}
			requireText(t, err.Error(), want, fmt.Sprintf("\nChanged: %q\nPending: %q", changed, writes[len(changed):]))
			assertChanged(t, dir, before, actualChanges...)
			if phase == "publish" && !slices.Equal(published, writes[:len(writes)-2]) {
				t.Fatalf("unexpected publication order: %q", published)
			}
			if phase == "edit-before-publish" && string(readFixtureFile(t, dir, next)) != "Edited during publication.\n" {
				t.Fatal("concurrent edit was overwritten")
			}
			if phase == "mode-before-publish" {
				actual := snapshot(t, dir)[next]
				if actual.data != before[next].data || actual.mode.Perm() != 0600 {
					t.Fatalf("permissions change was overwritten: %v", actual)
				}
			}
		})
	}
}
