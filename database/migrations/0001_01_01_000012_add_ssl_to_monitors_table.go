package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSSLToMonitorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "monitors", func(table *schema.Blueprint) {
		table.Timestamp("ssl_expires_at").Nullable()
		table.BigInteger("ssl_warned_within_days").Default(0)
	})
}
