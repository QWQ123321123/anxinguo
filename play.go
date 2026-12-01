package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/plugins/videoplayer"
	"github.com/egoist/mygo/ui"

	"anxinguo/internal/cenc"
)

// playState is what the player shows over the picture.
type playState int

const (
	playPreparing playState = iota // resolving the episode's stream
	playReady                      // the video is in the player
	playFailed
)

// preparedSource is an episode's local proxy URL, kept for a prefetched
// next episode and for a quick replay. It is main-thread state.
type preparedSource struct {
	src     string
	token   string
	dur     time.Duration
	at      time.Time
	expires time.Time // the CDN URLs' expiry, when known
}

// usable reports whether the CDN URLs behind a prepared source are still
// likely to answer. Sources without a known expiry get a short grace.
func (s preparedSource) usable() bool {
	if !s.expires.IsZero() {
		return time.Now().Add(30 * time.Second).Before(s.expires)
	}
	return time.Since(s.at) < 45*time.Second
}

// episodePreview is the page under the player during a swipe: the episode
// a release goes to, with the cover the page shows while it loads. It is
// main-thread state.
type episodePreview struct {
	seriesID string
	number   int
	title    string
	cover    string
	dir      int // 1 for the next episode (page below), -1 for the previous
}

// playerState is the episode the player shows. It belongs to the
// main thread; the videoplayer's state arrives through update.
type playerState struct {
	seriesID string
	number   int
	start    float64 // where to start, in seconds
	gen      int     // tells this start from later ones
	pending  bool    // waits for the series to load

	state playState
	msg   string
	epID  string

	player *videoplayer.Player
	src    string // the local proxy URL the player reads

	pos, dur       time.Duration
	playing, ended bool
	videoW, videoH int
	stateAt        time.Time

	seeked      bool
	rateApplied bool
	controls    bool
	controlsAt  time.Time
	slider      float64
	seekAt      time.Time
	rate        float64
	swipe       ui.Point
	lastRecord  time.Time
	dmSent      bool

	// The vertical page transition: where the picture is going, the page
	// under it, and the episode kept on screen while the next one loads.
	slideTo     float32
	sliding     bool
	slideGen    int
	preview     *episodePreview
	pendingCard *episodePreview
}

// position is where the video is now, between the player's reports.
func (st *playerState) position() time.Duration {
	p := st.pos
	if st.playing && !st.stateAt.IsZero() {
		p += time.Since(st.stateAt)
		if st.dur > 0 && p > st.dur {
			p = st.dur
		}
	}
	return p
}

func (st *playerState) positionMS() int64 { return st.position().Milliseconds() }

// future is an episode's playback model being resolved, shared by the
// start of the episode and the prefetch before it.
type future struct {
	done chan struct{}
	pb   *model.Playback
	err  error
}

// resolve returns the episode's playback model, resolving it unless a
// prefetch did or is doing it.
func (a *app) resolve(ep model.Episode) *future {
	if f := a.futures[ep.ID]; f != nil {
		select {
		case <-f.done:
			if f.err == nil && !expired(f.pb) {
				return f
			}
		default:
			return f
		}
	}
	f := &future{done: make(chan struct{})}
	a.futures[ep.ID] = f
	go func() {
		defer close(f.done)
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		f.pb, f.err = a.client.ResolvePlayback(ctx, ep.ID, sdk.PlaybackOptions{})
		if errors.Is(f.err, sdk.ErrDRMProtected) && f.pb != nil {
			f.err = nil // ContentKey decrypts it
		}
	}()
	return f
}

// expired reports a model whose CDN URLs expire within a minute.
func expired(pb *model.Playback) bool {
	return pb == nil || pb.ExpiresAt > 0 && time.Unix(pb.ExpiresAt, 0).Before(time.Now().Add(time.Minute))
}

