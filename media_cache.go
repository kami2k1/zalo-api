package zalo

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const mediaCacheVersion = "v1"

type mediaCacheJob struct {
	done chan struct{}
	path string
	err  error
}

var (
	mediaCacheMu   sync.Mutex
	mediaCacheJobs = map[string]*mediaCacheJob{}
)

func audioFFmpegArgs(src string, loop bool, dst string) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-y"}
	if loop {
		args = append(args, "-stream_loop", "-1")
	}
	args = append(args,
		"-i", src,
		"-vn",
		"-af", "aresample=16000:resampler=soxr:precision=28,alimiter=limit=0.9",
		"-c:a", "libopus",
		"-ar", "16000",
		"-ac", "1",
		"-b:a", "48k",
		"-vbr", "on",
		"-compression_level", "10",
		"-application", "audio",
		"-frame_duration", "20",
		"-f", "ogg",
		dst,
	)
	return args
}

func videoFFmpegArgs(src string, loop bool, dst string, w, h int) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-y"}
	if loop {
		args = append(args, "-stream_loop", "-1")
	}
	args = append(args,
		"-i", src,
		"-an",
		"-vf", fmt.Sprintf("fps=24,scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,format=yuv420p", w, h, w, h),
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "zerolatency",
		"-profile:v", "baseline",
		"-level", "3.1",
		"-b:v", "1100k",
		"-maxrate", "1300k",
		"-bufsize", "2600k",
		"-x264-params", "keyint=24:min-keyint=1:bframes=0:ref=1:cabac=0:sliced-threads=0:scenecut=0:aud=1:repeat-headers=1",
		"-f", "h264",
		dst,
	)
	return args
}

func mediaCachePath(src, kind, ext string) (string, error) {
	abs, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	h := sha1.Sum([]byte(mediaCacheVersion + "|" + kind + "|" + abs + "|" + strconv.FormatInt(st.Size(), 10) + "|" + strconv.FormatInt(st.ModTime().UnixNano(), 10)))
	dir := filepath.Join(os.TempDir(), "zalo-call-cache")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, hex.EncodeToString(h[:8])+"."+ext), nil
}

func ensureMediaCache(src, kind, ext string, build func(src string, dst string) []string) (string, error) {
	if src == "" {
		return "", errors.New("zalo: empty media path")
	}
	out, err := mediaCachePath(src, kind, ext)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(out); err == nil && st.Size() > 0 {
		return out, nil
	}
	mediaCacheMu.Lock()
	job, ok := mediaCacheJobs[out]
	if !ok {
		job = &mediaCacheJob{done: make(chan struct{})}
		mediaCacheJobs[out] = job
		go func() {
			job.path, job.err = transcodeToCache(src, out, build)
			close(job.done)
			if job.err != nil {
				mediaCacheMu.Lock()
				delete(mediaCacheJobs, out)
				mediaCacheMu.Unlock()
			}
		}()
	}
	mediaCacheMu.Unlock()
	<-job.done
	return job.path, job.err
}

func transcodeToCache(src, out string, build func(src string, dst string) []string) (string, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return "", err
	}
	tmp := out + "." + strconv.FormatInt(time.Now().UnixNano(), 36) + ".tmp"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", build(src, tmp)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("zalo: ffmpeg cache transcode: %w: %s", err, stderr.String())
	}
	if err := os.Rename(tmp, out); err != nil {
		_ = os.Remove(tmp)
		if st, statErr := os.Stat(out); statErr == nil && st.Size() > 0 {
			return out, nil
		}
		return "", err
	}
	return out, nil
}

type mediaItem struct {
	video string
	audio string
}

