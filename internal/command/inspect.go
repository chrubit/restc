// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"

	"github.com/chrubit/restc/internal/inspector"
	"github.com/chrubit/restc/internal/render"
)

// inspectName is the name of the inspect command.
const inspectName = "inspect"

// inspectUsage is the help text of the inspect command.
const inspectUsage = `Usage: restc inspect <subject> [filters] [flags]

Answer questions about a schema from its checked model.

Subjects and their filters:
  service      the service record and how much it declares
  resources    resources and the namespace each one owns
  endpoints    every endpoint with its route, security, request and response
      --access public|protected
      --method get|post|put|patch|delete|query
      --path <segment prefix>
      --resource <name>
      --scheme <name>
      --requires <scope>
      --using <middleware>
      --yields <error>
      --tag <tag>
      --action, --deprecated, --stream
  routes --tree
               the URL namespace as a tree
  security     security schemes
  scopes       scopes, who declares them and who requires them
  middleware   middleware declarations
      --sites            list where each one applies
  errors       custom, built-in and overridden errors
      --builtin, --custom, --overridden
  messages     messages
      --requests, --responses
      --via header|cookie|query|path|body|form|multipart
      --used-by <Resource.Endpoint>, --unused
  unions       unions
      --streamable, --used-by <Resource.Endpoint>, --unused
  enums        enums
      --used-by <Resource.Endpoint>, --unused
  validators   validations in use: built-in validations referenced by a field,
               and declared custom validations
      --builtin, --custom

Flags:
  --dir <path>          directory of the .rsl files (default: from restc.yaml, else ".")
  --format text|json    output format (default "text")
  --name <name>         show one item in detail; an endpoint is Resource.Endpoint
  --docs                include doc comments in detail views
  --wide                also show lists, URIs and other long values
  --no-trunc            do not truncate cells
  -q, --quiet           print names only

See docs/inspect.md for the columns and the JSON keys.
`

// inspectCommand describes "restc inspect".
func inspectCommand() command {
	return command{name: inspectName, summary: "explore a checked schema", usage: inspectUsage, run: runInspect}
}

// runInspect checks a schema and shows what was asked about it.
func runInspect(env environment, args []string) error {
	arguments, err := parseInspectArguments(args)
	if err != nil {
		return err
	}
	directory, err := inspectDirectory(arguments)
	if err != nil {
		return usageFailure(err)
	}
	schema, err := checkDirectory(env.ctx, directory)
	if err != nil {
		return schemaReadFailure(err)
	}
	if schema.problems.fail(false) {
		return reportRejected(env, schema.problems, arguments.format)
	}
	schema.problems.print(env.stderr, false)

	index := inspector.New(schema.model)
	if err := checkFilterValues(index, arguments.filters); err != nil {
		return usageFailure(err)
	}
	switch {
	case arguments.name != "":
		return showItem(env, index, arguments)
	case arguments.subject.Record != nil:
		return showDetail(env, arguments.subject.Record(index), arguments)
	}
	return showList(env, index, arguments)
}

// reportRejected reports the problems of a schema exactly as check does.
func reportRejected(env environment, found problems, format outputFormat) error {
	if format == jsonFormat {
		return writeCheckReport(env.stdout, found, false)
	}
	return printCheckResult(env, found, false)
}

// showItem shows the detail view of the named item.
func showItem(env environment, index *inspector.Index, arguments inspectArguments) error {
	names := arguments.subject.Names(index)
	if err := checkChoice(ErrUnknownItem, nameFlag, arguments.name, names); err != nil {
		return usageFailure(err)
	}
	return showDetail(env, arguments.subject.Find(index, arguments.name), arguments)
}

// showDetail shows one item in the chosen form.
func showDetail(env environment, detail inspector.Detail, arguments inspectArguments) error {
	switch {
	case arguments.quiet:
		return render.Names(env.stdout, []string{detail.ID()})
	case arguments.format == jsonFormat:
		return writeJSON(env.stdout, detail)
	default:
		return render.Detail(env.stdout, detail, arguments.render)
	}
}

// showList shows the rows of a subject, or its tree.
func showList(env environment, index *inspector.Index, arguments inspectArguments) error {
	filter := arguments.filter()
	list := arguments.subject.List(index, filter)
	switch {
	case arguments.quiet:
		names := make([]string, len(list.Rows))
		for position, row := range list.Rows {
			names[position] = row.ID()
		}
		return render.Names(env.stdout, names)
	case arguments.format == jsonFormat:
		return writeJSON(env.stdout, list.Rows)
	case filter.Tree:
		return render.Tree(env.stdout, arguments.subject.Tree(index))
	default:
		if err := render.List(env.stdout, list, arguments.render); err != nil {
			return fmt.Errorf("writing the list: %w", err)
		}
		return nil
	}
}
