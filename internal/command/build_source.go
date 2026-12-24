// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"errors"
	"fmt"
	"strings"

	"github.com/chrubit/restc/internal/project"
)

// chooseBuildSpecs takes the builds from restc.yaml when there is one, and from the command
// line otherwise. A build is never described by both, so nothing has to be preferred or
// merged.
func chooseBuildSpecs(flags buildFlags) ([]buildSpec, error) {
	file, err := project.Load(currentDirectory)
	switch {
	case errors.Is(err, project.ErrProjectFileNotFound):
		return specsFromFlags(flags)
	case len(flags.parameters) > 0:
		return nil, parameterInBothSources(flags.parameters)
	case err != nil:
		return nil, err
	default:
		return specsFromProject(file, flags.names)
	}
}

// parameterInBothSources lists the parameters that restc.yaml already covers.
func parameterInBothSources(parameters []string) error {
	return fmt.Errorf("%w: %s\nremove either these parameters or %s",
		ErrParameterInBothSources, strings.Join(parameters, ", "), project.FILE_NAME)
}
