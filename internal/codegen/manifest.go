// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/chrubit/restc/model"
	"github.com/chrubit/restc/plugin"
)

// optionNamePattern is the shape of an option name.
var optionNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// IsOptionName reports whether name can name a plugin option.
func IsOptionName(name string) bool {
	return optionNamePattern.MatchString(name)
}

// validateManifest checks what a manifest says regardless of any build. The protocol comes
// first, because the rest may mean something else in another one.
func validateManifest(id string, manifest plugin.Manifest) error {
	if manifest.Protocol != plugin.ProtocolVersion {
		return fmt.Errorf("%w: %q speaks protocol %d, restc speaks %d",
			ErrUnsupportedProtocol, id, manifest.Protocol, plugin.ProtocolVersion)
	}
	if manifest.Name != id {
		return fmt.Errorf("%w: %q calls itself %q", ErrPluginNameMismatch, id, manifest.Name)
	}
	if err := validateRoles(id, manifest.Generates); err != nil {
		return err
	}
	if !slices.Contains(manifest.ModelVersions, model.VERSION) {
		return fmt.Errorf("%w: %q supports %v, the model is version %d",
			ErrUnsupportedModelVersion, id, manifest.ModelVersions, model.VERSION)
	}
	return validateOptionSpecs(id, manifest.Options)
}

// validateRoles requires at least one role, and only known ones.
func validateRoles(id string, roles []plugin.Role) error {
	if len(roles) == 0 {
		return fmt.Errorf("%w: %q generates nothing", ErrInvalidManifest, id)
	}
	for _, role := range roles {
		if role != plugin.CLIENT_ROLE && role != plugin.SERVER_ROLE {
			return fmt.Errorf("%w: %q generates unknown role %q", ErrInvalidManifest, id, role)
		}
	}
	return nil
}

// validateOptionSpecs checks every declared option.
func validateOptionSpecs(id string, specs []plugin.OptionSpec) error {
	declared := map[string]bool{}
	for _, spec := range specs {
		switch {
		case !IsOptionName(spec.Name):
			return fmt.Errorf("%w: %q declares a badly named option %q", ErrInvalidManifest, id, spec.Name)
		case declared[spec.Name]:
			return fmt.Errorf("%w: %q declares option %q twice", ErrInvalidManifest, id, spec.Name)
		}
		if err := validateOptionType(id, spec); err != nil {
			return err
		}
		declared[spec.Name] = true
	}
	return nil
}

// validateOptionType checks the type of an option and that its default fits it.
func validateOptionType(id string, spec plugin.OptionSpec) error {
	switch spec.Type {
	case plugin.STRING_OPTION, plugin.BOOL_OPTION:
	case plugin.ENUM_OPTION:
		if len(spec.Values) == 0 {
			return fmt.Errorf("%w: %q declares enum %q without values", ErrInvalidManifest, id, spec.Name)
		}
	default:
		return fmt.Errorf("%w: %q declares option %q of unknown type %q", ErrInvalidManifest, id, spec.Name, spec.Type)
	}

	if spec.Default != "" && !fitsOption(spec, spec.Default) {
		return fmt.Errorf("%w: %q declares option %q with default %s",
			ErrInvalidManifest, id, spec.Name, strconv.Quote(spec.Default))
	}
	return nil
}

// validateRole checks that the plugin generates what a build asks of it.
func validateRole(loaded loadedPlugin, role Role) error {
	if !slices.Contains(loaded.manifest.Generates, role) {
		return fmt.Errorf("%w: %q does not generate a %s", ErrUnsupportedRole, loaded.id, role)
	}
	return nil
}
