// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"
	"strconv"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
	"github.com/chrubit/restc/internal/validation"
	"github.com/chrubit/restc/model"
)

// verbWordSeparator joins the words of an action verb.
const verbWordSeparator = "_"

// VERB_SEPARATOR precedes the verb of an action in its route.
const VERB_SEPARATOR = ":"

// buildModel assembles the model from what the checks worked out. Only call it on a program
// without errors, since it assumes every reference is there.
func (c *Checker) buildModel() *model.Model {
	service := c.program.service()
	return &model.Model{
		ModelVersion: model.VERSION,
		Restc:        textProperty(service.Properties, RESTC_KEY),
		Service:      c.buildService(service),
		Security:     c.buildSecuritySchemes(),
		Errors:       c.buildErrors(),
		Enums:        c.buildEnums(),
		Messages:     c.buildMessages(),
		Unions:       c.buildUnions(),
		Middlewares:  c.buildMiddlewares(),
		Validations:  c.buildValidationDefs(),
		Resources:    c.buildResources(),
	}
}

// modelPosition converts a source position to its JSON form.
func (c *Checker) modelPosition(pos token.Pos) model.Position {
	position := c.positionOf(pos)
	return model.Position{File: position.File, Line: position.Line, Column: position.Column}
}

// textProperty returns the text of a property, or "" when the key is absent.
func textProperty(properties []ast.Property, key string) string {
	property := findProperty(properties, key)
	if property == nil {
		return ""
	}
	return stringValue(property.Value)
}

// listProperty returns the items of a list property, or nil when the key is absent.
func listProperty(properties []ast.Property, key string) []string {
	property := findProperty(properties, key)
	if property == nil {
		return nil
	}
	return valueTexts(property.Value.Items)
}

// valueTexts returns the text of each value.
func valueTexts(values []ast.Value) []string {
	texts := make([]string, len(values))
	for index, value := range values {
		texts[index] = stringValue(value)
	}
	return texts
}

// buildService fills in the service, with its default base and error base URI.
func (c *Checker) buildService(service *ast.Service) model.Service {
	properties := service.Properties
	base := textProperty(properties, BASE_KEY)
	if base == "" {
		base = pathSeparator
	}

	errorBaseURI := textProperty(properties, ERROR_BASE_URI_KEY)
	if errorBaseURI == "" {
		errorBaseURI = defaultErrorBaseURI(service.Name)
	}

	built := model.Service{
		Name:    service.Name,
		Title:   textProperty(properties, TITLE_KEY),
		Version: textProperty(properties, VERSION_KEY),
		Host:    textProperty(properties, HOST_KEY),
		Base:    base,
		Terms:   textProperty(properties, TERMS_KEY),
		Doc:     service.Doc,
		Pos:     c.modelPosition(service.Pos),

		ErrorBaseURI: errorBaseURI,
	}
	if email := textProperty(properties, CONTACT_EMAIL_KEY); email != "" {
		built.Contact = &model.Contact{Email: email}
	}
	if name := textProperty(properties, LICENSE_NAME_KEY); name != "" {
		built.License = &model.License{Name: name, URL: textProperty(properties, LICENSE_URL_KEY)}
	}
	if title := textProperty(properties, EXTERNAL_DOCS_TITLE_KEY); title != "" {
		built.ExternalDocs = &model.ExternalDocs{Title: title, URL: textProperty(properties, EXTERNAL_DOCS_URL_KEY)}
	}
	return built
}

// buildSecuritySchemes lists the security blocks.
func (c *Checker) buildSecuritySchemes() []model.SecurityScheme {
	var schemes []model.SecurityScheme
	for _, security := range c.program.securities {
		properties := security.Properties
		schemes = append(schemes, model.SecurityScheme{
			Name:     security.Name,
			Type:     textProperty(properties, TYPE_KEY),
			WireName: textProperty(properties, NAME_KEY),
			In:       textProperty(properties, IN_KEY),
			Format:   textProperty(properties, FORMAT_KEY),
			Scopes:   listProperty(properties, SCOPES_KEY),
			Realm:    textProperty(properties, REALM_KEY),
			Doc:      security.Doc,
			Pos:      c.modelPosition(security.Pos),
		})
	}
	return schemes
}

// buildErrors lists the declared errors and the built-ins that some block yields.
func (c *Checker) buildErrors() []model.Error {
	var built []model.Error
	for _, builtin := range builtinErrors {
		if c.isYielded(builtin.name) && c.symbols.find(builtin.name).isUntouchedBuiltin() {
			built = append(built, c.buildError(builtin.name))
		}
	}
	for _, declared := range c.program.errors {
		built = append(built, c.buildError(declared.Name))
	}
	return built
}

