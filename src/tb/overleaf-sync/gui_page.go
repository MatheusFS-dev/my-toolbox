package overleafsync

import _ "embed"

// guiPage is the single embedded page served by the local server.
//
//go:embed gui/index.html
var guiPage []byte
