// Package fonts embeds the Inter typeface (SIL Open Font License 1.1,
// see LICENSE.txt) so the binary is self-contained on every platform.
package fonts

import _ "embed"

//go:embed Inter-Regular.ttf
var Regular []byte

//go:embed Inter-Bold.ttf
var Bold []byte