// isYielded reports whether any block yields the error.
func (c *Checker) isYielded(errorName string) bool {
	for _, yielded := range c.program.links.yields {
		if yielded.name == errorName {
			return true
		}
	}
	return false
}

// buildError applies a declaration, when there is one, over the built-in values.
func (c *Checker) buildError(name string) model.Error {
	built := model.Error{Name: name}
	if builtin, found := findBuiltinError(name); found {
		built.Status, built.Type, built.Title = builtin.status, builtin.typeToken(), builtin.title
		built.Builtin = true
	}

	declared, found := c.symbols.find(name).declaration.(*ast.Error)
	if !found {
		return built
	}
	if status, err := strconv.Atoi(textProperty(declared.Properties, STATUS_KEY)); err == nil {
		built.Status = status
	}
	overrideText(&built.Type, declared.Properties, TYPE_KEY)
	overrideText(&built.Title, declared.Properties, TITLE_KEY)
	built.Doc = declared.Doc
	position := c.modelPosition(declared.Pos)
	built.Pos = &position
	return built
}

// overrideText replaces target only when the property is set.
func overrideText(target *string, properties []ast.Property, key string) {
	if text := textProperty(properties, key); text != "" {
		*target = text
	}
}

// buildEnums lists the enums.
func (c *Checker) buildEnums() []model.Enum {
	var enums []model.Enum
	for _, enum := range c.program.enums {
		var members []model.EnumMember
		for _, member := range enum.Members {
			members = append(members, model.EnumMember{
				Name: member.Name,
				Doc:  member.Doc,
				Pos:  c.modelPosition(member.Pos),
			})
		}
		enums = append(enums, model.Enum{Name: enum.Name, Members: members, Doc: enum.Doc, Pos: c.modelPosition(enum.Pos)})
	}
	return enums
}

// buildType converts a type to its JSON form.
func buildType(resolved *resolvedType) model.TypeRef {
	built := model.TypeRef{Kind: string(resolved.kind), Name: resolved.name, Key: resolved.key}
	if resolved.elem != nil {
		elem := buildType(resolved.elem)
		built.Elem = &elem
	}
	return built
}

// buildMessages lists the messages.
func (c *Checker) buildMessages() []model.Message {
	var messages []model.Message
	for _, message := range c.program.messages {
		messages = append(messages, model.Message{
			Name:   message.Name,
			Fields: c.buildFields(message),
			Doc:    message.Doc,
			Pos:    c.modelPosition(message.Pos),
		})
	}
	return messages
}

// buildUnions lists the unions.
func (c *Checker) buildUnions() []model.Union {
	var unions []model.Union
	for _, union := range c.program.unions {
		unions = append(unions, model.Union{
			Name:    union.Name,
			Members: c.buildFields(union),
			Doc:     union.Doc,
			Pos:     c.modelPosition(union.Pos),
		})
	}
	return unions
}

// buildFields converts the fields of a message or union.
func (c *Checker) buildFields(declaration *ast.Message) []model.Field {
	var fields []model.Field
	for index := range declaration.Fields {
		fields = append(fields, c.buildField(&declaration.Fields[index]))
	}
	return fields
}

// buildField converts one field with its checked values.
func (c *Checker) buildField(field *ast.Field) model.Field {
	return model.Field{
		Name:        field.Name,
		Type:        buildType(c.program.links.fieldTypes[field]),
		Required:    field.Required,
		Via:         c.program.values.via[field],
		WireName:    textProperty(field.Properties, NAME_KEY),
		Separator:   textProperty(field.Properties, SEPARATOR_KEY),
		Cookie:      buildCookie(field),
		Terminal:    hasTrueFlag(field, TERMINAL_KEY),
		IsError:     hasTrueFlag(field, IS_ERROR_KEY),
		Default:     c.program.values.defaults[field],
		Example:     c.program.values.examples[field],
		Validations: c.buildValidations(field),
		Doc:         field.Doc,
		Pos:         c.modelPosition(field.Pos),
	}
}

// hasTrueFlag reports a flag of the field written as true.
func hasTrueFlag(field *ast.Field, key string) bool {
	flag := findProperty(field.Properties, key)
	return flag != nil && isTrue(*flag)
}

// buildCookie returns nil for a field without cookie attributes.
func buildCookie(field *ast.Field) *model.CookieAttributes {
	httpOnly := findProperty(field.Properties, HTTP_ONLY_KEY)
	if httpOnly == nil {
		return nil
	}
	maxAge, _ := strconv.ParseInt(textProperty(field.Properties, MAX_AGE_KEY), 10, 64)
	return &model.CookieAttributes{
		HTTPOnly: isTrue(*httpOnly),
		Secure:   isTrue(*findProperty(field.Properties, SECURE_KEY)),
		SameSite: textProperty(field.Properties, SAME_SITE_KEY),
		Path:     textProperty(field.Properties, PATH_KEY),
		MaxAge:   maxAge,
	}
}

