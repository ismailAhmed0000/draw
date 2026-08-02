// Package migrations embeds the golang-migrate SQL files so the compiled
// binary is self-contained (no need to ship the migrations/ directory
// alongside it in the container image).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
