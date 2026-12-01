package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	fundingPath    = ".github/FUNDING.yml"
	modulePath     = "go.mod"
	templateOwner  = "yaleksandr89"
	templateRepo   = "go-project-skeleton"
	templateModule = "github.com/" + templateOwner + "/" + templateRepo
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
	"examples/repeat/main.go",
	modulePath,
}

const usage = `Usage:
  go run ./tools/initializer
  go run ./tools/initializer --help
  go run ./tools/initializer --repo=NAME --description=TEXT [--owner=OWNER] [--display=TITLE] [--branch=BRANCH] [--apply]

Run from the root of an uninitialized template copy. Omit --apply to preview.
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
	_, err = fmt.Fprintln(stdout, "Initialization applied.\nReview the changes, then remove the initializer and optional cover through Git as described in the getting-started guide.")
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
	changes []change
}

func capture(root *os.Root, name string) (change, string, error) {
	data, mode, err := readFile(root, name, maxFile)
	if err != nil {
		return change{}, "", fmt.Errorf("check %s: %w", name, err)
	}
	content := string(data)
	if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return change{}, "", fmt.Errorf("%s must contain valid UTF-8 without NUL", name)
	}
	return change{name: name, digest: sha256.Sum256(data), mode: mode}, content, nil
}

func buildPlan(root *os.Root, p project) (plan, error) {
	// Check the repeat guard first, even if a previous run removed funding.
	module, content, err := capture(root, modulePath)
	if err != nil {
		return plan{}, err
	}
	module.content, err = replaceModule(content, p.module())
	if err != nil {
		return plan{}, err
	}

	var result plan
	for _, name := range replacementPaths {
		if name == modulePath {
			continue
		}
		target, content, err := capture(root, name)
		if err != nil {
			return plan{}, err
		}
		target.content, err = transform(name, content, p)
		if err != nil {
			return plan{}, fmt.Errorf("%s: %w", name, err)
		}
		if target.content == content {
			target.action = preserve
		}
		result.changes = append(result.changes, target)
	}
	funding, _, err := capture(root, fundingPath)
	if err != nil {
		return plan{}, err
	}
	funding.action = preserve
	if p.owner != templateOwner {
		funding.action = remove
	}
	// The repeat guard is published only after all other operations.
	result.changes = append(result.changes, funding, module)
	return result, nil
}

var (
	moduleDirective = regexp.MustCompile(`^[ \t]*module(?:[ \t()\[\]{},]|//|/\*|$)`)
	moduleBlock     = regexp.MustCompile(`^[ \t]*[a-z]+[ \t]*\([ \t]*$`)
	moduleValue     = regexp.MustCompile(`^[ \t]*module[ \t]+(` + regexp.QuoteMeta(templateModule) + `)[ \t]*(?://.*)?$`)
	repositoryURL   = regexp.MustCompile(`https://` + regexp.QuoteMeta(templateModule) + `[a-zA-Z0-9._%~-]*(?:/blob/master/)?`)
	cloneDirectory  = regexp.MustCompile(`^([ \t]*cd[ \t]+)` + templateRepo + `([ \t]*)$`)
	atxTitle        = regexp.MustCompile(`^( {0,3}#)([ \t]+|$)`)
	atxSuffix       = regexp.MustCompile(`(?:[ \t]+#+)?[ \t]*$`)
	nonParagraph    = regexp.MustCompile(`^ {0,3}(?:[#><]|[-+*](?:[ \t]|$)|[0-9]{1,9}[.)](?:[ \t]|$))`)
	setextTitle     = regexp.MustCompile(`^ {0,3}=+[ \t]*$`)
	fenceLine       = regexp.MustCompile("^ {0,3}(" + "`{3,}|~{3,})(.*)$")
	tableRule       = regexp.MustCompile(`^[ \t]*\|?[ \t]*:?-+:?[ \t]*(?:\|[ \t]*:?-+:?[ \t]*)+\|?[ \t]*$`)
	languageLink    = regexp.MustCompile(`\]\((?:docs/langs/(?:de|en|es|fr|zh)/README\.md|\.\./(?:de|en|es|fr|zh)/README\.md|\.\./\.\./\.\./README\.md)(?:[)#])`)
	templateSetting = regexp.MustCompile(`^( {0,3}\|[ \t]*Template repository[ \t]*\|[ \t]*)(?:\\.|[^|\\])*?([ \t]*\|[ \t]*)$`)
	protectionCell  = regexp.MustCompile(`^ {0,3}\|[^|]*\|[ \t]*Protect (master)[ \t]*\|[ \t]*Protect release tags(?:[ (]|\|)`)
	markerComment   = regexp.MustCompile(`^ {0,3}<!--[ \t]*skeleton-only[ \t]*:`)
	templateMarker  = regexp.MustCompile(`^ {0,3}<!--[ \t]*skeleton-only:(start|end)[ \t]*-->[ \t]*$`)
	yamlKey         = regexp.MustCompile(`^ *([a-z_]+|'[a-z_]+'|"[a-z_]+")[ \t]*:[ \t]*(.*)$`)
	branchValue     = regexp.MustCompile(`^\[[ \t]*(?:master|'master'|"master")[ \t]*\]([ \t]+#.*|[ \t]*)$`)
)