// buildValidations converts the validations of a field.
func (c *Checker) buildValidations(field *ast.Field) []model.Validation {
	var built []model.Validation
	properties := validationProperties(field)
	for index, rule := range c.program.values.validations[field] {
		built = append(built, model.Validation{
			Name:   rule.Name,
			Level:  string(rule.Level),
			Value:  rule.Value,
			Custom: rule.Custom,
			Doc:    properties[index].Doc,

			Message: c.validationMessage(rule),
		})
	}
	return built
}

// validationMessage returns the declared message of a custom validation, and the name of a
// built-in one.
func (c *Checker) validationMessage(rule validation.Validation) string {
	if !rule.Custom {
		return rule.Name
	}
	definition, _ := c.validations.Find(rule.Name, validation.ALL_TARGET)
	return definition.Message
}

// validationProperties returns the properties behind the validations of a field, in the same
// order. That pairing holds only without errors, when every such property gave a validation.
func validationProperties(field *ast.Field) []ast.Property {
	return slices.DeleteFunc(slices.Clone(firstProperties(field.Properties)), isCheckerFieldKey)
}

// isCheckerFieldKey reports a field setting that is not a validation.
func isCheckerFieldKey(property ast.Property) bool {
	return slices.Contains(checkerFieldKeys, property.Key)
}

// buildMiddlewares lists the middleware declarations.
func (c *Checker) buildMiddlewares() []model.Middleware {
	var middlewares []model.Middleware
	for _, middleware := range c.program.middlewares {
		var params []model.Param
		for index := range middleware.Fields {
			field := &middleware.Fields[index]
			params = append(params, model.Param{
				Name:    field.Name,
				Type:    buildType(c.program.links.fieldTypes[field]),
				Default: c.program.values.defaults[field],
				Doc:     field.Doc,
				Pos:     c.modelPosition(field.Pos),
			})
		}
		middlewares = append(middlewares, model.Middleware{
			Name:   middleware.Name,
			Params: params,
			Doc:    middleware.Doc,
			Pos:    c.modelPosition(middleware.Pos),
		})
	}
	return middlewares
}

// buildValidationDefs lists the custom validations in declared order.
func (c *Checker) buildValidationDefs() []model.ValidationDef {
	var definitions []model.ValidationDef
	for _, block := range c.program.validations {
		for index := range block.Fields {
			field := &block.Fields[index]
			definitions = append(definitions, model.ValidationDef{
				Name:      field.Name,
				Type:      buildType(c.program.links.fieldTypes[field]),
				AppliesTo: listProperty(field.Properties, APPLIES_TO_KEY),
				Message:   textProperty(field.Properties, MESSAGE_KEY),
				Doc:       field.Doc,
				Pos:       c.modelPosition(field.Pos),
			})
		}
	}
	return definitions
}

// buildResources lists the resources with their endpoints.
func (c *Checker) buildResources() []model.Resource {
	var resources []model.Resource
	for _, resource := range c.program.resources {
		path, _ := c.fullPath(resource)
		var endpoints []model.Endpoint
		for index := range resource.Endpoints {
			endpoints = append(endpoints, c.buildEndpoint(endpointRef{resource, &resource.Endpoints[index]}))
		}
		resources = append(resources, model.Resource{
			Name:      resource.Name,
			Path:      pathText(path),
			Endpoints: endpoints,
			Doc:       resource.Doc,
			Pos:       c.modelPosition(resource.Pos),
		})
	}
	return resources
}

// buildEndpoint converts an endpoint with everything it inherits.
func (c *Checker) buildEndpoint(ref endpointRef) model.Endpoint {
	endpoint := ref.endpoint
	path, _ := c.endpointFullPath(ref)
	built := model.Endpoint{
		Name:        endpoint.Name,
		Method:      endpoint.Method,
		Action:      endpoint.Action,
		Path:        pathText(path),
		Route:       pathText(path),
		Security:    c.buildAccess(ref),
		Errors:      c.buildErrorUses(ref),
		Middlewares: c.buildMiddlewareUses(ref),
		Tags:        listProperty(endpoint.Properties, TAGS_KEY),
		Deprecated:  textProperty(endpoint.Properties, DEPRECATED_KEY),
		Sunset:      textProperty(endpoint.Properties, SUNSET_KEY),
		Replacement: c.buildReplacement(endpoint),
		Doc:         endpoint.Doc,
		Pos:         c.modelPosition(endpoint.Pos),
	}
	if endpoint.Action {
		built.Verb = strings.Join(splitWords(endpoint.Name), verbWordSeparator)
		built.Route += VERB_SEPARATOR + built.Verb
	}
	c.addRequest(&built, endpoint, path)
	built.Response = c.buildResponse(endpoint)
	return built
}

