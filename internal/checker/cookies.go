// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/chrubit/restc/internal/ast"
)

// Values of the cookie attributes that rules refer to.
const (
	// cookiePathPrefix starts every cookie path, and alone is the path of the whole host.
	cookiePathPrefix = "/"

	// noSameSite sends a cookie on requests from other sites.
	noSameSite = "none"
)

// Browsers only accept a cookie named with these prefixes when it has the matching
// attributes.
const (
	hostCookiePrefix   = "__Host-"
	secureCookiePrefix = "__Secure-"
)

var (
	// cookieKeys are the field settings that describe a cookie.
	cookieKeys = []string{HTTP_ONLY_KEY, SECURE_KEY, SAME_SITE_KEY, PATH_KEY, MAX_AGE_KEY}

	sameSiteValues = []string{"strict", "lax", noSameSite}
)

// checkCookieAttributes requires the attributes of a cookie that a response sets, and
// rejects them anywhere else.
func (c *Checker) checkCookieAttributes(field *ast.Field, inResponse bool) {
	via := c.program.values.via[field]
	if via == "" {
		return
	}
	attributes := propertiesNamed(field, cookieKeys)
	if via != COOKIE_VIA || !inResponse {
		c.rejectCookieAttributes(field, attributes)
		return
	}

	block := describe(cookieFieldDescription, field.Name)
	accepted := c.checkTable(field.Pos, block, attributes, cookieTable)
	c.checkOneOfNames(accepted, SAME_SITE_KEY, sameSiteValues)
	c.checkCookiePath(accepted)
	c.checkCookieMaxAge(accepted)
	c.checkSameSiteNone(accepted)
	c.checkCookiePrefix(field, accepted)
	c.checkCredentialCookie(field, accepted)
}

// propertiesNamed returns the written properties of a field that have one of the keys.
func propertiesNamed(field *ast.Field, keys []string) []ast.Property {
	return slices.DeleteFunc(slices.Clone(field.Properties), func(property ast.Property) bool {
		return !slices.Contains(keys, property.Key)
	})
}

// rejectCookieAttributes reports attributes on a field that sets no cookie.
func (c *Checker) rejectCookieAttributes(field *ast.Field, attributes []ast.Property) {
	for _, property := range firstProperties(attributes) {
		block := fmt.Sprintf(notResponseCookieDescription, field.Name)
		c.report(property.Pos, ErrUnknownProperty, property.Key, block)
	}
}

// checkCookiePath rejects a path that a Set-Cookie header cannot carry.
func (c *Checker) checkCookiePath(accepted map[string]ast.Property) {
	path, found := accepted[PATH_KEY]
	if found && !isCookiePath(stringValue(path.Value)) {
		c.report(path.Value.Pos, ErrPropertyValueInvalid, path.Value.Text, PATH_KEY, cookiePathExpectation)
	}
}

// isCookiePath reports an absolute path without control characters or ";".
func isCookiePath(path string) bool {
	return strings.HasPrefix(path, cookiePathPrefix) &&
		!strings.ContainsFunc(path, unicode.IsControl) && !strings.Contains(path, ";")
}

// checkCookieMaxAge requires a lifetime of at least one second.
func (c *Checker) checkCookieMaxAge(accepted map[string]ast.Property) {
	maxAge, found := accepted[MAX_AGE_KEY]
	if !found {
		return
	}
	seconds, err := strconv.ParseInt(maxAge.Value.Text, 10, 64)
	if err != nil || seconds < 1 {
		c.report(maxAge.Value.Pos, ErrPropertyValueInvalid, maxAge.Value.Text, MAX_AGE_KEY, cookieMaxAgeExpectation)
	}
}

// checkSameSiteNone requires secure for a cookie that other sites send.
func (c *Checker) checkSameSiteNone(accepted map[string]ast.Property) {
	sameSite, found := accepted[SAME_SITE_KEY]
	if found && sameSite.Value.Text == noSameSite {
		c.requireSecure(accepted, sameSiteNoneSetting)
	}
}

// checkCookiePrefix applies the rules that come with a prefix of the cookie name.
func (c *Checker) checkCookiePrefix(field *ast.Field, accepted map[string]ast.Property) {
	name := cookieName(field)
	setting := fmt.Sprintf(cookieNameSetting, name)
	switch {
	case strings.HasPrefix(name, hostCookiePrefix):
		c.requireSecure(accepted, setting)
		c.requireRootPath(accepted, setting)
	case strings.HasPrefix(name, secureCookiePrefix):
		c.requireSecure(accepted, setting)
	}
}

// cookieName is the wire name of a cookie field.
func cookieName(field *ast.Field) string {
	if name := textProperty(field.Properties, NAME_KEY); name != "" {
		return name
	}
	return field.Name
}

// requireSecure stays silent when secure is missing or broken, which is already reported.
func (c *Checker) requireSecure(accepted map[string]ast.Property, setting string) {
	secure, found := accepted[SECURE_KEY]
	if found && !isTrue(secure) {
		c.report(secure.Value.Pos, ErrCookieRequirement, setting, secureRequirement)
	}
}

// requireRootPath stays silent when the path is missing or broken.
func (c *Checker) requireRootPath(accepted map[string]ast.Property, setting string) {
	path, found := accepted[PATH_KEY]
	if found && stringValue(path.Value) != cookiePathPrefix {
		c.report(path.Value.Pos, ErrCookieRequirement, setting, rootPathRequirement)
	}
}

// isTrue reports a property written as true.
func isTrue(property ast.Property) bool {
	return property.Value.Text == "true"
}

// checkCredentialCookie warns when a cookie that authenticates a caller is exposed to
// scripts or to unencrypted connections.
func (c *Checker) checkCredentialCookie(field *ast.Field, accepted map[string]ast.Property) {
	if isTrue(accepted[HTTP_ONLY_KEY]) && isTrue(accepted[SECURE_KEY]) {
		return
	}
	name := cookieName(field)
	for _, security := range c.program.securities {
		if isCookieScheme(security) && textProperty(security.Properties, NAME_KEY) == name {
			c.report(field.Pos, WarnExposedCredentialCookie, field.Name, name, security.Name)
		}
	}
}

// isCookieScheme reports a security scheme whose credential travels in a cookie.
func isCookieScheme(security *ast.Security) bool {
	switch securityType(security) {
	case COOKIE_SECURITY:
		return true
	case APIKEY_SECURITY:
		return textProperty(security.Properties, IN_KEY) == COOKIE_VIA
	default:
		return false
	}
}
