package scanner

import (
	"context"
	"encoding/json"

	"github.com/navidrome/navidrome/core/ffmpeg"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
)

// correctMatroskaBitRate probes a Matroska source's real audio-only bit rate at
// scan time and overwrites track.BitRate, caching the raw probe result in
// track.ProbeData so core/stream's own lazy probe (the fallback for anything
// scanned before ffmpeg was available, or by an older scanner) can skip
// re-probing. TagLib reports bitrate for Matroska as file_size*8/duration, so a
// music-video source (or one with a large attachment) reads as a wildly
// inflated "audio" bitrate — enough to trip a client's MaxBitrate cap and force
// an unwanted downsample.
//
// No-op for any other container, when ffmpeg/ffprobe isn't available, or when
// the probe itself fails — none of those are treated as scan errors.
func correctMatroskaBitRate(ctx context.Context, ff ffmpeg.FFmpeg, track *model.MediaFile, libraryPath string) {
	if !model.IsMatroskaContainer(track.Suffix) {
		return
	}
	if ff == nil || !ff.IsProbeAvailable() {
		return
	}
	// LibraryPath is a transient, JOIN-only field (structs:"-") normally
	// populated by the persistence layer when reading a MediaFile back out —
	// it's never set on a freshly-scanned record. AbsolutePath() needs it to
	// find the file on disk, so it's set here purely for this probe call and
	// never persisted.
	track.LibraryPath = libraryPath
	probe, err := ff.ProbeAudioStream(ctx, track.AbsolutePath())
	if err != nil || probe == nil {
		log.Debug(ctx, "Scanner: could not probe Matroska source for an accurate bit rate", "path", track.Path, err)
		return
	}
	if probe.BitRate > 0 {
		track.BitRate = probe.BitRate
	}
	if data, err := json.Marshal(probe); err == nil {
		track.ProbeData = string(data)
	}
}