// addRequest sets the request, and for a message also its parts and path parameters.
func (c *Checker) addRequest(built *model.Endpoint, endpoint *ast.Endpoint, path []pathElement) {
	request := c.program.links.requestTypes[endpoint]
	if request == nil {
		return
	}
	requestType := buildType(request)
	built.Request = &requestType
	if request.kind != MESSAGE_KIND {
		return
	}
	built.RequestParts = c.buildParts(request.declaration)
	built.Params = c.buildPathParams(request.declaration, path)
}

// buildPathParams describes the placeholders of the path in path order.
func (c *Checker) buildPathParams(message *ast.Message, path []pathElement) []model.PathParam {
	var params []model.PathParam
	for index, element := range path {
		if !element.isDynamic() {
			continue
		}
		params = append(params, model.PathParam{
			Name:   element.name,
			Type:   buildType(c.program.links.fieldTypes[findField(message, element.name)]),
			Level:  index + 1,
			Prefix: element.prefix,
			Suffix: element.suffix,
		})
	}
	return params
}

// buildParts groups field names by location.
func (c *Checker) buildParts(message *ast.Message) *model.Parts {
	parts := &model.Parts{}
	for index := range message.Fields {
		field := &message.Fields[index]
		list := partFor(parts, c.program.values.via[field])
		*list = append(*list, field.Name)
	}
	return parts
}

// partFor returns the list of a location. Anything unlisted is body.
func partFor(parts *model.Parts, via string) *[]string {
	switch via {
	case PATH_VIA:
		return &parts.Path
	case QUERY_VIA:
		return &parts.Query
	case HEADER_VIA:
		return &parts.Header
	case COOKIE_VIA:
		return &parts.Cookie
	case FORM_VIA:
		return &parts.Form
	case MULTIPART_VIA:
		return &parts.Multipart
	default:
		return &parts.Body
	}
}

// buildResponse returns nil when the endpoint returns nothing.
func (c *Checker) buildResponse(endpoint *ast.Endpoint) *model.Response {
	response := c.program.links.responseTypes[endpoint]
	if response == nil {
		return nil
	}
	built := &model.Response{Type: buildType(response), Stream: endpoint.Stream}
	if response.kind == MESSAGE_KIND {
		built.Parts = c.buildParts(response.declaration)
	}
	return built
}

// buildAccess converts the effective security of an endpoint.
func (c *Checker) buildAccess(ref endpointRef) model.EffectiveAccess {
	security := c.effectiveSecurity(ref)
	built := model.EffectiveAccess{Access: security.access, Require: valueTexts(security.require)}
	for _, scheme := range security.schemes {
		built.Schemes = append(built.Schemes, scheme.Name)
	}
	return built
}

// buildErrorUses lists the errors of an endpoint.
func (c *Checker) buildErrorUses(ref endpointRef) []model.ErrorUse {
	var uses []model.ErrorUse
	for _, yield := range c.effectiveYields(ref) {
		declared := c.buildError(yield.Name)
		uses = append(uses, model.ErrorUse{
			Error:  yield.Name,
			Status: declared.Status,
			Type:   declared.Type,
			Title:  declared.Title,
			Doc:    yield.Doc,
		})
	}
	return uses
}

// buildMiddlewareUses lists the middleware of an endpoint, outermost first.
func (c *Checker) buildMiddlewareUses(ref endpointRef) []model.MiddlewareUse {
	var uses []model.MiddlewareUse
	for _, use := range c.effectiveUses(ref) {
		uses = append(uses, model.MiddlewareUse{Name: use.Name, Params: c.buildParamValues(use), Doc: use.Doc})
	}
	return uses
}

// buildParamValues lists params in declaration order, falling back to their defaults.
func (c *Checker) buildParamValues(use ast.Use) []model.ParamValue {
	var params []model.ParamValue
	middleware := c.program.links.uses[use.Pos]
	for index := range middleware.Fields {
		field := &middleware.Fields[index]
		value, given := c.program.values.useParams[use.Pos][field.Name]
		if !given {
			value = c.program.values.defaults[field]
		}
		params = append(params, model.ParamValue{Name: field.Name, Value: value, Doc: propertyDoc(use.Properties, field.Name)})
	}
	return params
}

// propertyDoc returns "" when the key is absent, as for a param filled by its default.
func propertyDoc(properties []ast.Property, key string) string {
	property := findProperty(properties, key)
	if property == nil {
		return ""
	}
	return property.Doc
}

// buildReplacement returns nil when the endpoint names no replacement.
func (c *Checker) buildReplacement(endpoint *ast.Endpoint) *model.EndpointRef {
	target, found := c.program.links.replacements[endpoint]
	if !found {
		return nil
	}
	return &model.EndpointRef{Resource: target.resource.Name, Endpoint: target.endpoint.Name}
}
