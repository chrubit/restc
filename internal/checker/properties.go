// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"context"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// Limits and fixed values of block properties.
const (
	// SUPPORTED_RESTC_MAJOR and SUPPORTED_RESTC_MINOR are the latest language version a schema
	// may declare. Raise them when the compiler learns newer rules.
	SUPPORTED_RESTC_MAJOR = 1
	SUPPORTED_RESTC_MINOR = 0

	// PUBLIC_ACCESS opens an endpoint to callers who are not authenticated.
	PUBLIC_ACCESS = "public"

	// PROTECTED_ACCESS requires authentication, and applies when access is not written.
	PROTECTED_ACCESS = "protected"

	// maxPortNumber is the highest port a host can name.
	maxPortNumber = 65535
)

// The shapes of the restc and host values, and of a URN namespace.
var (
	restcVersionPattern = regexp.MustCompile(`^(\d+)\.(\d+)$`)
	hostPattern         = regexp.MustCompile(
		`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*(:(\d+))?$`)
	urnNamespacePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,30}[A-Za-z0-9]$`)
)

// accessValues are the accepted values of access.
var accessValues = []string{PUBLIC_ACCESS, PROTECTED_ACCESS}

// CheckProperties checks the settings inside every block and field. It needs the results of
// CheckReferences, and records the values the model is built from.
func (c *Checker) CheckProperties(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.buildValidationRegistry()
	c.checkServiceProperties()
	c.checkSecurityProperties()
	c.checkResourceProperties()
	c.checkEndpointProperties()
	c.checkErrorProperties()
	c.checkMiddlewareParams()
	c.checkUseProperties()
	c.checkValidationFieldProperties()
	c.checkMessageFields()
	c.checkViaPerUsage()
	c.checkOneBodyKind()
	c.checkConstructibleMessages()
	return nil
}

// checkServiceProperties checks the settings of the service.
func (c *Checker) checkServiceProperties() {
	for _, service := range c.program.services {
		block := describe("service", service.Name)
		accepted := c.checkTable(service.Pos, block, service.Properties, serviceTable)

		c.checkSecurityBindings(accepted)
		c.checkRestcVersion(accepted)
		c.checkHost(accepted)
		c.checkServiceBase(accepted)
		c.checkURISafe(accepted, ERROR_BASE_URI_KEY)
		c.checkDefaultErrorBaseURI(service)
		c.checkURL(accepted, TERMS_KEY)
		c.checkURL(accepted, LICENSE_URL_KEY)
		c.checkURL(accepted, EXTERNAL_DOCS_URL_KEY)
		c.checkContactEmail(accepted)
		c.checkNeeds(service.Properties, LICENSE_URL_KEY, LICENSE_NAME_KEY)
		c.checkNeeds(service.Properties, EXTERNAL_DOCS_TITLE_KEY, EXTERNAL_DOCS_URL_KEY)
		c.checkNeeds(service.Properties, EXTERNAL_DOCS_URL_KEY, EXTERNAL_DOCS_TITLE_KEY)
	}
}

// checkSecurityBindings checks access and require, which service, resource and endpoint share.
func (c *Checker) checkSecurityBindings(accepted map[string]ast.Property) {
	c.checkAccess(accepted)
	c.checkRequire(accepted)
}

// checkAccess allows public or protected.
func (c *Checker) checkAccess(accepted map[string]ast.Property) {
	access, found := accepted[ACCESS_KEY]
	if found && !slices.Contains(accessValues, access.Value.Text) {
		c.report(access.Value.Pos, ErrPropertyValueInvalid, access.Value.Text, ACCESS_KEY, accessExpectation)
	}
}

// checkRequire checks the list of scopes a caller needs.
func (c *Checker) checkRequire(accepted map[string]ast.Property) {
	require, found := accepted[REQUIRE_KEY]
	if !found {
		return
	}
	c.checkScopeShapes(require)
	c.checkItemsUnique(require)
}

// checkScopeShapes rejects empty scopes and whitespace, which separates scopes in tokens.
func (c *Checker) checkScopeShapes(property ast.Property) {
	for _, item := range property.Value.Items {
		if item.Text == "" || strings.ContainsFunc(stringValue(item), unicode.IsSpace) {
			c.report(item.Pos, ErrInvalidScope, stringValue(item))
		}
	}
}

// checkRestcVersion rejects schemas written for a later language version, which may use
// rules this compiler does not know.
func (c *Checker) checkRestcVersion(accepted map[string]ast.Property) {
	restc, found := accepted[RESTC_KEY]
	if !found {
		return
	}

	parts := restcVersionPattern.FindStringSubmatch(restc.Value.Text)
	if parts == nil {
		c.report(restc.Value.Pos, ErrInvalidRestcVersion, restc.Value.Text)
		return
	}
	if isNewerThanSupported(parts[1], parts[2]) {
		supported := strconv.Itoa(SUPPORTED_RESTC_MAJOR) + "." + strconv.Itoa(SUPPORTED_RESTC_MINOR)
		c.report(restc.Value.Pos, ErrRestcTooNew, restc.Value.Text, supported)
	}
}

// isNewerThanSupported compares a major.minor version with the supported one.
func isNewerThanSupported(majorText, minorText string) bool {
	major, majorErr := strconv.Atoi(majorText)
	minor, minorErr := strconv.Atoi(minorText)
	if majorErr != nil || minorErr != nil {
		return true // only an overflow gets past the pattern
	}
	if major != SUPPORTED_RESTC_MAJOR {
		return major > SUPPORTED_RESTC_MAJOR
	}
	return minor > SUPPORTED_RESTC_MINOR
}

// checkHost requires a host name with an optional port, without scheme or path.
func (c *Checker) checkHost(accepted map[string]ast.Property) {
	host, found := accepted[HOST_KEY]
	if found && !isHost(host.Value.Text) {
		c.report(host.Value.Pos, ErrInvalidHost, host.Value.Text)
	}
}

// isHost reports whether text is hostname or hostname:port.
func isHost(text string) bool {
	parts := hostPattern.FindStringSubmatch(text)
	if parts == nil {
		return false
	}
	portText := parts[len(parts)-1]
	if portText == "" {
		return true
	}
	port, err := strconv.Atoi(portText)
	return err == nil && port > 0 && port <= maxPortNumber
}

// checkURL requires an absolute URL, when the key is set.
func (c *Checker) checkURL(accepted map[string]ast.Property, key string) {
	property, found := accepted[key]
	if found && !isAbsoluteURL(stringValue(property.Value)) {
		c.report(property.Value.Pos, ErrPropertyValueInvalid, property.Value.Text, key, urlExpectation)
	}
}

// isAbsoluteURL reports whether text has a scheme and a host.
func isAbsoluteURL(text string) bool {
	parsed, err := url.ParseRequestURI(text)
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}

// checkURISafe requires a URI-safe string, when the key is set, and reports it at the first
// character that is not.
func (c *Checker) checkURISafe(accepted map[string]ast.Property, key string) {
	property, found := accepted[key]
	if !found {
		return
	}
	text := property.Value.Text
	offset, safe := scanURISafe(text)
	if safe {
		return
	}

	pos := property.Value.Pos
	if text != "" {
		pos += token.Pos(len(stringQuote) + offset)
	}
	c.report(pos, ErrPropertyValueInvalid, text, key, describeURISafeExpectation(text[offset:]))
}

// describeURISafeExpectation names the character that starts the unsafe rest of a string.
func describeURISafeExpectation(rest string) string {
	if rest == "" {
		return nonEmptyStringExpectation
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return fmt.Sprintf(uriSafeExpectation, string(first))
}

// checkDefaultErrorBaseURI requires a service name that the default URN can be built from.
func (c *Checker) checkDefaultErrorBaseURI(service *ast.Service) {
	written := findProperty(service.Properties, ERROR_BASE_URI_KEY) != nil
	if !written && !urnNamespacePattern.MatchString(kebabCase(service.Name)) {
		c.report(service.Pos, ErrInvalidNameStyle, service.Name, urnNamespaceStyle)
	}
}

// defaultErrorBaseURI is the base of the error types when the service sets none.
func defaultErrorBaseURI(serviceName string) string {
	return "urn:" + kebabCase(serviceName) + ":error:"
}

// checkContactEmail requires a bare address, without a display name.
func (c *Checker) checkContactEmail(accepted map[string]ast.Property) {
	email, found := accepted[CONTACT_EMAIL_KEY]
	if !found {
		return
	}
	address, err := mail.ParseAddress(email.Value.Text)
	if err != nil || address.Address != email.Value.Text {
		c.report(email.Value.Pos, ErrPropertyValueInvalid, email.Value.Text, CONTACT_EMAIL_KEY, emailExpectation)
	}
}

// checkNeeds reports a key that is set without the one it depends on.
func (c *Checker) checkNeeds(properties []ast.Property, key, neededKey string) {
	property := findProperty(properties, key)
	if property != nil && findProperty(properties, neededKey) == nil {
		c.report(property.Pos, ErrPropertyNeedsOther, key, neededKey)
	}
}

// checkResourceProperties checks the settings of every resource.
func (c *Checker) checkResourceProperties() {
	for _, resource := range c.program.resources {
		block := describe("resource", resource.Name)
		accepted := c.checkTable(resource.Pos, block, resource.Properties, resourceTable)

		c.checkSecurityBindings(accepted)
		c.checkResourceBase(resource, accepted)
	}
}

// checkEndpointProperties checks the settings of every endpoint.
func (c *Checker) checkEndpointProperties() {
	for _, ref := range c.program.endpoints() {
		endpoint := ref.endpoint
		block := describe("endpoint", endpoint.Name)
		accepted := c.checkTable(endpoint.Pos, block, endpoint.Properties, endpointTable)

		c.checkSecurityBindings(accepted)
		c.checkEndpointPath(ref, accepted)
		c.checkTags(accepted)
		c.checkDeprecationDates(accepted)
		c.checkNeeds(endpoint.Properties, SUNSET_KEY, DEPRECATED_KEY)
		c.checkNeeds(endpoint.Properties, REPLACEMENT_KEY, DEPRECATED_KEY)
	}
}

// checkTags rejects a repeated tag.
func (c *Checker) checkTags(accepted map[string]ast.Property) {
	if tags, found := accepted[TAGS_KEY]; found {
		c.checkItemsUnique(tags)
	}
}

// checkDeprecationDates requires real dates, with sunset not before deprecated.
func (c *Checker) checkDeprecationDates(accepted map[string]ast.Property) {
	deprecated, hasDeprecated := c.checkDate(accepted, DEPRECATED_KEY)
	sunset, hasSunset := c.checkDate(accepted, SUNSET_KEY)
	if hasDeprecated && hasSunset && sunset.Before(deprecated) {
		c.report(accepted[SUNSET_KEY].Value.Pos, ErrSunsetBeforeDeprecated,
			accepted[SUNSET_KEY].Value.Text, accepted[DEPRECATED_KEY].Value.Text)
	}
}

// checkDate reads a YYYY-MM-DD property. The result is false when it is absent or broken.
func (c *Checker) checkDate(accepted map[string]ast.Property, key string) (time.Time, bool) {
	property, found := accepted[key]
	if !found {
		return time.Time{}, false
	}
	date, err := time.Parse(time.DateOnly, property.Value.Text)
	if err != nil {
		c.report(property.Value.Pos, ErrInvalidDate, property.Value.Text)
		return time.Time{}, false
	}
	return date, true
}