// play opens the player on episode n of the series, from start seconds in.
// It is a page of the main window, so Android's back returns to the page
// under it and no system toolbar sits over the picture.
func (a *app) play(seriesID string, n int, start float64) {
	a.gen++
	st := a.openPlayer()
	st.seriesID, st.number, st.start = seriesID, n, start
	st.gen, st.pending = a.gen, false
	st.state, st.msg, st.epID = playPreparing, "正在准备", ""
	st.ended = false
	a.destroyVideo(st)
	// Another season plays in the same place; a new one pushes a page.
	switch path := a.router.Path(); {
	case path == "/play/"+seriesID:
	case strings.HasPrefix(path, "/play/"):
		a.router.Replace("/play/" + seriesID)
	default:
		a.router.Push("/play/" + seriesID)
	}
	sp := a.seriesPage(seriesID)
	if sp.series == nil {
		st.pending = true // fillPending starts it
		a.updatePlayer(st, func() {})
		return
	}
	a.startEpisode(st, sp)
	a.updatePlayer(st, func() {})
}

// fillPending starts the episode that waited for its series.
func (a *app) fillPending(sp *seriesPage) {
	st := a.player
	if st != nil && st.pending && st.seriesID == sp.id {
		st.pending = false
		a.startEpisode(st, sp)
	}
}

// openPlayer returns the player's state, making it the first time.
func (a *app) openPlayer() *playerState {
	if a.player == nil {
		a.player = &playerState{controls: true, rate: 1}
	}
	return a.player
}

// closePlayerState lets go of the video when its page leaves.
func (a *app) closePlayerState() {
	if p := a.player; p != nil {
		a.destroyVideo(p)
	}
	a.player = nil
}

// updatePlayer brings a change to the player, which is a page of the main
// window, and redraws it.
func (a *app) updatePlayer(_ *playerState, fn func()) { a.update(fn) }

// leavePlayer goes back to the page the player was opened from.
func (a *app) leavePlayer() {
	if a.router.CanGoBack() {
		a.router.Back()
		return
	}
	a.router.Replace("/discover")
}

func (a *app) destroyVideo(st *playerState) {
	if st.player != nil {
		st.player.Destroy()
		st.player = nil
	}
	st.seeked = false
	st.rateApplied = false
	st.swipe = ui.Point{}
	st.sliding, st.slideTo, st.preview = false, 0, nil
	st.pos, st.dur = 0, 0
	st.playing, st.ended = false, false
	st.videoW, st.videoH = 0, 0
	st.dmSent = false
}

// startEpisode finds the episode and opens its stream, then starts the
// player.
func (a *app) startEpisode(st *playerState, sp *seriesPage) {
	ep, ok := sp.episode(st.number)
	if !ok {
		st.state, st.msg = playFailed, fmt.Sprintf("没有第 %d 集", st.number)
		st.pendingCard = nil
		return
	}
	if !ep.Playable {
		st.state, st.msg = playFailed, "这一集需要登录才能观看"
		st.pendingCard = nil
		return
	}
	if sp.series != nil && sp.series.Platform == model.PlatformUnknown {
		st.state, st.msg = playFailed, "这是小说或有声书，不能播放"
		st.pendingCard = nil
		return
	}
	if st.pendingCard != nil && (st.pendingCard.seriesID != sp.id || st.pendingCard.number != st.number) {
		st.pendingCard = nil
	}
	st.state, st.msg = playPreparing, "正在准备"
	st.epID = ep.ID
	a.recordWatch(sp, st.number, st.start, 0, false)
	if a.danmakuOn {
		a.loadDanmaku(sp.id, ep.ID)
	}
	gen := st.gen
	job := a.prepare(ep)
	go func() {
		<-job.done
		a.updatePlayer(st, func() {
			if a.player != st || st.gen != gen {
				return
			}
			if job.err != nil {
				st.state = playFailed
				st.msg = friendly(job.err)
				delete(a.futures, ep.ID)
				return
			}
			a.startVideo(st, job.src, job.dur)
		})
	}()
}

