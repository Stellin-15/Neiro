package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ErrUnsupported means the file is not audio we accept.
var ErrUnsupported = errors.New("not a supported audio file (MP3, M4A, AAC, FLAC, Ogg or Opus)")

// Audio is what ffprobe found in a file.
type Audio struct {
	DurationMs int32
	MimeType   string
	Extension  string
	Tags       map[string]string // lower-case keys
}

var codecs = map[string]bool{"mp3": true, "aac": true, "flac": true, "vorbis": true, "opus": true}

// Probe inspects the content of a file. The name and extension the client gave
// are never believed.
func Probe(ctx context.Context, path string) (Audio, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// The two whitelists matter: some formats are lists of other files or
	// URLs, and ffprobe would follow them.
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error",
		"-protocol_whitelist", "file", "-format_whitelist", "mp3,mov,flac,ogg,aac,matroska",
		"-print_format", "json", "-show_format", "-show_streams", path)
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		return Audio{}, ErrUnsupported // ffprobe ran and could not read it
	}
	if err != nil {
		return Audio{}, fmt.Errorf("run ffprobe: %w", err)
	}
	return parseProbe(out)
}

func parseProbe(out []byte) (Audio, error) {
	var result struct {
		Streams []struct {
			CodecType   string            `json:"codec_type"`
			CodecName   string            `json:"codec_name"`
			Disposition map[string]int    `json:"disposition"`
			Tags        map[string]string `json:"tags"`
		} `json:"streams"`
		Format struct {
			Name     string            `json:"format_name"`
			Duration string            `json:"duration"`
			Tags     map[string]string `json:"tags"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return Audio{}, fmt.Errorf("read ffprobe output: %w", err)
	}

	audio := Audio{Tags: map[string]string{}}
	addTags := func(tags map[string]string) {
		for key, value := range tags {
			audio.Tags[strings.ToLower(key)] = value
		}
	}
	codec := ""
	for _, s := range result.Streams {
		switch {
		case s.CodecType == "audio" && codec == "":
			codec = s.CodecName
			addTags(s.Tags) // Ogg keeps its tags on the stream
		case s.CodecType == "video" && s.Disposition["attached_pic"] == 1:
			// Cover art.
		default:
			return Audio{}, ErrUnsupported
		}
	}
	addTags(result.Format.Tags)

	seconds, err := strconv.ParseFloat(result.Format.Duration, 64)
	if !codecs[codec] || err != nil || seconds <= 0 || seconds > 24*60*60 {
		return Audio{}, ErrUnsupported
	}
	audio.DurationMs = max(1, int32(seconds*1000))

	switch container := result.Format.Name; {
	case strings.Contains(container, "mp4"):
		audio.MimeType, audio.Extension = "audio/mp4", ".m4a"
	case container == "mp3":
		audio.MimeType, audio.Extension = "audio/mpeg", ".mp3"
	case container == "flac":
		audio.MimeType, audio.Extension = "audio/flac", ".flac"
	case container == "ogg":
		audio.MimeType, audio.Extension = "audio/ogg", ".ogg"
	case container == "aac":
		audio.MimeType, audio.Extension = "audio/aac", ".aac"
	case strings.Contains(container, "webm"):
		audio.MimeType, audio.Extension = "audio/webm", ".webm"
	default:
		return Audio{}, ErrUnsupported
	}
	return audio, nil
}
