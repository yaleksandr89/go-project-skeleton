package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	mapPath        = "tools/initialization-map.json"
	fundingPath    = ".github/FUNDING.yml"
	modulePath     = "go.mod"
	templateOwner  = "yaleksandr89"
	templateRepo   = "go-project-skeleton"
	templateModule = "github.com/" + templateOwner + "/" + templateRepo
	moduleTemplate = "module @@MODULE@@\n\ngo 1.26.0\n"
	maxMap         = 512 << 10
	maxFile        = 64 << 10
	maxDescription = 512
)

var replacementPaths = []string{
	".github/CONTRIBUTING.md",
	".github/ISSUE_TEMPLATE/bug_report.yml",
	".github/ISSUE_TEMPLATE/config.yml",
	".github/ISSUE_TEMPLATE/feature_request.yml",
	".github/SECURITY.md",
	".github/workflows/ci.yml",
	"AGENTS.md",
	"README.md",
	"docs/langs/de/CONTRIBUTING.md",
	"docs/langs/de/README.md",
	"docs/langs/de/SECURITY.md",
	"docs/langs/de/getting-started.md",
	"docs/langs/en/CONTRIBUTING.md",
	"docs/langs/en/README.md",
	"docs/langs/en/SECURITY.md",
	"docs/langs/en/getting-started.md",
	"docs/langs/es/CONTRIBUTING.md",
	"docs/langs/es/README.md",
	"docs/langs/es/SECURITY.md",
	"docs/langs/es/getting-started.md",
	"docs/langs/fr/CONTRIBUTING.md",
	"docs/langs/fr/README.md",
	"docs/langs/fr/SECURITY.md",
	"docs/langs/fr/getting-started.md",
	"docs/langs/ru/getting-started.md",
	"docs/langs/zh/CONTRIBUTING.md",
	"docs/langs/zh/README.md",
	"docs/langs/zh/SECURITY.md",
	"docs/langs/zh/getting-started.md",
	"example/repeat_test.go",
	modulePath,
}

const usage = `Usage:
  go run ./tools/initializer
  go run ./tools/initializer --help
  go run ./tools/initializer --repo=NAME --description=TEXT [--owner=OWNER] [--display=TITLE] [--branch=BRANCH] [--apply]

Run from the root of a pristine template copy. Omit --apply to preview.
Without arguments, enter the values interactively and type yes to apply.

  --owner        GitHub owner, up to 39 ASCII letters/digits with single
                 internal hyphens. Default: yaleksandr89. Lowercased.
  --repo         Up to 100 lowercase ASCII letters/digits with single internal
                 separators (- _ .). The template name, .git suffix, and v
                 followed only by digits are reserved.
  --display      Up to 120 ASCII letters, digits, spaces, dots, underscores or
                 hyphens. Requires an alphanumeric and no surrounding spaces.
                 Default: repository words title-cased and separated by spaces.
  --description  Nonblank English text, up to 512 UTF-8 bytes on one line.
                 Use printable text without format characters or @@.
  --branch       Single component, up to 100 ASCII letters/digits or _ . -.
                 Starts with a letter, digit or underscore. No consecutive
                 dots, final dot, .lock suffix, Git pseudo-refs or full hex IDs.
                 Default: master.

Windows device names are reserved in owner and repository names.
`

var (
	ownerPattern   = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9]+)*$`)
	repoPattern    = regexp.MustCompile(`^[a-z0-9]+([-_.][a-z0-9]+)*$`)
	displayPattern = regexp.MustCompile(`^[A-Za-z0-9 ._-]+$`)
	alphanumeric   = regexp.MustCompile(`[A-Za-z0-9]`)
	branchPattern  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]{0,99}$`)
	deviceName     = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
	majorVersion   = regexp.MustCompile(`^v[0-9]+$`)
	hexRef         = regexp.MustCompile(`(?i)^([0-9a-f]{40}|[0-9a-f]{64})$`)
	digestPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

type project struct {
	owner, repo, display, description, branch string
}

func (p project) module() string { return "github.com/" + p.owner + "/" + p.repo }
func (p project) url() string    { return "https://" + p.module() }

