package migrations

import (
	"context"
	"database/sql"

	"github.com/navidrome/navidrome/consts"
	"github.com/navidrome/navidrome/model/id"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upAddMatroskaCopyTranscoding, downAddMatroskaCopyTranscoding)
}

// upAddMatroskaCopyTranscoding inserts the "matroska audio (copy)" default transcoding
// (target format "mka") for installations that migrated before it was added to
// consts.DefaultTranscodings. It reuses the same missing-defaults check as
// ensure_default_transcodings.go so it is a no-op for fresh installs that already
// got it from the initial seed, and never touches a user-customized entry.
func upAddMatroskaCopyTranscoding(ctx context.Context, tx *sql.Tx) error {
	for _, t := range consts.DefaultTranscodings {
		if t.TargetFormat != "mka" {
			continue
		}
		var count int
		err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM transcoding WHERE target_format = ? OR name = ?", t.TargetFormat, t.Name).Scan(&count)
		if err != nil {
			return err
		}
		if count == 0 {
			_, err = tx.ExecContext(ctx,
				"INSERT INTO transcoding (id, name, target_format, default_bit_rate, command) VALUES (?, ?, ?, ?, ?)",
				id.NewRandom(), t.Name, t.TargetFormat, t.DefaultBitRate, t.Command,
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func downAddMatroskaCopyTranscoding(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM transcoding WHERE target_format = 'mka'")
	return err
}
