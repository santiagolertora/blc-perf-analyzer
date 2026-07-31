package assets

import _ "embed"

// FlamegraphPl is the bundled flamegraph.pl script from Brendan Gregg's
// FlameGraph toolkit (https://github.com/brendangregg/FlameGraph).
// It is embedded at build time so the tool requires no network access.
//
//go:embed flamegraph.pl
var FlamegraphPl []byte
