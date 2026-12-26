# restc inspect

`restc inspect <subject> [filters] [flags]` answers questions about a schema from its checked
model. The schema must pass the check; otherwise `inspect` reports the same diagnostics and exit
status as `restc check`.

```sh
restc inspect endpoints --dir api/v1/greeter --access public
restc inspect routes --tree --dir api/v1/greeter
restc inspect endpoints --name Messages.Archive --dir api/v1/greeter
```

## Flags

| Flag                  | Meaning                                                             |
| --------------------- | ------------------------------------------------------------------- |
| `--dir <path>`        | The schema directory.                                               |
| `--format text\|json` | Output format, `text` by default.                                   |
| `--name <name>`       | Show one item in detail. An endpoint is `Resource.Endpoint`.        |
| `--docs`              | Include doc comments in a detail view.                              |
| `--wide`              | Also show lists, URIs and other long values.                        |
| `--no-trunc`          | Do not cut cells longer than 48 characters.                         |
| `-q`, `--quiet`       | Print names only, one per line. It takes precedence over `--format`. |

Without `--dir`, `inspect` reads the `dir` of the builds in `restc.yaml`, which must all name the
same one, or else the current directory.

Filters combine with AND and apply to the effective values of an endpoint. A filter value the
schema does not know is a usage error, as is `--name` together with a filter. An empty result
still has its header row, or is `[]` in JSON.

`--docs` and `--wide` change nothing in JSON, which already has everything. JSON is never cut.

## Subjects

A table shows only short values that can be acted on at once. Lists, URIs, free text and
parameter signatures are in the detail view and in `--wide`.

The JSON keys of a list are in column order, and include the wide columns. A detail view is
one object.

### service

The service and how much it declares. It is a single record.

Keys: `name`, `title`, `version`, `restc`, `host`, `base`, `error_base_uri`, `counts`
(`resources`, `endpoints`, `security`, `errors`, `middleware`, `messages`, `unions`, `enums`,
`validators`), `doc`.

### resources

`ACCESS` and `MIDDLEWARE` (wide) show `mixed` when the endpoints of a resource differ, and so
do the schemes in the detail view and in JSON.

- List keys: `name`, `base`, `endpoints`, `access`, `schemes` (not a column), `middleware`
  (wide), `tags` (wide).
- Detail adds: `routes` (`path`, `resource`, `method`, `endpoint`), `doc`.

### endpoints

| Filter                        | Keeps endpoints that                            |
| ----------------------------- | ----------------------------------------------- |
| `--access public\|protected`  | have this access                                |
| `--method <method>`           | use this HTTP method                            |
| `--path <prefix>`             | are under this path, compared by whole segments |
| `--resource <name>`           | belong to this resource                         |
| `--scheme <name>`             | accept this security scheme                     |
| `--requires <scope>`          | require this scope                              |
| `--using <middleware>`        | run this middleware                             |
| `--yields <error>`            | can return this error                           |
| `--tag <tag>`                 | have this tag                                   |
| `--action`                    | are actions                                     |
| `--deprecated`                | are deprecated                                  |
| `--stream`                    | stream their response                           |

- List keys: `method`, `path`, `endpoint`, `access`, `schemes` (not a column), `request`,
  `response`, `notes`, and in the wide view `scopes`, `middleware`, `errors`, `tags`.
- Detail keys: `endpoint`, `method`, `path`, `resource`, `tags`, `deprecated`, `sunset`,
  `replacement`, `security` (`access`, `schemes`, `scopes`), `middleware` (`name`, `params`),
  `request` and `response` (`type`, `stream`, and `fields` or `members`), `errors` (`name`,
  `status`, `type`), `doc`.
- A field has `name`, `type`, `required`, `via`, `wire_name`, `default`, `validations`, `doc`.
  A union member has `name`, `type`, `terminal`, `is_error`, `doc`.

### routes --tree

The URL namespace as a tree. The resource is named at its base, and each endpoint is a leaf.

JSON is a flat list with `path`, `resource`, `method`, `endpoint`.

### security

- List keys: `name`, `type`, `location` (wide), `scopes` (count), `format_realm` (wide),
  `used_by`.
- Detail keys: `name`, `type`, `in`, `wire_name`, `format`, `realm`, `scopes` (`scope`,
  `required_by`), `endpoints`, `doc`.

### scopes

Every scope that a scheme declares or an endpoint requires.

List and detail keys: `scope`, `declared_by`, `required_by` (count), `endpoints` (wide).

### middleware

`SITES` counts the endpoints a middleware runs on. `--sites` lists them instead, with the
parameters each one gets.

- List keys: `name`, `params` (wide), `sites`.
- `--sites` keys: `middleware`, `target`, `config`.
- Detail keys: `name`, `params` (`name`, `type`, `default`, `doc`), `sites`, `doc`.

### errors

The declared errors, and the built-in ones that are yielded. `SOURCE` is `custom`, `builtin`
or `override`, and `--custom`, `--builtin` and `--overridden` each keep one of them.

- List keys: `name`, `status`, `type`, `uri` (wide), `title` (wide), `source`, `used_by`.
- Detail adds: `endpoints`, `doc`.

### messages

`USED AS` is how the message is named: `request`, `response`, `field` or `member`. A list or
map of it counts.

| Filter                           | Keeps messages that                        |
| -------------------------------- | ------------------------------------------ |
| `--requests`                     | are a request                              |
| `--responses`                    | are a response                             |
| `--via <location>`               | have a field in this location              |
| `--used-by <Resource.Endpoint>`  | the request or response of it leads to     |
| `--unused`                       | no endpoint leads to                       |

An endpoint leads to a declaration through fields, list elements, map values and union
members.

- List keys: `name`, `fields` (count), `used_as`, `via` (wide), `used_by`.
- Detail keys: `name`, `used_as`, `endpoints`, `fields`, `doc`.

### unions

`STREAM` says whether an endpoint streams the union, and `--streamable` keeps those. It also
takes `--used-by` and `--unused`.

- List keys: `name`, `members`, `stream`, `terminal`, `used_by`.
- Detail keys: `name`, `stream`, `endpoints`, `members`, `doc`.

### enums

It takes `--used-by` and `--unused`.

- List keys: `name`, `members` (count), `used_by`, `values` (wide).
- Detail keys: `name`, `values` (`name`, `doc`), `endpoints`, `doc`.

### validators

The custom validations, and the built-in ones that some field uses. The model says only the
name of a built-in one, so it has no `applies_to` and its message is its name. `--custom` and
`--builtin` keep one kind.

- List keys: `name`, `kind`, `applies_to`, `message` (wide), `used_by`.
- Detail adds: `argument`, `fields` (`Message.field`), `endpoints`, `doc`.

In every list, `used_by` counts endpoints.
