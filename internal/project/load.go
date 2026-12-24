// SPDX-License-Identifier: GPL-3.0-or-later

package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

// The keys of the file.
const (
	versionKey = "version"
	buildsKey  = "builds"
	nameKey    = "name"
	roleKey    = "role"
	dirKey     = "dir"
	outKey     = "out"
	pluginsKey = "plugins"
	idKey      = "id"
	optionsKey = "options"
)

// The roles of a build.
const (
	clientRole = "client"
	serverRole = "server"
)

// The shapes of names, the same as in restc.schema.json.
var (
	namePattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	optionKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

// entry is one key and value of a mapping.
type entry struct {
	key     string
	keyNode ast.Node
	value   ast.Node
}

// mapping is the entries of a mapping node, in the order of the file.
type mapping struct {
	node    ast.Node
	entries []entry
}

// find returns the value of the key, if the mapping has it.
func (parsed mapping) find(key string) (ast.Node, bool) {
	for _, candidate := range parsed.entries {
		if candidate.key == key {
			return candidate.value, true
		}
	}
	return nil, false
}

// decoder turns the syntax tree into a File. It walks the tree itself, so that every
// complaint has a position and a string, a boolean and a number stay different things.
type decoder struct {
	anchors map[string]ast.Node

	// subject names the build being read, and starts every message about it.
	subject string
}

// Load reads the project file of the directory. It returns ErrProjectFileNotFound when there
// is none, which tells an absent file apart from a broken one.
func Load(directory string) (*File, error) {
	source, err := readProjectFile(filepath.Join(directory, FILE_NAME))
	if err != nil {
		return nil, err
	}
	root, err := parseDocument(source)
	if err != nil {
		return nil, err
	}

	reader := &decoder{anchors: collectAnchors(root)}
	return reader.file(root)
}

// readProjectFile returns the content of a regular file. Anything else under the name, a
// symlink included, is rejected rather than followed.
func readProjectFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrProjectFileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidProjectFile, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s is not a regular file", ErrInvalidProjectFile, FILE_NAME)
	}

	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidProjectFile, err)
	}
	return source, nil
}

// parseDocument parses the file, which must hold exactly one YAML document.
func parseDocument(source []byte) (ast.Node, error) {
	parsed, err := parser.ParseBytes(source, 0)
	if err != nil {
		return nil, syntaxFailure(err)
	}
	if len(parsed.Docs) != 1 || parsed.Docs[0].Body == nil {
		return nil, fmt.Errorf("%w: %s must hold one YAML document", ErrInvalidProjectFile, FILE_NAME)
	}
	return parsed.Docs[0].Body, nil
}

// syntaxFailure describes a YAML error, with its position when the parser has one.
func syntaxFailure(err error) error {
	var positioned yaml.Error
	if !errors.As(err, &positioned) || positioned.GetToken() == nil {
		return fmt.Errorf("%w: %w", ErrInvalidProjectFile, err)
	}
	position := positioned.GetToken().Position
	return fmt.Errorf("%w: %s:%d:%d: %s",
		ErrInvalidProjectFile, FILE_NAME, position.Line, position.Column, positioned.GetMessage())
}

// anchorCollector gathers the anchored nodes of a tree.
type anchorCollector map[string]ast.Node

// Visit records an anchor and carries on into the tree.
func (collector anchorCollector) Visit(node ast.Node) ast.Visitor {
	if anchor, isAnchor := node.(*ast.AnchorNode); isAnchor && anchor.Name != nil {
		collector[anchor.Name.GetToken().Value] = anchor.Value
	}
	return collector
}

// collectAnchors returns the anchored values by name, for the aliases to refer to.
func collectAnchors(root ast.Node) map[string]ast.Node {
	collector := anchorCollector{}
	ast.Walk(collector, root)
	return collector
}

// resolve returns the value behind an anchor or an alias.
func (reader *decoder) resolve(node ast.Node) ast.Node {
	if alias, isAlias := node.(*ast.AliasNode); isAlias {
		if target, found := reader.anchors[alias.Value.GetToken().Value]; found {
			node = target
		}
	}
	if anchor, isAnchor := node.(*ast.AnchorNode); isAnchor {
		return anchor.Value
	}
	return node
}

// fail describes what is wrong at a node.
func (reader *decoder) fail(sentinel error, node ast.Node, format string, args ...any) error {
	position := node.GetToken().Position
	return fmt.Errorf("%w: %s:%d:%d: %s%s",
		sentinel, FILE_NAME, position.Line, position.Column, reader.subject, fmt.Sprintf(format, args...))
}

// invalid describes a break of the structure at a node.
func (reader *decoder) invalid(node ast.Node, format string, args ...any) error {
	return reader.fail(ErrInvalidProjectFile, node, format, args...)
}