// startVideo puts the local proxy stream in the player, where it starts.
func (a *app) startVideo(st *playerState, src string, dur time.Duration) {
	a.destroyVideo(st)
	if dur > 0 {
		st.dur = dur
	}
	if a.win == nil {
		st.state, st.msg = playFailed, "窗口还没准备好"
		return
	}
	p, err := videoplayer.New(a.win, src, videoplayer.Options{AutoPlay: true})
	if err != nil {
		st.state = playFailed
		switch {
		case errors.Is(err, errors.ErrUnsupported):
			st.msg = "桌面预览不支持视频播放，请在 Android 上运行"
		default:
			st.msg = "无法创建播放器：" + err.Error()
		}
		return
	}
	st.player, st.src = p, src
	st.pendingCard = nil
	st.state = playReady
	st.playing = true
	st.stateAt = time.Now()
	p.OnState(func(s videoplayer.State) {
		a.updatePlayer(st, func() { a.onVideoState(st, s) })
	})
	if st.start > 0 {
		p.Seek(time.Duration(st.start * float64(time.Second)))
	}
	sp := a.series[st.seriesID]
	if sp != nil {
		a.prefetchNext(sp, st.number)
	}
}

// onVideoState hears what the player's video does.
func (a *app) onVideoState(st *playerState, s videoplayer.State) {
	if a.player != st || st.player == nil {
		return
	}
	st.pos = s.Position
	if s.Duration > 0 {
		st.dur = s.Duration
	}
	st.playing, st.videoW, st.videoH = s.Playing, s.Width, s.Height
	st.stateAt = time.Now()
	if s.Error != "" {
		// Let 重试 resolve again: the CDN URL behind the proxy may have
		// expired, or the error may be transient.
		delete(a.sources, st.epID)
		st.state, st.msg = playFailed, "视频播放失败："+s.Error
		return
	}
	if s.Ready && st.start > 0 && !st.seeked {
		st.seeked = true
		st.player.Seek(time.Duration(st.start * float64(time.Second)))
	}
	if s.Ready && !st.rateApplied {
		// The plugin keeps a rate only once it is prepared.
		st.rateApplied = true
		if st.rate > 0 && st.rate != 1 {
			st.player.SetRate(st.rate)
		}
	}
	sp := a.series[st.seriesID]
	if sp == nil {
		return
	}
	if s.Playing && time.Since(st.lastRecord) >= 3*time.Second {
		st.lastRecord = time.Now()
		a.recordWatch(sp, st.number, s.Position.Seconds(), s.Duration.Seconds(), false)
	}
	if s.Ended && !st.ended {
		st.ended = true
		a.recordWatch(sp, st.number, 0, 0, true)
		if id, n, ok := a.following(sp, st.number); ok {
			a.play(id, n, 0)
		}
	}
}

// step plays the episode d after the one playing, if there is one.
func (a *app) step(d int) {
	st := a.player
	if st == nil {
		return
	}
	sp := a.series[st.seriesID]
	if sp == nil {
		return
	}
	if d > 0 {
		if id, n, ok := a.following(sp, st.number); ok {
			a.play(id, n, 0)
		}
		return
	}
	if _, ok := sp.episode(st.number + d); ok {
		a.play(st.seriesID, st.number+d, 0)
	}
}

