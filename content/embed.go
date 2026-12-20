// Package contentfs embeds the official launch content (the authored YAML under
// official/) so the operator ships a playable set out of the box. The content
// service loads and validates it at boot.
package contentfs

import "embed"

// Official embeds the authored launch content documents under official/.
//
//go:embed all:official
var Official embed.FS

// Root is the directory within Official holding the content documents.
const Root = "official"
