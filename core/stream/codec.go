package stream

import (
	"strings"
)

// normalizeProbeCodec maps ffprobe codec_name values to the simplified internal
// codec names stored in media_file.codec.
// Most ffprobe names match directly; this handles the exceptions.
func normalizeProbeCodec(codec string) string {
	c := strings.ToLower(codec)
	// DSD variants: dsd_lsbf_planar, dsd_msbf_planar, dsd_lsbf, dsd_msbf
	if strings.HasPrefix(c, "dsd") {
		return "dsd"
	}
	// PCM variants: pcm_s16le, pcm_s24le, pcm_s32be, pcm_f32le, etc.
	if strings.HasPrefix(c, "pcm_") {
		return "pcm"
	}
	return c
}

// isLosslessFormat returns true if the format is a known lossless audio codec/format.
// Detection is based on codec name only, not bit depth — some lossy codecs (e.g. ADPCM)
// report non-zero bits_per_sample in ffprobe, so bit depth alone is not a reliable signal.
// It must include every format core/ffmpeg's encoders table marks as lossless.
func isLosslessFormat(format string) bool {
	switch strings.ToLower(format) {
	case "flac", "alac", "wav", "aiff", "ape", "wv", "wavpack", "tta", "tak", "shn", "dsd", "pcm":
		return true
	}
	return false
}

// normalizeSourceSampleRate adjusts a sample rate read from tags for codecs that
// store it differently than PCM. Currently handles DSD (÷8):
// DSD64=2822400→352800, DSD128=5644800→705600, etc.
// ffprobe already reports DSD at this rate, so probe data needs no adjustment.
// For other codecs, returns the rate unchanged.
func normalizeSourceSampleRate(sampleRate int, codec string) int {
	if strings.EqualFold(codec, "dsd") && sampleRate > 0 {
		return sampleRate / 8
	}
	return sampleRate
}

// dsdMaxPCMSampleRate caps DSD transcoded to lossless PCM. It divides every
// 44.1kHz-based DSD rate exactly, DSD carries mostly its own shaped noise above
// it, and many clients cannot play 352.8kHz PCM.
const dsdMaxPCMSampleRate = 88200

// targetSampleRate returns the sample rate for a transcoded stream before codec
// and client limits are applied, with DSD capped when capDSD is set.
func targetSampleRate(srcSampleRate int, srcCodec string, capDSD bool) int {
	if capDSD && strings.EqualFold(srcCodec, "dsd") {
		return min(srcSampleRate, dsdMaxPCMSampleRate)
	}
	return srcSampleRate
}

// targetBitDepth returns the bit depth for a transcoded stream: 0 for lossy
// targets (they have no PCM bit depth), otherwise the source depth, with DSD
// (1 bit in tags, 8 in ffprobe) adjusted to the 24-bit PCM that ffmpeg produces.
func targetBitDepth(src *Details, targetIsLossless bool) int {
	switch {
	case !targetIsLossless:
		return 0
	case strings.EqualFold(src.Codec, "dsd"):
		return 24
	case !src.IsLossless:
		return 16 // the most widely supported depth
	}
	return src.BitDepth
}

// codecMaxBitrate returns the hard maximum encodable bitrate (kbps) for a
// codec's encoder. Returns 0 if the codec has no hard limit (or is unknown).
// Without this cap, a lossy-to-lossy transcode carries src.Bitrate straight
// through as the target bitrate (see computeBitrate); an inflated source
// bitrate reading (e.g. a container bitrate that includes a video stream)
// would otherwise be handed to the encoder as-is.
//
// Only codecs whose encoder hard-fails above the limit are listed here.
// mp3 (libmp3lame) and aac both silently clamp an over-limit request instead
// of erroring, so they don't need (and, for aac, can't correctly have as a
// flat constant — its real ceiling scales with channels and sample rate) an
// entry here.
func codecMaxBitrate(codec string) int {
	switch strings.ToLower(codec) {
	case "opus":
		// libopus rejects anything outside [500, 512000] bps outright
		// (confirmed against ffmpeg 6.0's libopus: "The bit rate ... is
		// unsupported. Please choose a value between 500 and 512000.").
		return 512
	}
	return 0
}