// recordWatch keeps where the viewer is in the series.
func (a *app) recordWatch(sp *seriesPage, n int, pos, dur float64, finished bool) {
	if sp == nil || sp.series == nil {
		return
	}
	w, _ := a.hist.get(sp.id)
	w.SeriesID, w.Title, w.Cover = sp.id, sp.series.Title, sp.series.CoverURL
	w.Episode, w.Position, w.Duration, w.Total = n, pos, dur, len(sp.episodes)
	if season := sp.seasonIndex(); season > 0 {
		w.Season = season
	}
	w.Finished = finished
	w.Want = false
	// The store writes snapshots in the background; copy the map so this
	// update cannot race that write or change a snapshot after the fact.
	eps := make(map[int]episodeWatch, len(w.Episodes)+1)
	for i, ew := range w.Episodes {
		eps[i] = ew
	}
	w.Episodes = eps
	e := w.Episodes[n]
	e.Position = pos
	if dur > 0 {
		e.Duration = dur // a start of the episode has no duration yet
	}
	if finished || dur > 0 && pos >= dur*0.98 {
		e.Finished = true
	}
	w.Episodes[n] = e
	if finished && w.Total > 0 && n >= w.Total {
		w.Done = true
	}
	watched := 0
	for _, ew := range w.Episodes {
		if ew.Finished {
			watched++
		}
	}
	if w.Total > 0 && watched >= w.Total {
		w.Done = true
	}
	a.hist.record(w)
}

// resumePoint is where to go on from: the series (this season or the
// next), the episode and the second.
func (a *app) resumePoint(sp *seriesPage) (id string, n int, start float64, label string) {
	w, ok := a.hist.get(sp.id)
	if !ok || w.Episode <= 0 || len(sp.episodes) == 0 {
		return sp.id, 1, 0, "播放第 1 集"
	}
	if w.Finished {
		if _, ok := sp.episode(w.Episode + 1); ok {
			return sp.id, w.Episode + 1, 0, fmt.Sprintf("播放第 %d 集", w.Episode+1)
		}
		if ns, ok := sp.nextSeason(); ok {
			return ns.SeriesID, 1, 0, "播放" + seasonLabel(ns)
		}
		return sp.id, 1, 0, "从头再看"
	}
	return sp.id, w.Episode, max(0, w.Position-3), fmt.Sprintf("继续看第 %d 集", w.Episode)
}

// prepareJob is one episode's stream lookup, shared by the player and the
// prefetch after it.
type prepareJob struct {
	done chan struct{}
	src  string
	dur  time.Duration
	err  error
}

// prepare registers the episode's stream in the local proxy, unless the
// same episode is already registered or on its way.
func (a *app) prepare(ep model.Episode) *prepareJob {
	if s, ok := a.sources[ep.ID]; ok && s.usable() && a.proxy != nil && a.proxy.has(s.token) {
		j := &prepareJob{done: make(chan struct{}), src: s.src, dur: s.dur}
		close(j.done)
		return j
	}
	if j := a.prepares[ep.ID]; j != nil {
		return j
	}
	if a.prepares == nil {
		a.prepares = map[string]*prepareJob{}
	}
	if a.sources == nil {
		a.sources = map[string]preparedSource{}
	}
	j := &prepareJob{done: make(chan struct{})}
	a.prepares[ep.ID] = j
	// Resolve on the main thread, where the futures map lives.
	f := a.resolve(ep)
	go func() {
		src, token, dur, err := a.prepareStream(context.Background(), ep, f)
		var expires time.Time
		if err == nil && f.pb != nil && f.pb.ExpiresAt > 0 {
			expires = time.Unix(f.pb.ExpiresAt, 0)
		}
		j.src, j.dur, j.err = src, dur, err
		a.update(func() {
			if err == nil {
				a.sources[ep.ID] = preparedSource{
					src: src, token: token, dur: dur, at: time.Now(), expires: expires,
				}
			}
			delete(a.prepares, ep.ID)
		})
		close(j.done)
	}()
	return j
}

