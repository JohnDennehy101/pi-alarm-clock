package board

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// ffmpegBinary is the external encode dependency probed on demand.
const ffmpegBinary = "ffmpeg"

// StoryboardEncoder renders a storyboard clip into a silent mp4 at target.
// Implementations write to a temporary sibling file and rename on success.
type StoryboardEncoder interface {
	Encode(
		ctx context.Context,
		clip *StoryboardClip,
		render func(FrameSpec) ([]byte, error),
		target string,
	) error
}

// ffmpegStoryboardEncoder streams frame PNGs into ffmpeg over stdin. Frame
// buffer bytes are piped as generated; nothing is batched in memory.
type ffmpegStoryboardEncoder struct{}

// Encode streams the clip's frame PNGs into ffmpeg over stdin, writing
// the mp4 to a temporary sibling of target and renaming on success.
// Frame buffer bytes are piped as generated; nothing is batched in memory.
func (ffmpegStoryboardEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	if !clip.playable() {
		return errors.New("storyboard clip is empty")
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return fmt.Errorf("creating video cache dir: %w", err)
	}

	tmp := target + ".tmp"

	if err := runFfmpegEncode(ctx, clip, render, tmp); err != nil {
		return err
	}

	return os.Rename(tmp, target)
}

// runFfmpegEncode runs one ffmpeg encode of the clip into tmp, streaming
// frames over stdin. A failed encode removes the temporary file.
func runFfmpegEncode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	tmp string,
) error {
	cmd := ffmpegCommand(ctx, clip, tmp)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %s: %w", ffmpegBinary, err)
	}

	writeErr := streamFramesToStdin(ctx, stdin, clip, render)

	waitErr := cmd.Wait()

	if err := <-writeErr; err != nil && waitErr == nil {
		waitErr = err
	}

	if waitErr != nil {
		_ = os.Remove(tmp)

		return ffmpegEncodeError(stderr.String(), waitErr)
	}

	return nil
}

// ffmpegCommand builds the encode recipe: silent, software x264 at a
// Pi-tolerable preset, and the exact flags the Chromecast Default Media
// Receiver requires (yuv420p, faststart).
func ffmpegCommand(ctx context.Context, clip *StoryboardClip, target string) *exec.Cmd {
	// #nosec G204 -- every argument is a literal except the framerate
	// (an int formatted with Itoa) and the target, a server-built cache
	// path whose key is a formatted date, an enum panel, and a hex
	// hash; frame content reaches ffmpeg over stdin, not arguments.
	return exec.CommandContext(
		ctx,
		ffmpegBinary,
		"-loglevel", "error",
		"-f", "image2pipe",
		"-framerate", strconv.Itoa(clip.FPS),
		"-i", "-",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "fastdecode",
		"-crf", "26",
		"-profile:v", "main",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		"-an",
		"-f", "mp4",
		"-y",
		target,
	)
}

// streamFramesToStdin renders each frame and writes it to ffmpeg's stdin
// on a goroutine. The returned channel receives the first render or
// write error, or nil once every frame was written and stdin closed.
func streamFramesToStdin(
	ctx context.Context,
	stdin io.WriteCloser,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
) <-chan error {
	writeErr := make(chan error, 1)

	go func() {
		var frameErr error

		defer func() {
			_ = stdin.Close()
			writeErr <- frameErr
		}()

		for _, spec := range clip.Frames {
			if frameErr = ctx.Err(); frameErr != nil {
				return
			}

			png, err := render(spec)
			if err != nil {
				frameErr = err

				return
			}

			if _, frameErr = stdin.Write(png); frameErr != nil {
				return
			}
		}
	}()

	return writeErr
}

// ffmpegEncodeError wraps a failed encode, including ffmpeg's stderr
// message when it produced one.
func ffmpegEncodeError(stderr string, waitErr error) error {
	message := strings.TrimSpace(stderr)
	if message != "" {
		return fmt.Errorf("%s encode: %s: %w", ffmpegBinary, message, waitErr)
	}

	return fmt.Errorf("%s encode: %w", ffmpegBinary, waitErr)
}

// NewStoryboardEncoder returns the production encoder or nil when ffmpeg is
// not installed on the host.
func NewStoryboardEncoder() StoryboardEncoder {
	if _, err := exec.LookPath(ffmpegBinary); err != nil {
		return nil
	}

	return ffmpegStoryboardEncoder{}
}

// newStoryboardEncoder probes the cast tool once per store and is swappable
// for tests.
var newStoryboardEncoder = NewStoryboardEncoder