func parseArgs(args []string) (map[string]string, bool, error) {
	values := make(map[string]string)
	apply := false
	for _, arg := range args {
		if arg == "--apply" && !apply {
			apply = true
			continue
		}
		if len(arg) > len("--description=")+maxDescription {
			return nil, false, errors.New("option exceeds maximum length; see --help")
		}
		name, value, hasValue := strings.Cut(arg, "=")
		switch name {
		case "--owner", "--repo", "--display", "--description", "--branch":
			if !hasValue || value == "" || values[name] != "" {
				return nil, false, fmt.Errorf("provide %s=value exactly once; see --help", name)
			}
			values[name] = value
		default:
			return nil, false, fmt.Errorf("unexpected or repeated option %q; see --help", name)
		}
	}
	return values, apply, nil
}

func validate(values map[string]string) (project, error) {
	p := project{values["--owner"], values["--repo"], values["--display"], values["--description"], values["--branch"]}
	if p.owner == "" {
		p.owner = templateOwner
	}
	if len(p.owner) > 39 || !ownerPattern.MatchString(p.owner) || deviceName.MatchString(p.owner) {
		return project{}, errors.New("invalid owner; use a GitHub owner name as described in --help")
	}
	p.owner = strings.ToLower(p.owner)
	base, _, _ := strings.Cut(p.repo, ".")
	if len(p.repo) > 100 || !repoPattern.MatchString(p.repo) || p.repo == templateRepo ||
		strings.HasSuffix(p.repo, ".git") || deviceName.MatchString(base) || majorVersion.MatchString(p.repo) {
		return project{}, errors.New("invalid or missing repository name; see --help")
	}
	if p.display == "" {
		words := strings.FieldsFunc(p.repo, func(r rune) bool { return strings.ContainsRune("-_.", r) })
		for i, word := range words {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
		p.display = strings.Join(words, " ")
	}
	if len(p.display) > 120 || p.display != strings.TrimSpace(p.display) ||
		!displayPattern.MatchString(p.display) || !alphanumeric.MatchString(p.display) {
		return project{}, errors.New("invalid display name; see --help")
	}
	if len(p.description) > maxDescription || !utf8.ValidString(p.description) ||
		strings.TrimSpace(p.description) == "" || strings.Contains(p.description, "@@") ||
		strings.ContainsFunc(p.description, func(r rune) bool { return !unicode.IsPrint(r) && !unicode.Is(unicode.Zs, r) }) {
		return project{}, errors.New("invalid or missing description; provide one printable UTF-8 line without @@")
	}
	// Surrounding spaces can turn a standalone Markdown line into a code block.
	p.description = strings.TrimSpace(p.description)
	if p.branch == "" {
		p.branch = "master"
	}
	if !branchPattern.MatchString(p.branch) || strings.Contains(p.branch, "..") ||
		strings.HasSuffix(p.branch, ".") || strings.HasSuffix(strings.ToLower(p.branch), ".lock") ||
		hexRef.MatchString(p.branch) {
		return project{}, errors.New("invalid branch name; see --help")
	}
	switch strings.ToUpper(p.branch) {
	case "HEAD", "FETCH_HEAD", "ORIG_HEAD", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD",
		"REBASE_HEAD", "BISECT_HEAD", "AUTO_MERGE", "MERGE_AUTOSTASH":
		return project{}, errors.New("branch name is a reserved Git ref; see --help")
	}
	return p, nil
}

func readLine(in *bufio.Reader, out io.Writer, prompt string) (string, error) {
	if _, err := fmt.Fprint(out, prompt); err != nil {
		return "", err
	}
	line, err := in.ReadSlice('\n')
	value := string(line)
	if strings.HasSuffix(value, "\n") {
		value = strings.TrimSuffix(strings.TrimSuffix(value, "\n"), "\r")
	}
	if errors.Is(err, bufio.ErrBufferFull) || len(value) > maxDescription {
		return "", errors.New("interactive input exceeds maximum length")
	}
	if err != nil {
		return "", err
	}
	return value, nil
}

func run(directory string, args []string, stdin io.Reader, stdout io.Writer) (err error) {
	if len(args) == 1 && args[0] == "--help" {
		_, err := io.WriteString(stdout, usage)
		return err
	}
	values, apply, err := parseArgs(args)
	if err != nil {
		return err
	}
	interactive := len(args) == 0
	input := bufio.NewReaderSize(stdin, maxDescription+3)
	if interactive {
		prompts := []struct{ option, prompt string }{
			{"--owner", "Owner [yaleksandr89]: "},
			{"--repo", "Repository: "},
			{"--display", "Display [repository words]: "},
			{"--description", "Description: "},
			{"--branch", "Branch [master]: "},
		}
		for _, field := range prompts {
			value, err := readLine(input, stdout, field.prompt)
			if err != nil {
				return fmt.Errorf("read %s: %w", field.option, err)
			}
			values[field.option] = value
		}
	}
	p, err := validate(values)
	if err != nil {
		return err
	}

	root, err := openTemplateRoot(directory)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	plan, err := buildPlan(root, p)
	if err != nil {
		return err
	}
	if err := showPlan(stdout, p, plan); err != nil {
		return err
	}
	if interactive {
		answer, err := readLine(input, stdout, "Apply this plan? [yes/no]: ")
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read confirmation: %w", err)
		}
		apply = err == nil && answer == "yes"
		if apply {
			if err := verifyPlan(root, p, plan); err != nil {
				return err
			}
		}
	}
	if !apply {
		_, err := fmt.Fprintln(stdout, "No files changed.")
		return err
	}
	if err := applyPlan(root, p, plan, root.Rename); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "Initialization applied.\nReview the changes, then remove the initializer, map and optional cover through Git as described in the getting-started guide.")
	return err
}

