//go:build js && wasm

package cfsocket

import (
	"context"
	"net"

	"github.com/go-sql-driver/mysql"
)

// RegisterMySQL registers the Cloudflare transport under the cfsocket network name.
// Use that network in the MySQL DSN, for example user:pass@cfsocket(db.example:3306)/db.
func RegisterMySQL() {
	mysql.RegisterDialContext("cfsocket", func(ctx context.Context, address string) (net.Conn, error) {
		return Dial(ctx, address)
	})
}
