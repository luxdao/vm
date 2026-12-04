// Package lux provides compatibility with old import path.
// Deprecated: Use lux.network/utxo instead.
package lux

import "lux.network/utxo"

// Re-export types from lux.network/utxo
type (
	Asset              = utxo.Asset
	BaseTx             = utxo.BaseTx
	FlowChecker        = utxo.FlowChecker
	Metadata           = utxo.Metadata
	TransferableInput  = utxo.TransferableInput
	TransferableOutput = utxo.TransferableOutput
	UTXO               = utxo.UTXO
	UTXOID             = utxo.UTXOID
)

// Re-export functions
var (
	SortTransferableOutputs           = utxo.SortTransferableOutputs
	SortTransferableInputsWithSigners = utxo.SortTransferableInputsWithSigners
)