func lineBody(line string) string {
	body, hasNewline := strings.CutSuffix(line, "\n")
	if hasNewline {
		body = strings.TrimSuffix(body, "\r")
	}
	return body
}

func replaceModule(content, module string) (string, error) {
	offset, start, end := 0, -1, 0
	inBlock := false
	for _, line := range strings.SplitAfter(content, "\n") {
		body := lineBody(line)
		if moduleDirective.MatchString(body) {
			match := moduleValue.FindStringSubmatchIndex(body)
			if inBlock || start >= 0 || match == nil {
				return "", errors.New("go.mod must declare the original template module exactly once; use an uninitialized copy")
			}
			start, end = offset+match[2], offset+match[3]
		}
		code, _, _ := strings.Cut(body, "//")
		switch {
		case moduleBlock.MatchString(code):
			inBlock = true
		case strings.Trim(code, " \t") == ")":
			inBlock = false
		}
		offset += len(line)
	}
	if start < 0 {
		return "", errors.New("go.mod is missing the original template module directive")
	}
	return content[:start] + module + content[end:], nil
}

func replaceSampleImport(name, content, module string) (string, error) {
	files := token.NewFileSet()
	source, err := parser.ParseFile(files, name, content, parser.ImportsOnly)
	if err != nil {
		return "", err
	}
	start, end := -1, 0
	for _, spec := range source.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		if importPath != templateModule+"/example" {
			continue
		}
		if start >= 0 {
			return "", errors.New("duplicate template example import")
		}
		start = files.File(spec.Pos()).Offset(spec.Path.Pos())
		// The path is one literal; leave both its delimiters and the alias intact.
		end = start + len(spec.Path.Value)
		if content[start] == '`' {
			// The Go scanner strips carriage returns from raw literals.
			end = start + 2 + strings.IndexByte(content[start+1:], '`')
		}
	}
	if start < 0 {
		return "", errors.New("missing template example import")
	}
	return content[:start+1] + module + "/example" + content[end-1:], nil
}

// yamlChildren identifies direct mapping entries by indentation in the inline
// trigger layout used here. Deeper entries cannot supply a trigger or filter.
func yamlChildren(lines []string, parent int) map[string][]int {
	children := make(map[string][]int)
	indent := -1
	if parent >= 0 {
		indent = len(lineBody(lines[parent])) - len(strings.TrimLeft(lineBody(lines[parent]), " "))
	}
	childIndent := -1
	if parent < 0 {
		childIndent = 0
	}
	for i := parent + 1; i < len(lines); i++ {
		body := lineBody(lines[i])
		text := strings.TrimLeft(body, " ")
		if strings.TrimSpace(text) == "" || strings.HasPrefix(text, "#") {
			continue
		}
		depth := len(body) - len(text)
		if depth <= indent {
			break
		}
		if childIndent < 0 || depth < childIndent {
			childIndent = depth
			clear(children)
		}
		if depth != childIndent {
			continue
		}
		if match := yamlKey.FindStringSubmatch(body); match != nil {
			key := strings.Trim(match[1], `'"`)
			children[key] = append(children[key], i)
		}
	}
	return children
}

func replaceWorkflow(content, branch string) (string, error) {
	lines := strings.SplitAfter(content, "\n")
	on := yamlChildren(lines, -1)["on"]
	if len(on) != 1 || !yamlBlockHeader(lines[on[0]]) {
		return "", errors.New("expected one top-level on mapping")
	}
	triggers := yamlChildren(lines, on[0])
	for _, name := range []string{"pull_request", "push"} {
		trigger := triggers[name]
		if len(trigger) != 1 || !yamlBlockHeader(lines[trigger[0]]) {
			return "", fmt.Errorf("expected one %s trigger mapping under on", name)
		}
		filters := yamlChildren(lines, trigger[0])["branches"]
		if len(filters) != 1 {
			return "", fmt.Errorf("expected one branches filter under on.%s", name)
		}
		i := filters[0]
		key := yamlKey.FindStringSubmatchIndex(lineBody(lines[i]))
		value := branchValue.FindStringSubmatchIndex(lines[i][key[4]:key[5]])
		if value == nil {
			return "", fmt.Errorf("expected a single inline master branch under on.%s", name)
		}
		lines[i] = lines[i][:key[4]] + "['" + branch + "']" + lines[i][key[4]+value[2]:]
	}
	return strings.Join(lines, ""), nil
}

