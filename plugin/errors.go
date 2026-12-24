package plugin

import "errors"

// ErrInvalidHostEnv reports a host variable name that no environment can hold.
var ErrInvalidHostEnv = errors.New("invalid host environment variable name")