func openTemplateRoot(directory string) (*os.Root, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve template directory: %w", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("resolve template directory: %w", err)
	}
	expected, err := os.Lstat(canonical)
	if err != nil {
		return nil, fmt.Errorf("inspect template directory: %w", err)
	}
	if !plainDirectory(expected) {
		return nil, errors.New("template root must be a regular directory")
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, fmt.Errorf("open template root: %w", err)
	}
	actual, err := root.Lstat(".")
	if err != nil || !plainDirectory(actual) || !os.SameFile(expected, actual) {
		return nil, errors.Join(errors.New("template directory changed while opening"), err, root.Close())
	}
	return root, nil
}

func plainDirectory(info os.FileInfo) bool {
	return info.Mode().Type() == os.ModeDir && !windowsReparsePoint(info)
}

func plainFile(info os.FileInfo) bool {
	return info.Mode().IsRegular() && !windowsReparsePoint(info)
}

func windowsReparsePoint(info os.FileInfo) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	// Go represents some reparse points (for example deduplicated files) as
	// regular files. Read Win32FileAttributeData without an OS-specific source file.
	const fileAttributeReparsePoint = 0x400
	data := reflect.ValueOf(info.Sys())
	if data.Kind() != reflect.Ptr || data.IsNil() || data.Elem().Kind() != reflect.Struct {
		return true
	}
	attributes := data.Elem().FieldByName("FileAttributes")
	return attributes.Kind() != reflect.Uint32 || attributes.Uint()&fileAttributeReparsePoint != 0
}

func checkParents(root *os.Root, name string) error {
	parent := ""
	components := strings.Split(path.Dir(name), "/")
	if components[0] == "." {
		return nil
	}
	for _, component := range components {
		parent = path.Join(parent, component)
		info, err := root.Lstat(parent)
		if err != nil {
			return err
		}
		if !plainDirectory(info) {
			return fmt.Errorf("%s must be a directory without links or irregular entries", parent)
		}
	}
	return nil
}

func readFile(root *os.Root, name string, limit int) ([]byte, os.FileMode, error) {
	if err := checkParents(root, name); err != nil {
		return nil, 0, err
	}
	before, err := root.Lstat(name)
	if err != nil {
		return nil, 0, err
	}
	if !plainFile(before) {
		return nil, 0, fmt.Errorf("%s must be a regular file without links", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, 0, err
	}
	actual, err := file.Stat()
	if err != nil || !plainFile(actual) || !os.SameFile(before, actual) {
		return nil, 0, errors.Join(fmt.Errorf("%s changed while opening", name), err, file.Close())
	}
	data, readErr := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err := errors.Join(readErr, file.Close()); err != nil {
		return nil, 0, err
	}
	if len(data) > limit {
		return nil, 0, fmt.Errorf("%s exceeds %d bytes", name, limit)
	}
	return data, actual.Mode().Perm(), nil
}

// decodeObject preserves exact field names and rejects duplicate keys.
func decodeObject(data []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, errors.New("expected a JSON object")
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key := token.(string)
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("duplicate field %q", key)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after JSON object")
	}
	return fields, nil
}

func markdown(text string) string {
	var escaped strings.Builder
	for _, r := range text {
		// CommonMark's four ASCII punctuation ranges.
		switch {
		case '!' <= r && r <= '/', ':' <= r && r <= '@', '[' <= r && r <= '`', '{' <= r && r <= '~':
			escaped.WriteByte('\\')
		}
		escaped.WriteRune(r)
	}
	return escaped.String()
}

