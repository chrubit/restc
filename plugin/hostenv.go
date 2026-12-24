// SPDX-License-Identifier: GPL-3.0-or-later

package plugin

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// hostEnvDescription is what the manifest says about the host-env option.
const hostEnvDescription = "Name of the environment variable that holds the API host; " +
	"defaults to RESTC_<SERVICE>_API_HOST"

// The parts of a derived host variable name.
const (
	hostEnvPrefix        = "RESTC_"
	hostEnvSuffix        = "_API_HOST"
	hostEnvWordSeparator = "_"
)

// hostEnvPattern is the shape of a usable environment variable name.
var hostEnvPattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// HostEnvSpec returns the standard declaration of the host-env option. A generator that
// supports the option adds it to its manifest through this function, so every plugin declares
// it the same way.
func HostEnvSpec() OptionSpec {
	return OptionSpec{Name: HostEnvOption, Type: STRING_OPTION, Description: hostEnvDescription}
}

// ResolveHostEnv returns the name of the environment variable that holds the API's host: the
// host-env option when given, and otherwise a name derived from the service, such as
// RESTC_USER_ADMIN_API_HOST for UserAdmin. Client and server generators both use it, so one
// API's server and SDKs agree on the variable.
func ResolveHostEnv(request Request) (string, error) {
	name, given := request.Options[HostEnvOption]
	if !given {
		if request.Model == nil {
			return "", fmt.Errorf("%w: the request has no model to derive it from", ErrInvalidHostEnv)
		}
		name = hostEnvPrefix + upperSnakeCase(request.Model.Service.Name) + hostEnvSuffix
	}
	if !hostEnvPattern.MatchString(name) {
		return "", fmt.Errorf("%w: %q", ErrInvalidHostEnv, name)
	}
	return name, nil
}

// upperSnakeCase joins the words of a name with underscores, in upper case.
func upperSnakeCase(name string) string {
	runes := []rune(name)
	var built strings.Builder
	for index, character := range runes {
		if index > 0 && startsWord(runes, index) {
			built.WriteString(hostEnvWordSeparator)
		}
		built.WriteRune(unicode.ToUpper(character))
	}
	return built.String()
}

// startsWord reports whether a new word begins at the capital at index. A run of capitals is
// one word, as in the compiler's other derived names, so HTTPServer is HTTP_SERVER.
func startsWord(runes []rune, index int) bool {
	previous := runes[index-1]
	if !unicode.IsUpper(runes[index]) || previous == '_' {
		return false
	}
	if !unicode.IsUpper(previous) {
		return true
	}
	return index+1 < len(runes) && unicode.IsLower(runes[index+1])
}