// entries reads a mapping without judging its keys. what names it in a complaint.
func (reader *decoder) entries(node ast.Node, what string) (mapping, error) {
	node = reader.resolve(node)
	mapped, isMapping := node.(ast.MapNode)
	if !isMapping {
		return mapping{}, reader.invalid(node, "%s must be a mapping", what)
	}

	parsed := mapping{node: node}
	iterator := mapped.MapRange()
	for iterator.Next() {
		parsed.entries = append(parsed.entries, entry{
			key:     iterator.Key().GetToken().Value,
			keyNode: iterator.Key(),
			value:   iterator.Value(),
		})
	}
	// A mapping's own token is its first colon, so the first key places it better.
	if len(parsed.entries) > 0 {
		parsed.node = parsed.entries[0].keyNode
	}
	return parsed, nil
}

// rejectUnknownKeys fails on the first key that is not allowed.
func (reader *decoder) rejectUnknownKeys(parsed mapping, allowed ...string) error {
	for _, candidate := range parsed.entries {
		if !slices.Contains(allowed, candidate.key) {
			return reader.invalid(candidate.keyNode, "unknown key %q", candidate.key)
		}
	}
	return nil
}

// knownEntries reads a mapping that may only have the allowed keys.
func (reader *decoder) knownEntries(node ast.Node, what string, allowed ...string) (mapping, error) {
	parsed, err := reader.entries(node, what)
	if err != nil {
		return mapping{}, err
	}
	return parsed, reader.rejectUnknownKeys(parsed, allowed...)
}

// required returns the value of a key that must be there.
func (reader *decoder) required(parsed mapping, key string) (ast.Node, error) {
	value, found := parsed.find(key)
	if !found {
		return nil, reader.invalid(parsed.node, "missing key %q", key)
	}
	return value, nil
}

// sequence returns the items of a list that must not be empty.
func (reader *decoder) sequence(node ast.Node, what string) ([]ast.Node, error) {
	node = reader.resolve(node)
	list, isList := node.(*ast.SequenceNode)
	if !isList {
		return nil, reader.invalid(node, "%s must be a list", what)
	}
	if len(list.Values) == 0 {
		return nil, reader.invalid(node, "%s must not be empty", what)
	}
	return list.Values, nil
}

// text returns the value of a string node.
func (reader *decoder) text(node ast.Node) (string, bool) {
	switch scalar := reader.resolve(node).(type) {
	case *ast.StringNode:
		return scalar.Value, true
	case *ast.LiteralNode:
		return scalar.Value.Value, true
	default:
		return "", false
	}
}

// requiredText returns the value of a key that must hold a non-empty string.
func (reader *decoder) requiredText(parsed mapping, key string) (string, ast.Node, error) {
	node, err := reader.required(parsed, key)
	if err != nil {
		return "", nil, err
	}
	value, isText := reader.text(node)
	if !isText || value == "" {
		return "", nil, reader.invalid(node, "%q must be a non-empty string", key)
	}
	return value, node, nil
}

// file reads the root of the document. The version comes first, since a file of another
// version may well have keys this one does not know.
func (reader *decoder) file(root ast.Node) (*File, error) {
	parsed, err := reader.entries(root, "the file")
	if err != nil {
		return nil, err
	}
	if err := reader.checkVersion(parsed); err != nil {
		return nil, err
	}
	if err := reader.rejectUnknownKeys(parsed, versionKey, buildsKey); err != nil {
		return nil, err
	}

	node, err := reader.required(parsed, buildsKey)
	if err != nil {
		return nil, err
	}
	builds, err := reader.builds(node)
	if err != nil {
		return nil, err
	}
	return &File{Version: SUPPORTED_VERSION, Builds: builds}, nil
}

// checkVersion requires the version to be the supported number.
func (reader *decoder) checkVersion(parsed mapping) error {
	node, found := parsed.find(versionKey)
	if !found {
		return reader.fail(ErrUnsupportedProjectVersion, parsed.node,
			"missing key %q, expected %d", versionKey, SUPPORTED_VERSION)
	}
	if !isSupportedVersion(reader.resolve(node)) {
		return reader.fail(ErrUnsupportedProjectVersion, node,
			"%q must be %d", versionKey, SUPPORTED_VERSION)
	}
	return nil
}

// isSupportedVersion compares numbers by value, as JSON Schema does.
func isSupportedVersion(node ast.Node) bool {
	switch number := node.(type) {
	case *ast.IntegerNode:
		return fmt.Sprint(number.Value) == strconv.Itoa(SUPPORTED_VERSION)
	case *ast.FloatNode:
		return number.Value == SUPPORTED_VERSION
	default:
		return false
	}
}

// builds reads the list of builds and requires their names to differ.
func (reader *decoder) builds(node ast.Node) ([]Build, error) {
	items, err := reader.sequence(node, buildsKey)
	if err != nil {
		return nil, err
	}

	var builds []Build
	names := map[string]bool{}
	for index, item := range items {
		reader.subject = reader.buildSubject(item, index)
		build, err := reader.build(item)
		if err != nil {
			return nil, err
		}
		if build.Name != "" && names[build.Name] {
			return nil, reader.invalid(item, "the name is already used by another build")
		}
		names[build.Name] = true
		builds = append(builds, build)
	}
	return builds, nil
}