type action uint8

const (
	replace action = iota
	remove
	preserve
)

type change struct {
	name    string
	digest  [sha256.Size]byte
	mode    os.FileMode
	content string
	action  action
}

type plan struct {
	mapDigest [sha256.Size]byte
	changes   []change
}

func usableContent(content string) bool {
	return content != "" && len(content) <= maxFile && utf8.ValidString(content) &&
		!strings.ContainsRune(content, 0)
}

func buildPlan(root *os.Root, p project) (plan, error) {
	originalModule, _, err := readFile(root, modulePath, maxFile)
	if err != nil {
		return plan{}, fmt.Errorf("check original go.mod: %w", err)
	}
	if string(originalModule) != strings.Replace(moduleTemplate, "@@MODULE@@", templateModule, 1) {
		return plan{}, errors.New("go.mod is not the pristine template module; use a fresh, uninitialized copy")
	}
	data, _, err := readFile(root, mapPath, maxMap)
	if err != nil {
		return plan{}, fmt.Errorf("read %s: %w", mapPath, err)
	}
	if !utf8.Valid(data) {
		return plan{}, fmt.Errorf("%s must contain valid UTF-8", mapPath)
	}
	fields, err := decodeObject(data)
	if err != nil {
		return plan{}, fmt.Errorf("decode %s: %w", mapPath, err)
	}
	var schema int
	var fundingHash string
	if len(fields) != 3 || json.Unmarshal(fields["schema"], &schema) != nil || schema != 1 ||
		json.Unmarshal(fields["fundingSha256"], &fundingHash) != nil || !digestPattern.MatchString(fundingHash) {
		return plan{}, fmt.Errorf("%s has unexpected schema, fields or funding SHA-256", mapPath)
	}
	files, err := decodeObject(fields["files"])
	if err != nil {
		return plan{}, fmt.Errorf("decode %s files: %w", mapPath, err)
	}
	if len(files) != len(replacementPaths) {
		return plan{}, fmt.Errorf("%s has an unexpected file set", mapPath)
	}
	result := plan{mapDigest: sha256.Sum256(data)}
	replacer := strings.NewReplacer(
		"@@GITHUB_URL@@", p.url(),
		"@@MODULE@@", p.module(),
		"@@REPO@@", p.repo,
		"@@BRANCH@@", p.branch,
		"@@DISPLAY@@", markdown(p.display),
		"@@DESCRIPTION@@", markdown(p.description),
	)
	for _, name := range replacementPaths {
		entry, err := decodeObject(files[name])
		if err != nil {
			return plan{}, fmt.Errorf("invalid or missing map entry for %s: %w", name, err)
		}
		var digest, template string
		if len(entry) != 2 || json.Unmarshal(entry["sha256"], &digest) != nil ||
			json.Unmarshal(entry["content"], &template) != nil || !usableContent(template) ||
			strings.Contains(strings.ToLower(template), templateRepo) || strings.Contains(template, "skeleton-only:") {
			return plan{}, fmt.Errorf("invalid fields or template content for %s", name)
		}
		content := replacer.Replace(template)
		if !usableContent(content) || strings.Contains(content, "@@") {
			return plan{}, fmt.Errorf("%s has invalid replacement content or unresolved tokens", name)
		}
		if name == modulePath && template != moduleTemplate {
			return plan{}, errors.New("replacement go.mod must preserve the module template and Go 1.26.0 floor")
		}
		target, err := preimage(root, name, digest)
		if err != nil {
			return plan{}, err
		}
		target.content = content
		result.changes = append(result.changes, target)
	}
	funding, err := preimage(root, fundingPath, fundingHash)
	if err != nil {
		return plan{}, err
	}
	funding.action = preserve
	if p.owner != templateOwner {
		funding.action = remove
	}
	// The module is the repeat guard and must change only after all other operations.
	result.changes = slices.Insert(result.changes, len(result.changes)-1, funding)
	return result, nil
}

