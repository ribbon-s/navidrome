package scanner

import (
	"context"
	"errors"

	"github.com/navidrome/navidrome/core/ffmpeg"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("correctMatroskaBitRate", func() {
	var ctx context.Context
	var ff *tests.MockFFmpeg

	BeforeEach(func() {
		ctx = context.Background()
		ff = tests.NewMockFFmpeg("")
	})

	It("corrects BitRate and caches ProbeData for a .mkv source", func() {
		track := &model.MediaFile{Path: "video.mkv", Suffix: "mkv", BitRate: 4000}
		ff.ProbeAudioResult = &ffmpeg.AudioProbeResult{Codec: "aac", BitRate: 256, SampleRate: 44100, Channels: 2}

		correctMatroskaBitRate(ctx, ff, track, "/music")

		Expect(track.BitRate).To(Equal(256))
		Expect(track.ProbeData).ToNot(BeEmpty())
	})

	It("is case-insensitive and also corrects .mka sources", func() {
		track := &model.MediaFile{Path: "song.MKA", Suffix: "MKA", BitRate: 4000}
		ff.ProbeAudioResult = &ffmpeg.AudioProbeResult{Codec: "opus", BitRate: 128}

		correctMatroskaBitRate(ctx, ff, track, "/music")

		Expect(track.BitRate).To(Equal(128))
	})

	It("is a no-op for a non-Matroska suffix", func() {
		track := &model.MediaFile{Path: "song.mp3", Suffix: "mp3", BitRate: 320}
		ff.ProbeAudioResult = &ffmpeg.AudioProbeResult{Codec: "mp3", BitRate: 128}

		correctMatroskaBitRate(ctx, ff, track, "/music")

		Expect(track.BitRate).To(Equal(320))
		Expect(track.ProbeData).To(BeEmpty())
	})

	It("is a no-op when ff is nil", func() {
		track := &model.MediaFile{Path: "video.mkv", Suffix: "mkv", BitRate: 4000}

		Expect(func() { correctMatroskaBitRate(ctx, nil, track, "/music") }).ToNot(Panic())
		Expect(track.BitRate).To(Equal(4000))
	})

	It("is a no-op when probing is unavailable", func() {
		ff.ProbeAvailable = false
		track := &model.MediaFile{Path: "video.mkv", Suffix: "mkv", BitRate: 4000}

		correctMatroskaBitRate(ctx, ff, track, "/music")

		Expect(track.BitRate).To(Equal(4000))
	})

	It("leaves BitRate untouched when the probe fails", func() {
		track := &model.MediaFile{Path: "video.mkv", Suffix: "mkv", BitRate: 4000}
		ff.Error = errors.New("ffprobe crashed")

		correctMatroskaBitRate(ctx, ff, track, "/music")

		Expect(track.BitRate).To(Equal(4000))
	})

	It("handles a nil probe result without panicking", func() {
		track := &model.MediaFile{Path: "video.mkv", Suffix: "mkv", BitRate: 4000}
		// ProbeAudioResult is left nil and Error unset, so MockFFmpeg returns (nil, nil) --
		// a real FFmpeg implementation shouldn't do this, but the caller must not assume it won't.

		Expect(func() { correctMatroskaBitRate(ctx, ff, track, "/music") }).ToNot(Panic())
		Expect(track.BitRate).To(Equal(4000))
	})

	It("sets LibraryPath from the given library root so AbsolutePath resolves correctly", func() {
		track := &model.MediaFile{Path: "sub/video.mkv", Suffix: "mkv"}
		ff.ProbeAudioResult = &ffmpeg.AudioProbeResult{BitRate: 200}

		correctMatroskaBitRate(ctx, ff, track, "/library/root")

		Expect(track.LibraryPath).To(Equal("/library/root"))
	})
})