func yamlBlockHeader(line string) bool {
	value := yamlKey.FindStringSubmatch(lineBody(line))[2]
	return value == "" || strings.HasPrefix(value, "#")
}

// markdownFences tracks only top-level fenced examples. Their lines cannot
// delimit template blocks or serve as headings, cover images or table rows.
func markdownFences(lines []string) []bool {
	fenced := make([]bool, len(lines))
	var opening string
	for i, line := range lines {
		fenced[i] = opening != ""
		match := fenceLine.FindStringSubmatch(lineBody(line))
		if match == nil {
			continue
		}
		if opening == "" {
			if match[1][0] == '`' && strings.ContainsRune(match[2], '`') {
				continue
			}
			opening = match[1]
			fenced[i] = true
		} else if strings.HasPrefix(match[1], opening) && strings.TrimSpace(match[2]) == "" {
			opening = ""
		}
	}
	return fenced
}

func blankLine(line string) bool { return strings.Trim(lineBody(line), " \t") == "" }

func removeMarkdownBlock(lines []string, start, end int) []string {
	if end < len(lines) {
		switch {
		case blankLine(lines[end]) && (start == 0 || blankLine(lines[start-1])):
			end++
		case start > 0 && !blankLine(lines[start-1]) && !blankLine(lines[end]):
			// Keep adjacent paragraphs distinct when the block was their only separator.
			previous := lines[start-1]
			return slices.Replace(lines, start, end, previous[len(lineBody(previous)):])
		}
	}
	return slices.Delete(lines, start, end)
}

func removeTemplateSections(lines []string) ([]string, error) {
	type section struct{ start, end int }
	var sections []section
	start := -1
	fenced := markdownFences(lines)
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		body := lineBody(line)
		if !markerComment.MatchString(body) {
			continue
		}
		match := templateMarker.FindStringSubmatch(body)
		if match == nil {
			return nil, errors.New("malformed skeleton-only marker")
		}
		switch match[1] {
		case "start":
			if start >= 0 {
				return nil, errors.New("nested skeleton-only markers")
			}
			start = i
		case "end":
			if start < 0 {
				return nil, errors.New("unmatched skeleton-only end marker")
			}
			sections = append(sections, section{start, i + 1})
			start = -1
		}
	}
	if start >= 0 {
		return nil, errors.New("unmatched skeleton-only start marker")
	}
	for i := len(sections) - 1; i >= 0; i-- {
		lines = removeMarkdownBlock(lines, sections[i].start, sections[i].end)
	}
	return lines, nil
}

func standaloneCover(line string, destination *regexp.Regexp) bool {
	body := lineBody(line)
	trimmed := strings.TrimLeft(body, " ")
	if len(body)-len(trimmed) > 3 {
		return false
	}
	body, ok := strings.CutPrefix(trimmed, "![")
	if !ok {
		return false
	}
	depth := 1
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return destination.MatchString(body[i+1:])
			}
		}
	}
	return false
}

func removeCover(lines []string, cover string) []string {
	cover = regexp.QuoteMeta(cover)
	destination := regexp.MustCompile(`^\([ \t]*(?:` + cover + `|<` + cover + `>)(?:[ \t]+(?:"[^"]*"|'[^']*'|\([^()]*\)))?[ \t]*\)[ \t]*$`)
	fenced := markdownFences(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		if fenced[i] || !standaloneCover(lines[i], destination) {
			continue
		}
		start, end := i-1, i+1
		for start >= 0 && blankLine(lines[start]) {
			start--
		}
		for end < len(lines) && blankLine(lines[end]) {
			end++
		}
		if start >= 0 && end < len(lines) &&
			strings.TrimSpace(lines[start]) == "<!-- skeleton-cover:start -->" &&
			strings.TrimSpace(lines[end]) == "<!-- skeleton-cover:end -->" {
			lines = removeMarkdownBlock(lines, start, end+1)
			i = start
		} else {
			lines = removeMarkdownBlock(lines, i, i+1)
		}
	}
	return lines
}