func preimage(root *os.Root, name, expected string) (change, error) {
	if !digestPattern.MatchString(expected) {
		return change{}, fmt.Errorf("invalid SHA-256 for %s", name)
	}
	data, mode, err := readFile(root, name, maxFile)
	if err != nil {
		return change{}, fmt.Errorf("check %s: %w", name, err)
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != expected {
		return change{}, fmt.Errorf("%s differs from the original template; use a pristine copy", name)
	}
	return change{name: name, digest: digest, mode: mode}, nil
}

func verifyPlan(root *os.Root, p project, original plan) error {
	current, err := buildPlan(root, p)
	if err != nil {
		return fmt.Errorf("revalidate plan: %w", err)
	}
	if original.mapDigest != current.mapDigest || !slices.Equal(original.changes, current.changes) {
		return errors.New("initialization plan changed; inspect the template and preview again")
	}
	return nil
}

func showPlan(out io.Writer, p project, plan plan) error {
	var text strings.Builder
	fmt.Fprintf(&text, "Owner: %s\nRepo: %s\nModule: %s\nDisplay: %s\nDescription: %s\nBranch: %s\nURL: %s\n",
		p.owner, p.repo, p.module(), p.display, p.description, p.branch, p.url())
	targets := slices.Clone(plan.changes)
	slices.SortFunc(targets, func(a, b change) int { return strings.Compare(a.name, b.name) })
	for _, target := range targets {
		switch target.action {
		case replace:
			fmt.Fprintln(&text, "Replace", target.name)
		case remove:
			fmt.Fprintln(&text, "Remove", target.name)
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

type temporary struct {
	name string
	info os.FileInfo
}

func stage(root *os.Root, target change) (temporary, error) {
	if err := checkParents(root, target.name); err != nil {
		return temporary{}, err
	}
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return temporary{}, err
	}
	name := path.Join(path.Dir(target.name), ".initializer-"+hex.EncodeToString(suffix[:]))
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return temporary{}, err
	}
	info, err := file.Stat()
	temp := temporary{name: name, info: info}
	if err != nil {
		return temp, errors.Join(err, file.Close())
	}
	n, err := io.WriteString(file, target.content)
	if err == nil && n != len(target.content) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = file.Chmod(target.mode)
	}
	if err == nil {
		err = file.Sync()
	}
	return temp, errors.Join(err, file.Close())
}

func checkTemporary(root *os.Root, temp temporary) error {
	if err := checkParents(root, temp.name); err != nil {
		return err
	}
	info, err := root.Lstat(temp.name)
	if err != nil {
		return err
	}
	if !plainFile(info) || (temp.info != nil && !os.SameFile(temp.info, info)) {
		return fmt.Errorf("temporary file %s was replaced", temp.name)
	}
	return nil
}

func applyPlan(root *os.Root, p project, plan plan, rename func(string, string) error) (err error) {
	temps := make([]temporary, len(plan.changes))
	var changed []string
	var pending []string
	for _, target := range plan.changes {
		if target.action != preserve {
			pending = append(pending, target.name)
		}
	}
	defer func() {
		for _, temp := range temps {
			if temp.name == "" {
				continue
			}
			cleanupErr := checkTemporary(root, temp)
			if cleanupErr == nil {
				cleanupErr = root.Remove(temp.name)
			}
			if cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("clean up %s: %w", temp.name, cleanupErr))
			}
		}
		if err != nil {
			err = fmt.Errorf("%w\nChanged: %q\nPending: %q", err, changed, pending)
		}
	}()
	for i, target := range plan.changes {
		if target.action != replace {
			continue
		}
		temp, err := stage(root, target)
		temps[i] = temp
		if err != nil {
			return fmt.Errorf("stage %s: %w", target.name, err)
		}
	}
	if err := verifyPlan(root, p, plan); err != nil {
		return err
	}
	for i, target := range plan.changes {
		if target.action == preserve {
			continue
		}
		if target.action == replace {
			if err := checkTemporary(root, temps[i]); err != nil {
				return fmt.Errorf("verify staging file for %s: %w", target.name, err)
			}
		}
		current, err := preimage(root, target.name, hex.EncodeToString(target.digest[:]))
		if err != nil {
			return fmt.Errorf("before publishing %s: %w", target.name, err)
		}
		if current.mode != target.mode {
			return fmt.Errorf("permissions changed before publishing %s", target.name)
		}
		if target.action == remove {
			if err := root.Remove(target.name); err != nil {
				return fmt.Errorf("remove %s: %w", target.name, err)
			}
		} else {
			if err := rename(temps[i].name, target.name); err != nil {
				return fmt.Errorf("replace %s: %w", target.name, err)
			}
			temps[i] = temporary{}
		}
		changed = append(changed, target.name)
		pending = pending[1:]
	}
	return nil
}
