package migrations

import (
	"context"
	"database/sql"

	"github.com/navidrome/navidrome/model/id"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upRemoveMatroskaCopyTranscoding, downRemoveMatroskaCopyTranscoding)
}

// upRemoveMatroskaCopyTranscoding removes the "mka" transcoding target added in
// 20260828120000_add_matroska_copy_transcoding.go. Raw streaming of a Matroska
// source (e.g. .mkv with a video stream) now uses a fixed, non-selectable
// audio-only copy-remux (core/ffmpeg CopyAudioOnly) instead of a named,
// client-requestable/DB-overridable transcoding format, so this row is no
// longer needed — and a lingering row would still make format=mka requestable.
func upRemoveMatroskaCopyTranscoding(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM transcoding WHERE target_format = 'mka'")
	return err
}

func downRemoveMatroskaCopyTranscoding(ctx context.Context, tx *sql.Tx) error {
	var count int
	err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM transcoding WHERE target_format = 'mka'").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx,
		"INSERT INTO transcoding (id, name, target_format, default_bit_rate, command) VALUES (?, ?, ?, ?, ?)",
		id.NewRandom(), "matroska audio (copy)", "mka", 0,
		"ffmpeg -ss %t -i %s -map 0:a:0 -map_metadata 0 -map_metadata 0:s:a:0 -v 0 -c:a copy -f matroska -",
	)
	return err
}
