// Package wrappers provides compatibility with old import path.
// Deprecated: Use lux.network/util/wrappers instead.
package wrappers

import "lux.network/util/wrappers"

// Re-export types from lux.network/util/wrappers
type (
	Errs   = wrappers.Errs
	Packer = wrappers.Packer
	Closer = wrappers.Closer
)
