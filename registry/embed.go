// Package registry ships the curated clear-signing descriptors inside the
// scribe binary, so `scribe decode tx.json` describes known realms with no
// --registry flag. Add a descriptor by dropping its JSON file here.
package registry

import "embed"

// FS holds every *.json descriptor in this folder.
//
//go:embed *.json
var FS embed.FS
