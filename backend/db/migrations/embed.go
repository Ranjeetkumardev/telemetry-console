package migrations

import "embed"

// FS contains the SQL migrations and is read by goose in version order.
//
//go:embed *.sql
var FS embed.FS