// buildSubject names a build by its name, or else by its position in the list.
func (reader *decoder) buildSubject(node ast.Node, index int) string {
	subject := fmt.Sprintf("%s[%d]", buildsKey, index)

	parsed, err := reader.entries(node, subject)
	if err == nil {
		if value, found := parsed.find(nameKey); found {
			if name, isText := reader.text(value); isText && name != "" {
				subject = "build " + name
			}
		}
	}
	return subject + ": "
}

// build reads one build.
func (reader *decoder) build(node ast.Node) (Build, error) {
	parsed, err := reader.knownEntries(node, "a build", nameKey, roleKey, dirKey, outKey, pluginsKey)
	if err != nil {
		return Build{}, err
	}

	var build Build
	if build.Name, err = reader.buildName(parsed); err != nil {
		return Build{}, err
	}
	if build.Role, err = reader.role(parsed); err != nil {
		return Build{}, err
	}
	if build.Dir, _, err = reader.requiredText(parsed, dirKey); err != nil {
		return Build{}, err
	}
	if build.Out, _, err = reader.requiredText(parsed, outKey); err != nil {
		return Build{}, err
	}
	if build.Plugins, err = reader.plugins(parsed, build.Role); err != nil {
		return Build{}, err
	}
	return build, nil
}

// buildName reads the optional name. The role words are reserved, since on the command line
// they select the other form of build.
func (reader *decoder) buildName(parsed mapping) (string, error) {
	node, found := parsed.find(nameKey)
	if !found {
		return "", nil
	}
	name, isText := reader.text(node)
	switch {
	case !isText || !namePattern.MatchString(name):
		return "", reader.invalid(node, "%q must match %s", nameKey, namePattern)
	case name == clientRole || name == serverRole:
		return "", reader.invalid(node, "%q cannot be %q", nameKey, name)
	}
	return name, nil
}

// role reads the role.
func (reader *decoder) role(parsed mapping) (string, error) {
	role, node, err := reader.requiredText(parsed, roleKey)
	if err != nil {
		return "", err
	}
	if role != clientRole && role != serverRole {
		return "", reader.invalid(node, "%q must be %q or %q", roleKey, clientRole, serverRole)
	}
	return role, nil
}

// plugins reads the plugins of a build and requires their ids to differ.
func (reader *decoder) plugins(build mapping, role string) ([]Plugin, error) {
	node, err := reader.required(build, pluginsKey)
	if err != nil {
		return nil, err
	}
	items, err := reader.sequence(node, pluginsKey)
	if err != nil {
		return nil, err
	}
	if role == serverRole && len(items) > 1 {
		return nil, reader.invalid(items[1], "a server build has one plugin")
	}

	var plugins []Plugin
	ids := map[string]bool{}
	for _, item := range items {
		plugin, err := reader.plugin(item)
		if err != nil {
			return nil, err
		}
		if ids[plugin.ID] {
			return nil, reader.invalid(item, "plugin %q is listed twice", plugin.ID)
		}
		ids[plugin.ID] = true
		plugins = append(plugins, plugin)
	}
	return plugins, nil
}

// plugin reads one plugin.
func (reader *decoder) plugin(node ast.Node) (Plugin, error) {
	parsed, err := reader.knownEntries(node, "a plugin", idKey, optionsKey)
	if err != nil {
		return Plugin{}, err
	}
	id, idNode, err := reader.requiredText(parsed, idKey)
	if err != nil {
		return Plugin{}, err
	}
	if !namePattern.MatchString(id) {
		return Plugin{}, reader.invalid(idNode, "%q must match %s", idKey, namePattern)
	}

	plugin := Plugin{ID: id}
	if options, found := parsed.find(optionsKey); found {
		if plugin.Options, err = reader.options(options); err != nil {
			return Plugin{}, err
		}
	}
	return plugin, nil
}

// options reads the options of a plugin, keeping the order of the file.
func (reader *decoder) options(node ast.Node) ([]Option, error) {
	parsed, err := reader.entries(node, optionsKey)
	if err != nil {
		return nil, err
	}

	var options []Option
	for _, candidate := range parsed.entries {
		if !optionKeyPattern.MatchString(candidate.key) {
			return nil, reader.invalid(candidate.keyNode, "option %q must match %s", candidate.key, optionKeyPattern)
		}
		value, err := reader.optionValue(candidate)
		if err != nil {
			return nil, err
		}
		options = append(options, Option{Key: candidate.key, Value: value})
	}
	return options, nil
}

// optionValue returns a string or boolean value as text. Numbers and null are rejected,
// because their text is not certain to be what was written.
func (reader *decoder) optionValue(option entry) (string, error) {
	node := reader.resolve(option.value)
	if boolean, isBool := node.(*ast.BoolNode); isBool {
		return strconv.FormatBool(boolean.Value), nil
	}
	if value, isText := reader.text(node); isText {
		return value, nil
	}
	return "", reader.invalid(node, "option %q must be a string or a boolean; quote a number", option.key)
}
