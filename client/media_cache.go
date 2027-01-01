package client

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
	"runtime"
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
		"-af", "aresample=16000,alimiter=limit=0.95",
		"-c:a", "libopus",
		"-ar", "16000",
		"-ac", "1",
		"-b:a", "28k",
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

func resolveMediaBinary(name string, envVars ...string) (string, error) {
	exeName := name
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
		exeName += ".exe"
	}
	for _, envKey := range envVars {
		if candidate := strings.TrimSpace(os.Getenv(envKey)); candidate != "" {
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				if abs, absErr := filepath.Abs(candidate); absErr == nil {
					return abs, nil
				}
				return candidate, nil
			}
		}
	}
	if p, err := exec.LookPath(name); err == nil && p != "" {
		return p, nil
	}

	var dirs []string
	if exePath, err := os.Executable(); err == nil && exePath != "" {
		exeDir := filepath.Dir(exePath)
		dirs = append(dirs, filepath.Join(exeDir, "bin"), exeDir)
	}
	if wd, err := os.Getwd(); err == nil && wd != "" {
		dirs = append(dirs, filepath.Join(wd, "bin"), wd)
	}
	for _, d := range dirs {
		cand := filepath.Join(d, exeName)
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			if abs, absErr := filepath.Abs(cand); absErr == nil {
				return abs, nil
			}
			return cand, nil
		}
	}

	if runtime.GOOS == "windows" {
		var winCandidates []string
		if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
			winCandidates = append(winCandidates, filepath.Join(localApp, "Microsoft", "WinGet", "Links", exeName))
			for _, pat := range []string{
				filepath.Join(localApp, "Microsoft", "WinGet", "Packages", "Gyan.FFmpeg*", "*", "bin", exeName),
				filepath.Join(localApp, "Microsoft", "WinGet", "Packages", "*ffmpeg*", "*", "bin", exeName),
			} {
				if matches, _ := filepath.Glob(pat); len(matches) > 0 {
					winCandidates = append(winCandidates, matches...)
				}
			}
		}
		winCandidates = append(winCandidates,
			filepath.Join(`C:\ffmpeg\bin`, exeName),
			filepath.Join(`C:\ProgramData\chocolatey\bin`, exeName),
		)
		for _, cand := range winCandidates {
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				return cand, nil
			}
		}
	}
	return "", fmt.Errorf("zalo: %s binary not found in PATH or standard locations", name)
}

// ResolveFFmpegBinary locates ffmpeg.exe / ffmpeg in env, PATH, app bin/, or standard package directories.
func ResolveFFmpegBinary() (string, error) {
	return resolveMediaBinary("ffmpeg", "BOT_FFMPEG_PATH", "FFMPEG_PATH")
}

// ResolveFFprobeBinary locates ffprobe.exe / ffprobe in env, PATH, app bin/, or standard package directories.
func ResolveFFprobeBinary() (string, error) {
	return resolveMediaBinary("ffprobe", "BOT_FFPROBE_PATH", "FFPROBE_PATH")
}

func transcodeToCache(src, out string, build func(src string, dst string) []string) (string, error) {
	ffmpegBin, err := ResolveFFmpegBinary()
	if err != nil {
		return "", err
	}
	tmp := out + "." + strconv.FormatInt(time.Now().UnixNano(), 36) + ".tmp"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpegBin, build(src, tmp)...)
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
	ffprobeBin, err := ResolveFFprobeBinary()
	if err != nil {
		return 0, 0
	}
	out, err := exec.Command(ffprobeBin, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height:stream_tags=rotate:stream_side_data=rotation", "-of", "csv=p=0:s=x", src).Output()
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

func fileNonEmpty(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir() && st.Size() > 0
}

// HasCachedMedia reports whether transcoded audio/video cache already exists on disk for src.
func HasCachedMedia(src string, isVideo bool, aspect string) bool {
	if strings.TrimSpace(src) == "" {
		return false
	}
	if isVideo {
		w, h := resolveVideoSize(src, aspect)
		if p, err := mediaCachePath(src, "vid"+strconv.Itoa(w)+"x"+strconv.Itoa(h), "h264"); err == nil && fileNonEmpty(p) {
			return true
		}
		return false
	}
	if p, err := mediaCachePath(src, "aud", "ogg"); err == nil && fileNonEmpty(p) {
		return true
	}
	return false
}

func isNoAudioStreamErr(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "does not contain any stream") ||
		strings.Contains(lower, "matches no streams") ||
		strings.Contains(lower, "output file does not contain any stream")
}

// WarmMediaCacheFileSync builds audio and video caches for src and waits until complete or ctx cancels.
func WarmMediaCacheFileSync(ctx context.Context, src string, isVideo bool, aspect string) (audioCachePath, videoCachePath string, err error) {
	if _, err := ResolveFFmpegBinary(); err != nil {
		return "", "", err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	type res struct {
		path string
		err  error
	}
	audCh := make(chan res, 1)
	go func() {
		p, e := ensureAudioCache(src)
		audCh <- res{path: p, err: e}
	}()

	var vidCh chan res
	if isVideo {
		vidCh = make(chan res, 1)
		go func() {
			p, e := ensureVideoCache(src, aspect)
			vidCh <- res{path: p, err: e}
		}()
	}

	var audRes, vidRes res
	audDone := false
	vidDone := !isVideo
	for !audDone || !vidDone {
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case r := <-audCh:
			audRes = r
			audDone = true
		case r := <-vidCh:
			vidRes = r
			vidDone = true
		}
	}

	if isVideo && vidRes.err != nil {
		return audRes.path, "", vidRes.err
	}
	if audRes.err != nil && !isNoAudioStreamErr(audRes.err) {
		if !isVideo {
			return "", "", audRes.err
		}
		// Even for video calls, silent clips without an audio track can still play video cleanly.
		return "", vidRes.path, nil
	}
	return audRes.path, vidRes.path, nil
}

// PurgeMediaCache deletes any pre-transcoded temp cache artifacts generated for src.
// Callers must invoke this before removing src from disk so file stats match the cache hash.
func PurgeMediaCache(src string) {
	if strings.TrimSpace(src) == "" {
		return
	}
	specs := []struct {
		kind string
		ext  string
	}{
		{kind: "aud", ext: "ogg"},
		{kind: "vid848x480", ext: "h264"},
		{kind: "vid480x848", ext: "h264"},
	}
	for _, spec := range specs {
		out, err := mediaCachePath(src, spec.kind, spec.ext)
		if err != nil {
			continue
		}
		mediaCacheMu.Lock()
		delete(mediaCacheJobs, out)
		mediaCacheMu.Unlock()
		_ = os.Remove(out)
	}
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