func addReadmeMetadata(lines []string, p project) string {
	first := slices.IndexFunc(lines, func(line string) bool { return !blankLine(line) })
	title := markdown(p.display)
	description := markdown(p.description)
	newline := "\n"
	if len(lines) > 0 && strings.HasSuffix(lines[0], "\r\n") {
		newline = "\r\n"
	}
	if first < 0 {
		return "# " + title + newline + newline + description + newline + strings.Join(lines, "")
	}
	body := lineBody(lines[first])
	if eol := lines[first][len(body):]; eol != "" {
		newline = eol
	}
	insert := first + 1
	if match := atxTitle.FindStringSubmatch(body); match != nil {
		prefix := match[0]
		if match[2] == "" {
			prefix += " "
		}
		suffix := atxSuffix.FindString(body[len(match[0]):])
		lines[first] = prefix + title + suffix + newline
	} else if first+1 < len(lines) && setextTitle.MatchString(lineBody(lines[first+1])) &&
		!fenceLine.MatchString(body) && !nonParagraph.MatchString(body) &&
		len(body)-len(strings.TrimLeft(body, " ")) <= 3 && !strings.HasPrefix(body, "\t") {
		lines[first] = title + newline
		insert++
	} else {
		return "# " + title + newline + newline + description + newline + newline + strings.Join(lines, "")
	}
	fenced := markdownFences(lines)
	for i := insert + 1; i < len(lines); i++ {
		if fenced[i-1] || fenced[i] || !strings.ContainsRune(lines[i-1], '|') || !tableRule.MatchString(lineBody(lines[i])) {
			continue
		}
		end, selector := i+1, false
		for end < len(lines) && !fenced[end] && strings.ContainsRune(lines[end], '|') {
			selector = selector || languageLink.MatchString(lines[end])
			end++
		}
		if selector {
			insert = end
			break
		}
	}
	var addition strings.Builder
	if !strings.HasSuffix(lines[insert-1], "\n") {
		addition.WriteString(newline)
	}
	addition.WriteString(newline + description + newline)
	if insert < len(lines) && !blankLine(lines[insert]) {
		addition.WriteString(newline)
	}
	return strings.Join(slices.Insert(lines, insert, addition.String()), "")
}

func transform(name, content string, p project) (string, error) {
	switch name {
	case ".github/workflows/ci.yml":
		return replaceWorkflow(content, p.branch)
	case "example/repeat_test.go", "examples/repeat/main.go":
		return replaceSampleImport(name, content, p.module())
	}
	base := path.Base(name)
	lines := strings.SplitAfter(content, "\n")
	switch base {
	case "README.md", "AGENTS.md", "SECURITY.md", "getting-started.md":
		var err error
		lines, err = removeTemplateSections(lines)
		if err != nil {
			return "", err
		}
	}
	if base == "README.md" {
		cover := "docs/assets/" + templateRepo + "-readme-cover.png"
		if name != base {
			cover = "../../" + strings.TrimPrefix(cover, "docs/")
		}
		lines = removeCover(lines, cover)
	}
	var fenced []bool
	if base == "getting-started.md" {
		fenced = markdownFences(lines)
	}
	const oldURL = "https://" + templateModule
	for i, line := range lines {
		body := lineBody(line)
		eol := line[len(body):]
		body = repositoryURL.ReplaceAllStringFunc(body, func(link string) string {
			switch link {
			case oldURL + "/blob/master/":
				return p.url() + "/blob/" + p.branch + "/"
			case oldURL, oldURL + ".git":
				return p.url() + link[len(oldURL):]
			}
			return link
		})
		if match := cloneDirectory.FindStringSubmatch(body); match != nil {
			body = match[1] + p.repo + match[2]
		}
		if base == "getting-started.md" && !fenced[i] {
			if match := templateSetting.FindStringSubmatch(body); match != nil {
				body = match[1] + "OFF" + match[2]
			}
			if i+1 < len(lines) && tableRule.MatchString(lineBody(lines[i+1])) {
				if match := protectionCell.FindStringSubmatchIndex(body); match != nil {
					body = body[:match[2]] + p.branch + body[match[3]:]
				}
			}
		}
		lines[i] = body + eol
	}
	if base == "README.md" {
		return addReadmeMetadata(lines, p), nil
	}
	return strings.Join(lines, ""), nil
}

func verifyPlan(root *os.Root, p project, original plan) error {
	current, err := buildPlan(root, p)
	if err != nil {
		return fmt.Errorf("revalidate plan: %w", err)
	}
	if !slices.Equal(original.changes, current.changes) {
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
		data, mode, err := readFile(root, target.name, maxFile)
		if err != nil {
			return fmt.Errorf("before publishing %s: %w", target.name, err)
		}
		if sha256.Sum256(data) != target.digest {
			return fmt.Errorf("%s changed before publishing", target.name)
		}
		if mode != target.mode {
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