func WarmMediaCache(cfg MediaCallConfig) {
	var items []mediaItem
	if len(cfg.Playlist) > 0 {
		for _, p := range cfg.Playlist {
			items = append(items, mediaItem{video: p, audio: p})
		}
	} else {
		it := mediaItem{video: cfg.VideoPath, audio: cfg.AudioPath}
		if it.video == "" {
			it.video = cfg.MediaPath
		}
		if it.audio == "" {
			it.audio = cfg.MediaPath
		}
		items = append(items, it)
	}
	for _, it := range items {
		if it.audio != "" {
			a := it.audio
			go func() { _, _ = ensureAudioCache(a) }()
		}
		if cfg.IsVideo && it.video != "" {
			v := it.video
			go func() { _, _ = ensureVideoCache(v, cfg.VideoAspect) }()
		}
	}
}

type pairBarrier struct {
	mu      sync.Mutex
	n       int
	arrived int
	ch      chan struct{}
}

func newPairBarrier(n int) *pairBarrier {
	return &pairBarrier{n: n, ch: make(chan struct{})}
}

func (b *pairBarrier) wait(ctx context.Context, done <-chan struct{}) bool {
	b.mu.Lock()
	b.arrived++
	if b.arrived >= b.n {
		b.arrived = 0
		close(b.ch)
		b.ch = make(chan struct{})
		b.mu.Unlock()
		return true
	}
	c := b.ch
	b.mu.Unlock()
	select {
	case <-c:
		return true
	case <-done:
		return false
	case <-ctx.Done():
		return false
	}
}

func ensureAudioCache(src string) (string, error) {
	return ensureMediaCache(src, "aud", "ogg", func(s, d string) []string { return audioFFmpegArgs(s, false, d) })
}

func probeVideoSize(src string) (int, int) {
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height:stream_tags=rotate:stream_side_data=rotation", "-of", "csv=p=0:s=x", src).Output()
	if err != nil {
		return 0, 0
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	parts := strings.Split(line, "x")
	if len(parts) < 2 {
		return 0, 0
	}
	w, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	return w, h
}

func resolveVideoSize(src, aspect string) (int, int) {
	switch strings.ToLower(strings.TrimSpace(aspect)) {
	case "landscape", "16:9":
		return 848, 480
	case "portrait", "9:16":
		return 480, 848
	}
	if w, h := probeVideoSize(src); w > 0 && h > 0 && w > h {
		return 848, 480
	}
	return 480, 848
}

func ensureVideoCache(src, aspect string) (string, error) {
	w, h := resolveVideoSize(src, aspect)
	return ensureMediaCache(src, "vid"+strconv.Itoa(w)+"x"+strconv.Itoa(h), "h264", func(s, d string) []string { return videoFFmpegArgs(s, false, d, w, h) })
}

func (m *MediaCallSession) feedOpusFromCache(ctx context.Context, path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	played := false
	_ = readOggOpusPackets(f, func(pkt []byte) bool {
		select {
		case <-m.doneCh:
			return false
		case <-ctx.Done():
			return false
		case m.audioCh <- pkt:
			played = true
			return true
		}
	})
	return played
}

func (m *MediaCallSession) feedH264FromCache(ctx context.Context, path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	played := false
	splitH264AUs(f, func(au []byte) bool {
		clean := stripLeadingAUD(au)
		if len(clean) == 0 {
			return true
		}
		select {
		case <-m.doneCh:
			return false
		case <-ctx.Done():
			return false
		case m.videoCh <- clean:
			played = true
			return true
		}
	})
	return played
}

func splitH264AUs(r io.Reader, emit func([]byte) bool) {
	buf := make([]byte, 32768)
	var acc []byte
	for {
		n, rErr := r.Read(buf)
		if n > 0 {
			acc = append(acc, buf[:n]...)
			for {
				pos := findAUDDelimiter(acc, 6)
				if pos < 0 {
					break
				}
				chunk := append([]byte(nil), acc[:pos]...)
				acc = acc[pos:]
				if !emit(chunk) {
					return
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	if len(acc) > 0 {
		emit(append([]byte(nil), acc...))
	}
}