// prepareStream resolves the episode, learns its CENC layout and registers
// a local URL the player can range-read.
func (a *app) prepareStream(ctx context.Context, ep model.Episode, f *future) (src, token string, dur time.Duration, err error) {
	select {
	case <-f.done:
	case <-ctx.Done():
		return "", "", 0, ctx.Err()
	}
	if f.err != nil {
		return "", "", 0, f.err
	}
	pb := f.pb
	if pb == nil {
		return "", "", 0, errors.New("没有播放信息")
	}
	s, err := pb.Select("")
	if err != nil {
		return "", "", 0, err
	}
	if s.HLS || s.Dash || pb.AudioURL != "" {
		return "", "", 0, errors.New("暂不支持这种视频格式")
	}
	var key []byte
	if pb.Protected || s.Protected {
		k, err := sdk.ContentKey(pb)
		if err != nil {
			return "", "", 0, err
		}
		if key, err = hex.DecodeString(k.Hex); err != nil {
			return "", "", 0, err
		}
	}
	if a.proxy == nil {
		return "", "", 0, errors.New("本地播放服务还没准备好")
	}
	urls := []string{s.URL}
	if s.BackupURL != "" && s.BackupURL != s.URL {
		urls = append(urls, s.BackupURL)
	}
	const probeLen = 64 << 10
	probe, total, err := fetchRange(ctx, urls[0], 0, probeLen-1)
	if err != nil && len(urls) > 1 {
		if p, t, e := fetchRange(ctx, urls[1], 0, probeLen-1); e == nil {
			urls[0], urls[1] = urls[1], urls[0]
			probe, total, err = p, t, nil
		}
	}
	if err != nil {
		return "", "", 0, err
	}
	var layout *cenc.Layout
	if key != nil {
		read := func(off, n int64) ([]byte, error) {
			if off >= 0 && off+n <= int64(len(probe)) {
				return probe[off : off+n], nil
			}
			b, _, err := fetchRange(ctx, urls[0], off, off+n-1)
			if err != nil && len(urls) > 1 {
				b, _, err = fetchRange(ctx, urls[1], off, off+n-1)
			}
			return b, err
		}
		layout, err = cenc.Open(read, total, key)
		if err != nil {
			return "", "", 0, err
		}
	}
	src, token = a.proxy.add(urls, total, layout)
	dur = ep.Duration
	if dur <= 0 && pb.DurationSeconds > 0 {
		dur = time.Duration(pb.DurationSeconds) * time.Second
	}
	return src, token, dur, nil
}

// prefetchNext prepares the next episode while this one plays.
func (a *app) prefetchNext(sp *seriesPage, n int) {
	if next, ok := sp.episode(n + 1); ok && next.Playable {
		a.prepare(next)
	} else if ns, ok := sp.nextSeason(); ok {
		a.seriesPage(ns.SeriesID)
	}
}

// cdnClient reads ranges of a file from the CDN.
var cdnClient = &http.Client{
	Transport: &http.Transport{ResponseHeaderTimeout: 20 * time.Second, MaxIdleConnsPerHost: 6},
}

// fetchRange reads bytes a to b of u, and the file's size.
func fetchRange(ctx context.Context, u string, a, b int64) ([]byte, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, b))
	resp, err := cdnClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("CDN 返回 %s", resp.Status)
	}
	total := resp.ContentLength
	if cr := resp.Header.Get("Content-Range"); cr != "" {
		if i := strings.LastIndexByte(cr, '/'); i >= 0 {
			total, _ = parseInt(cr[i+1:])
		}
	} else if resp.StatusCode == http.StatusPartialContent {
		return nil, 0, errors.New("CDN 没有给出文件大小")
	}
	if resp.StatusCode == http.StatusOK && a > 0 {
		if _, err := io.CopyN(io.Discard, resp.Body, a); err != nil {
			return nil, 0, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, b-a+1))
	if err != nil {
		return nil, 0, err
	}
	if total <= 0 {
		return nil, 0, errors.New("CDN 没有给出文件大小")
	}
	return data, total, nil
}

func parseInt(s string) (int64, error) {
	var n int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errors.New("bad number")
		}
		n = n*10 + int64(r-'0')
	}
	return n, nil
}
