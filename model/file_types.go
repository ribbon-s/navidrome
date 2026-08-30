package model

import (
	"mime"
	"path/filepath"
	"slices"
	"strings"
)

var excludeAudioType = []string{
	"audio/mpegurl",
	"audio/x-mpegurl",
	"audio/x-scpls",
}

func IsAudioFile(filePath string) bool {
	extension := filepath.Ext(filePath)
	mimeType := mime.TypeByExtension(extension)
	return !slices.Contains(excludeAudioType, mimeType) && strings.HasPrefix(mimeType, "audio/")
}

func IsImageFile(filePath string) bool {
	extension := filepath.Ext(filePath)
	return strings.HasPrefix(mime.TypeByExtension(extension), "image/")
}

func IsValidPlaylist(filePath string) bool {
	extension := strings.ToLower(filepath.Ext(filePath))
	return extension == ".m3u" || extension == ".m3u8" || extension == ".nsp"
}

// IsMatroskaContainer returns true for suffixes (as in MediaFile.Suffix, no
// leading dot) whose stored/computed audio properties can't be trusted from
// tags alone. TagLib has no explicit bitrate field to read for Matroska and
// falls back to file_size*8/duration — for a source muxed with a video track
// (or a large attachment) that reports a wildly inflated "audio" bitrate,
// which can trip a client's MaxBitrate cap and force an unwanted downsample.
// mka is included too: the same container quirk applies regardless of
// whether a given file happens to carry video.
func IsMatroskaContainer(suffix string) bool {
	switch strings.ToLower(suffix) {
	case "mkv", "mka":
		return true
	}
	return false
}
