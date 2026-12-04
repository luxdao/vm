// Package utils provides compatibility with old import path.
// Deprecated: Use lux.network/util instead.
package utils

import "lux.network/util"

// Re-export types and functions from lux.network/util
type (
	Atomic[T any] = utils.Atomic[T]
	BytesPool     = utils.BytesPool
)

var (
	NewAtomic    = utils.NewAtomic[any]
	NewBytesPool = utils.NewBytesPool
	RandomBytes  = utils.RandomBytes
	AppendSlices = utils.AppendSlices[any]
	Detach       = utils.Detach
	Err          = utils.Err
)
