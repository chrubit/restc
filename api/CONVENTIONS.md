# API schema conventions

These are recommendations. The compiler does not enforce any of them: a schema that ignores
them is still valid. [v1/greeter](v1/greeter/) follows all of them and is the reference example.

## Layout

- One directory per API and version, `api/<version>/<api>`, without subdirectories. The API
  name is the service name in lowercase.
- One service per API, in `service.rsl`, with the `use` lines of the global middleware.
- The service `base` is the version (`/v1`). Leave `host` out: it comes from the environment.
- One resource per file, named after the resource in snake_case.
- A resource name mirrors its `base`:

  | Base        | Resource    |
  | ----------- | ----------- |
  | `/messages` | `Messages`  |
  | `/sessions` | `Sessions`  |

- `security.rsl`, `middlewares.rsl`, `validations.rsl` and `errors.rsl` hold what the whole
  service shares. `errors.rsl` also holds every override of a built-in error.
- A message, enum, union, error or middleware of one resource stays in that resource's file.
  A type used by a second resource moves to `types.rsl`.
- A resource file that grows too big can be split with the suffixes `_types`, `_errors` and
  `_middlewares`. Do not name a resource so that its file looks like one.

## Paths

- A relationship view reachable under a parent, such as the attachments of a message, may live
  in the parent's resource. A canonical resource with its own top-level path gets its own
  resource. Both may share one use case in the implementation.
- Keep paths shallow where possible.

## Order inside a resource file

1. Resource properties and security bindings.
2. `use` and `yields`.
3. Endpoints: List, Create, Get, Update, Replace, Delete, actions, then others.
4. The declarations of the resource, in the order of the endpoints.

## Names

- Endpoints are short and never repeat the resource: `List`, `Get`, `Create`, `Update`
  (patch), `Replace` (put), `Delete`, `Search` (query), and verbs for actions. Anything that
  creates something is `Create`.
- Requests and responses carry the verb and the entity: `CreateMessageRequest`,
  `ListMessagesResponse`. Each endpoint has its own request.
- Return the entity itself (`returns (Message)`, `returns (Language[])`, `returns ()`).
  Declare a response message only when metadata goes with the content, and put the content in
  a field named `data`.
- Page cursors are opaque strings.

## Security

- The service declares the default `schema` list and protected access.
- `access: public` goes on individual endpoints only.
- Scopes are named `resource.verb` and declared by the security blocks.
- A session cookie is `http_only`, `secure`, `same_site: lax` and has `path: "/"`.

## Errors and deprecation

- Prefer a built-in error. Declare a new error only when clients need its own `type`,
  prefixed by its domain (`message-archived`).
- Deprecate with `deprecated`, `sunset` and `replacement` together.

## Streams

- A streamed union marks each member that ends the stream with `terminal: true`, and each one
  that reports an error with `is_error: true`. It needs at least one terminal member.

## Validations

- Prefer the built-in ones. Document every custom validation, and use it.
- Every validation states its `message`, the sentence reported when it fails.
- Declare all custom validations centrally, in one `validations {}` block, in
  `validations.rsl`.

## Comments

- Every declaration, field and member has a doc comment directly above it.
- Write for the reader of the API: what it is, what it is for, units, limits and side effects.
- One line by default. Services, resources, endpoints and security schemes that need more get
  a short title, an empty `//` line and the description.
