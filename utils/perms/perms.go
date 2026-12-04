// Package perms provides compatibility with old import path.
// Deprecated: Use lux.network/filesystem/perms instead.
package perms

import "lux.network/filesystem/perms"

// Re-export constants from lux.network/filesystem/perms
const (
	ReadOnly         = perms.ReadOnly
	ReadWrite        = perms.ReadWrite
	ReadWriteExecute = perms.ReadWriteExecute
)

// Re-export functions
var (
	ChmodR    = perms.ChmodR
	Create    = perms.Create
	WriteFile = perms.WriteFile
)
