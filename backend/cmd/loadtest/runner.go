package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	benchmarkEventPrefix = "[LOADTEST] "
	maxLinkPlayers       = 1000
	maxLinkHold          = 2 * time.Hour
	maxLinkSpread        = 10 * time.Minute
)

type options struct {
	targetURL                                              string
	wsURL, origin, eventID, module, pollURL, mediaURL      string
	registerURL, mode, output                              string
	players, question                                      int
	timeout, warmup, hold, pollInterval, spread            time.Duration
	maxBurst, maxJoinP95, maxPollP95, maxAckP95            time.Duration
	requireActive, jsonOutput, autoConfirmedFromLink       bool
}

type metric struct {
	Count    int     `json:"count"`
	Failures int     `json:"failures"`
	P50MS    float64 `json:"p50Ms"`
	P95MS    float64 `json:"p95Ms"`
	P99MS    float64 `json:"p99Ms"`
	MaxMS    float64 `json:"maxMs"`
}

func (s *sampleSet) metric() metric {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := metric{Count: len(s.values), Failures: s.failures}
	if len(s.values) == 0 {
		return m
	}
	v := append([]time.Duration(nil), s.values...)
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	p := func(q float64) float64 {
		return float64(v[int(math.Ceil(q*float64(len(v))))-1]) / float64(time.Millisecond)
	}
	m.P50MS, m.P95MS, m.P99MS, m.MaxMS = p(.50), p(.95), p(.99), p(1)
	return m
}

type report struct {
	StartedAt      time.Time `json:"startedAt"`
	Target         string    `json:"target"`
	EventID        string    `json:"eventId,omitempty"`
	Module         string    `json:"module"`
	Question       int       `json:"question"`
	RunID          string    `json:"runId,omitempty"`
	Mode           string    `json:"mode"`
	Players        int       `json:"players"`
	Joined         int       `json:"joined"`
	Sent           int       `json:"sent"`
	Acked          int       `json:"acked"`
	Observed       int       `json:"observed"`
	BurstMS        float64   `json:"burstMs"`
	ElapsedMS      float64   `json:"elapsedMs"`
	Disconnects    int       `json:"disconnects"`
	DroppedUpdates int64     `json:"generatorDroppedUpdates"`
	Joins          metric    `json:"joins"`
	Acks           metric    `json:"acks"`
	Polls          metric    `json:"polls"`
	Media          metric    `json:"media"`
	Passed         bool      `json:"passed"`
	Problems       []string  `json:"problems"`
}

func command() error {
	var o options
	flag.StringVar(&o.targetURL, "url", "", "single benchmark link copied from the Admin Benchmark page")
	flag.StringVar(&o.wsURL, "ws-url", "", "WebSocket URL (auto-derived when using a benchmark link)")
	flag.StringVar(&o.origin, "origin", "", "PUBLIC_BASE_URL; defaults to the HTTP equivalent of ws-url")
	flag.StringVar(&o.module, "module", "", "disposable test quiz module ID")
	flag.IntVar(&o.players, "players", 100, "simulated players")
	flag.IntVar(&o.question, "question", -1, "active question index (-1 auto-detects the currently active question)")
	flag.DurationVar(&o.timeout, "timeout", 15*time.Second, "join/request/burst timeout")
	flag.DurationVar(&o.warmup, "warmup", 2*time.Second, "settling period before answers")
	flag.DurationVar(&o.hold, "hold", 20*time.Second, "keep connections and polling alive after the burst (or in idle mode)")
	flag.DurationVar(&o.spread, "join-spread", 0, "spread joins over this duration; zero tests a simultaneous join storm")
	flag.StringVar(&o.pollURL, "poll-url", "", "event GET endpoint; {id} is replaced by the actual player's unique ID")
	flag.StringVar(&o.registerURL, "register-url", "", "participant join endpoint; inferred from poll-url when it contains {id}")
	flag.DurationVar(&o.pollInterval, "poll-interval", 3*time.Second, "poll interval per player")
	flag.StringVar(&o.mediaURL, "media-url", "", "optional existing image/media URL fetched once by every player")
	flag.StringVar(&o.mode, "mode", "burst", "burst or idle (connections/polling only)")
	flag.StringVar(&o.output, "output", "", "write a JSON report to this file")
	flag.BoolVar(&o.jsonOutput, "json", false, "print raw JSON report instead of the formatted summary table")
	flag.DurationVar(&o.maxBurst, "max-burst", 2*time.Second, "maximum time until observer sees all answers")
	flag.DurationVar(&o.maxAckP95, "max-ack-p95", time.Second, "maximum 95th percentile per-player answer:ack latency")
	flag.DurationVar(&o.maxJoinP95, "max-join-p95", 5*time.Second, "maximum 95th percentile join latency")
	flag.DurationVar(&o.maxPollP95, "max-poll-p95", time.Second, "maximum 95th percentile polling latency")
	flag.BoolVar(&o.requireActive, "require-active", true, "require question-active state (use false for an idle lobby test)")
	confirm := flag.String("confirm", "", "must equal "+confirmation+" (auto-verified for [LOADTEST] benchmark links)")
	flag.Parse()

	explicitFlags := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicitFlags[f.Name] = true })

	if o.targetURL == "" && flag.NArg() > 0 {
		o.targetURL = strings.TrimSpace(flag.Arg(0))
	}
	if o.targetURL == "" && o.wsURL == "" && o.module == "" {
		fmt.Print("Paste benchmark link from Admin UI: ")
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		o.targetURL = strings.TrimSpace(line)
		if o.targetURL == "" {
			return errors.New("no benchmark link provided; pass a benchmark URL or -ws-url/-module flags")
		}
	}

	if o.targetURL != "" {
		if err := o.applyTargetURL(o.targetURL, explicitFlags); err != nil {
			return err
		}
	}

	if err := o.validate(); err != nil {
		return err
	}

	if *confirm != confirmation {
		if o.autoConfirmedFromLink && o.eventID != "" {
			if err := verifyBenchmarkSandboxEvent(o.origin, o.eventID, o.timeout); err != nil {
				return fmt.Errorf("sandbox safety check failed (%w); pass -confirm %s only if you explicitly want to test a non-sandbox event", err, confirmation)
			}
		} else {
			return errors.New("use a [LOADTEST] benchmark link or pass -confirm " + confirmation)
		}
	}

	if !o.jsonOutput {
		fmt.Printf("\nRunning benchmark against %s\n", o.origin)
		fmt.Printf("  Mode: %s | Players: %d | Poll: %v | Media: %v | Hold: %s | Join spread: %s\n",
			o.mode, o.players, o.pollURL != "", o.mediaURL != "", o.hold, o.spread)
	}

	r := runLoad(o)
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if o.jsonOutput {
		fmt.Println(string(data))
	} else {
		fmt.Print(formatSummary(r))
	}
	if o.output != "" {
		if err := os.WriteFile(o.output, append(data, '\n'), 0600); err != nil {
			return err
		}
		if !o.jsonOutput {
			fmt.Printf("JSON report written to %s\n", o.output)
		}
	}
	if !r.Passed {
		return errors.New("load test FAILED; see problems above")
	}
	return nil
}

func (o *options) applyTargetURL(raw string, explicit map[string]bool) error {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return errors.New("benchmark link must be a valid http(s) URL from the Admin Benchmark page")
	}
	q := u.Query()
	eventID := strings.TrimSpace(q.Get("event"))
	moduleID := strings.TrimSpace(q.Get("module"))
	if eventID == "" || moduleID == "" {
		return errors.New("benchmark link is missing required event or module query parameters")
	}

	baseOrigin := u.Scheme + "://" + u.Host
	wsScheme := "ws"
	if u.Scheme == "https" {
		wsScheme = "wss"
	}

	o.eventID = eventID
	o.autoConfirmedFromLink = true
	if !explicit["ws-url"] {
		o.wsURL = wsScheme + "://" + u.Host + "/ws"
	}
	if !explicit["origin"] {
		o.origin = baseOrigin
	}
	if !explicit["module"] {
		o.module = moduleID
	}
	if !explicit["poll-url"] {
		if q.Get("poll") != "0" && q.Get("poll") != "false" {
			o.pollURL = fmt.Sprintf("%s/events/%s?userId={id}", baseOrigin, url.PathEscape(eventID))
		}
	}
	if !explicit["register-url"] {
		o.registerURL = fmt.Sprintf("%s/events/%s/participants/join", baseOrigin, url.PathEscape(eventID))
	}
	if !explicit["media-url"] {
		if mediaID := strings.TrimSpace(q.Get("media")); mediaID != "" && mediaID != "0" {
			o.mediaURL = fmt.Sprintf("%s/media/%s/file", baseOrigin, url.PathEscape(mediaID))
		}
	}
	if !explicit["players"] {
		if pStr := strings.TrimSpace(q.Get("players")); pStr != "" {
			p, err := strconv.Atoi(pStr)
			if err != nil || p < 1 || p > maxLinkPlayers {
				return fmt.Errorf("benchmark link players must be between 1 and %d (override with -players if needed)", maxLinkPlayers)
			}
			o.players = p
		}
	}
	if !explicit["mode"] {
		if m := strings.TrimSpace(q.Get("mode")); m == "burst" || m == "idle" {
			o.mode = m
			if m == "idle" && !explicit["require-active"] {
				o.requireActive = false
			}
		}
	}
	if !explicit["hold"] {
		if hStr := strings.TrimSpace(q.Get("hold")); hStr != "" {
			d, err := time.ParseDuration(hStr)
			if err != nil || d < 0 || d > maxLinkHold {
				return fmt.Errorf("benchmark link hold must be between 0s and %s (override with -hold if needed)", maxLinkHold)
			}
			o.hold = d
		}
	}
	if !explicit["join-spread"] {
		if sStr := strings.TrimSpace(q.Get("spread")); sStr != "" {
			d, err := time.ParseDuration(sStr)
			if err != nil || d < 0 || d > maxLinkSpread {
				return fmt.Errorf("benchmark link spread must be between 0s and %s (override with -join-spread if needed)", maxLinkSpread)
			}
			o.spread = d
		}
	}
	if !explicit["question"] {
		if qStr := strings.TrimSpace(q.Get("question")); qStr != "" {
			if idx, err := strconv.Atoi(qStr); err == nil && idx >= 0 {
				o.question = idx
			}
		}
	}
	return nil
}

func verifyBenchmarkSandboxEvent(origin, eventID string, timeout time.Duration) error {
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	endpoint := fmt.Sprintf("%s/events/%s", strings.TrimRight(origin, "/"), url.PathEscape(eventID))
	resp, err := client.Get(endpoint)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s returned HTTP %d", endpoint, resp.StatusCode)
	}
	var ev struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		IsActive bool   `json:"isActive"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024)).Decode(&ev); err != nil {
		return err
	}
	if !strings.HasPrefix(ev.Name, benchmarkEventPrefix) {
		return fmt.Errorf("event %q is not marked with %q", ev.Name, benchmarkEventPrefix)
	}
	return nil
}

func (o *options) validate() error {
	u, err := url.Parse(o.wsURL)
	if err != nil || u.Host == "" || (u.Scheme != "ws" && u.Scheme != "wss") || u.User != nil || u.RawQuery != "" {
		return errors.New("ws-url must be a ws/wss URL without credentials or query parameters")
	}
	if o.origin == "" {
		scheme := "http"
		if u.Scheme == "wss" {
			scheme = "https"
		}
		o.origin = scheme + "://" + u.Host
	}
	if o.module == "" || o.players < 1 || o.question < -1 || (o.mode != "burst" && o.mode != "idle") {
		return errors.New("provide a module, positive players, question >= -1 and mode burst/idle")
	}
	if o.maxAckP95 == 0 {
		o.maxAckP95 = time.Second
	}
	if o.timeout <= 0 || o.pollInterval <= 0 || o.warmup < 0 || o.hold < 0 || o.spread < 0 || o.maxBurst <= 0 || o.maxJoinP95 <= 0 || o.maxPollP95 <= 0 || o.maxAckP95 <= 0 {
		return errors.New("timeouts, polling interval and latency limits must be positive; warmup/hold/join-spread must be nonnegative")
	}
	if strings.Contains(o.pollURL, "{id}") && o.registerURL == "" {
		poll, err := url.Parse(o.pollURL)
		if err != nil || !strings.Contains(poll.Path, "/events/") || poll.Query().Get("userId") != "{id}" {
			return errors.New("personal polling requires an /events/EVENT_ID?userId={id} URL or an explicit register-url")
		}
		poll.Path = strings.TrimRight(poll.Path, "/") + "/participants/join"
		poll.RawQuery = ""
		o.registerURL = poll.String()
	}
	for _, value := range []string{o.pollURL, o.mediaURL, o.registerURL} {
		if value == "" {
			continue
		}
		u, err := url.Parse(value)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			return errors.New("poll-url and media-url must be HTTP(S) URLs without embedded credentials")
		}
	}
	return nil
}

type quizSnapshot struct {
	State         string `json:"state"`
	CurrentIndex  int    `json:"currentIndex"`
	RunID         string `json:"runId"`
	AnsweredCount int    `json:"answeredCount"`
	PlayerSignals []struct {
		QuestionIndex int `json:"questionIndex"`
	} `json:"playerSignals"`
	QuestionWindows []struct {
		EndTime int64 `json:"endTime"`
	} `json:"questionWindows"`
}

func observerSnapshot(c *client, module string, timeout time.Duration) (*quizSnapshot, error) {
	if err := c.send("projector:join", map[string]any{"moduleId": module}); err != nil {
		return nil, err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var observedRunID string
	for {
		select {
		case <-timer.C:
			return nil, errors.New("observer snapshot timed out; check -origin against PUBLIC_BASE_URL")
		case msg, ok := <-c.messages:
			if !ok {
				return nil, errors.New("observer disconnected")
			}
			if msg.Type == "cmd:state" {
				var cs struct {
					RunID string `json:"runId"`
				}
				if json.Unmarshal(msg.Payload, &cs) == nil && cs.RunID != "" {
					observedRunID = cs.RunID
				}
				continue
			}
			if msg.Type != "state:update" {
				continue
			}
			var s quizSnapshot
			if err := json.Unmarshal(msg.Payload, &s); err != nil {
				return nil, err
			}
			if s.RunID == "" {
				s.RunID = observedRunID
			}
			return &s, nil
		}
	}
}

func waitForAnswerAck(c *client, submissionID string, question int, timeout time.Duration) (bool, string, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return false, "timeout", errors.New("timed out waiting for answer:ack")
		case msg, ok := <-c.messages:
			if !ok {
				return false, "disconnected", errors.New("connection closed before answer:ack")
			}
			if msg.Type == "cmd:error" {
				var errPayload struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				}
				_ = json.Unmarshal(msg.Payload, &errPayload)
				return false, errPayload.Code, fmt.Errorf("server error: %s", errPayload.Code)
			}
			if msg.Type != "answer:ack" {
				continue
			}
			var ack struct {
				SubmissionID  string `json:"submissionId"`
				QuestionIndex int    `json:"questionIndex"`
				Accepted      bool   `json:"accepted"`
				Reason        string `json:"reason"`
			}
			if err := json.Unmarshal(msg.Payload, &ack); err != nil {
				continue
			}
			if ack.QuestionIndex != question {
				continue
			}
			if submissionID != "" && ack.SubmissionID != "" && ack.SubmissionID != submissionID {
				continue
			}
			return ack.Accepted, ack.Reason, nil
		}
	}
}

func runLoad(o options) (r report) {
	started := time.Now()
	r = report{
		StartedAt: started.UTC(),
		Target:    o.wsURL,
		EventID:   o.eventID,
		Module:    o.module,
		Question:  o.question,
		Mode:      o.mode,
		Players:   o.players,
		Problems:  []string{},
	}
	var joins, acks, polls, media sampleSet
	defer func() {
		r.ElapsedMS = float64(time.Since(started)) / float64(time.Millisecond)
		r.Joins, r.Acks, r.Polls, r.Media = joins.metric(), acks.metric(), polls.metric(), media.metric()
		if r.Joined != o.players || r.Joins.Failures > 0 {
			r.Problems = append(r.Problems, "not all players joined")
		}
		if r.Joins.P95MS > float64(o.maxJoinP95)/float64(time.Millisecond) {
			r.Problems = append(r.Problems, "join p95 exceeded limit")
		}
		if o.mode == "burst" && r.Joined > 0 {
			if r.Acks.Failures > 0 || r.Acked != o.players {
				r.Problems = append(r.Problems, fmt.Sprintf("not all players received accepted answer:ack (%d/%d)", r.Acked, o.players))
			}
			if r.Acks.P95MS > float64(o.maxAckP95)/float64(time.Millisecond) {
				r.Problems = append(r.Problems, "answer:ack p95 exceeded limit")
			}
		}
		if r.Polls.Failures > 0 || r.Media.Failures > 0 {
			r.Problems = append(r.Problems, "HTTP request failures")
		}
		if o.pollURL != "" && r.Joined > 0 && r.Polls.Count == 0 {
			r.Problems = append(r.Problems, "no successful polling samples")
		}
		if r.Polls.P95MS > float64(o.maxPollP95)/float64(time.Millisecond) {
			r.Problems = append(r.Problems, "poll p95 exceeded limit")
		}
		if r.Disconnects > 0 || r.DroppedUpdates > 0 {
			r.Problems = append(r.Problems, "connections lost or load generator dropped updates")
		}
		r.Passed = len(r.Problems) == 0
	}()
	observer, err := newClient(o.wsURL, o.origin, o.timeout)
	if err != nil {
		r.Problems = append(r.Problems, "observer connection: "+err.Error())
		return
	}
	defer observer.close()
	snapshot, err := observerSnapshot(observer, o.module, o.timeout)
	if err != nil {
		r.Problems = append(r.Problems, err.Error())
		return
	}

	targetQuestion := o.question
	if targetQuestion < 0 {
		targetQuestion = snapshot.CurrentIndex
	}
	r.Question = targetQuestion
	r.RunID = snapshot.RunID

	if (o.requireActive || o.mode == "burst") && (snapshot.State != "question-active" || snapshot.CurrentIndex != targetQuestion) {
		r.Problems = append(r.Problems, fmt.Sprintf("quiz must be in question-active on question %d (current state=%q, index=%d)", targetQuestion, snapshot.State, snapshot.CurrentIndex))
		return
	}
	if o.mode == "burst" {
		if len(snapshot.QuestionWindows) <= targetQuestion || time.Until(time.Unix(snapshot.QuestionWindows[targetQuestion].EndTime, 0)) < o.timeout+o.warmup+o.spread {
			r.Problems = append(r.Problems, "question scoring window is too short; reset & restart the benchmark sandbox")
			return
		}
		if snapshot.AnsweredCount > 0 {
			r.Problems = append(r.Problems, "question already has answers; click Next Question or Reset & Restart in Admin Benchmark")
			return
		}
		for _, signal := range snapshot.PlayerSignals {
			if signal.QuestionIndex == targetQuestion {
				r.Problems = append(r.Problems, "question already has answers; click Next Question or Reset & Restart in Admin Benchmark")
				return
			}
		}
	}
	type entrant struct {
		id string
		c  *client
	}
	entrants := make([]entrant, o.players)
	runTag := fmt.Sprintf("loadtest-%d", time.Now().UnixNano())
	registrationClient := &http.Client{Timeout: o.timeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	var wg sync.WaitGroup
	for i := range entrants {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if o.spread > 0 {
				time.Sleep(time.Duration(int64(o.spread) * int64(i) / int64(o.players)))
			}
			id := fmt.Sprintf("%s-%03d", runTag, i)
			secret := ""
			joinStart := time.Now()
			if o.registerURL != "" {
				var err error
				id, secret, err = registerParticipant(registrationClient, o.registerURL, id)
				if err != nil {
					joins.fail()
					return
				}
			}
			c, elapsed, err := joinPlayer(o.wsURL, o.origin, o.module, id, secret, o.timeout)
			if err != nil {
				joins.fail()
				return
			}
			entrants[i] = entrant{id, c}
			if o.registerURL != "" {
				elapsed = time.Since(joinStart)
			}
			joins.add(elapsed)
		}(i)
	}
	wg.Wait()
	active := []entrant{}
	for _, e := range entrants {
		if e.c != nil {
			active = append(active, e)
			defer e.c.close()
		}
	}
	r.Joined = len(active)
	if len(active) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	transport := &http.Transport{MaxIdleConns: o.players * 2, MaxIdleConnsPerHost: o.players * 2}
	defer transport.CloseIdleConnections()
	httpClient := &http.Client{Timeout: o.timeout, Transport: transport, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	var pollWG sync.WaitGroup
	defer func() { cancel(); pollWG.Wait() }()
	maxStagger := o.pollInterval
	if maxStagger > time.Second {
		maxStagger = time.Second
	}
	for idx, e := range active {
		if o.pollURL != "" {
			pollWG.Add(1)
			stagger := time.Duration(int64(maxStagger) * int64(idx) / int64(len(active)))
			go func(e entrant, stagger time.Duration) {
				defer pollWG.Done()
				if stagger > 0 {
					staggerTimer := time.NewTimer(stagger)
					select {
					case <-ctx.Done():
						staggerTimer.Stop()
						return
					case <-staggerTimer.C:
					}
				}
				ticker := time.NewTicker(o.pollInterval)
				defer ticker.Stop()
				for {
					requestSample(ctx, httpClient, strings.ReplaceAll(o.pollURL, "{id}", e.id), &polls)
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
					}
				}
			}(e, stagger)
		}
		if o.mediaURL != "" {
			wg.Add(1)
			go func() { defer wg.Done(); requestSample(ctx, httpClient, o.mediaURL, &media) }()
		}
	}
	wg.Wait()
	time.Sleep(o.warmup)
	if o.mode == "burst" {
		start := time.Now()
		var sent, acked atomic.Int64
		var ackWG sync.WaitGroup
		for _, e := range active {
			ackWG.Add(1)
			go func(c *client) {
				defer ackWG.Done()
				subID := uuid.NewString()
				payload := map[string]any{
					"questionIndex": targetQuestion,
					"answerIndex":   0,
					"submissionId":  subID,
					"timeSpent":     1000,
				}
				if snapshot.RunID != "" {
					payload["runId"] = snapshot.RunID
				}
				sendTime := time.Now()
				if err := c.send("player:signal", payload); err != nil {
					acks.fail()
					return
				}
				sent.Add(1)
				accepted, _, ackErr := waitForAnswerAck(c, subID, targetQuestion, o.timeout)
				if ackErr != nil || !accepted {
					acks.fail()
					return
				}
				acks.add(time.Since(sendTime))
				acked.Add(1)
			}(e.c)
		}
		observed, obsErr := observeBurst(observer, targetQuestion, len(active), o.timeout)
		burstElapsed := time.Since(start)
		ackWG.Wait()
		r.Sent = int(sent.Load())
		r.Acked = int(acked.Load())
		r.Observed = observed
		r.BurstMS = float64(burstElapsed) / float64(time.Millisecond)
		if obsErr != nil || r.Sent != o.players || r.Observed != o.players {
			r.Problems = append(r.Problems, "answer burst incomplete (question may have expired)")
		}
		if burstElapsed > o.maxBurst {
			r.Problems = append(r.Problems, "answer burst exceeded latency limit")
		}
	}
	timer := time.NewTimer(o.hold)
	defer timer.Stop()
hold:
	for {
		select {
		case <-timer.C:
			break hold
		case _, ok := <-observer.messages:
			if !ok {
				break hold
			}
		}
	}
	for _, e := range active {
		r.DroppedUpdates += e.c.dropped.Load()
		select {
		case <-e.c.done:
			r.Disconnects++
		default:
		}
	}
	r.DroppedUpdates += observer.dropped.Load()
	select {
	case <-observer.done:
		r.Disconnects++
	default:
	}
	return
}

func formatSummary(r report) string {
	var b strings.Builder
	verdict := "PASS"
	if !r.Passed {
		verdict = "FAIL"
	}
	fmt.Fprintf(&b, "\n============================================================\n")
	fmt.Fprintf(&b, "  BENCHMARK RESULT: %s\n", verdict)
	fmt.Fprintf(&b, "============================================================\n")
	fmt.Fprintf(&b, "  Target:      %s\n", r.Target)
	if r.EventID != "" {
		fmt.Fprintf(&b, "  Event / Mod: %s / %s (Q%d)\n", r.EventID, r.Module, r.Question+1)
	} else {
		fmt.Fprintf(&b, "  Module:      %s (Q%d)\n", r.Module, r.Question+1)
	}
	fmt.Fprintf(&b, "  Players:     %d joined / %d requested (%s)\n", r.Joined, r.Players, r.Mode)
	if r.Mode == "burst" {
		if r.Observed < r.Players {
			fmt.Fprintf(&b, "  Burst:       %d sent | %d acked | %d observed (incomplete / timed out after %.1f ms)\n", r.Sent, r.Acked, r.Observed, r.BurstMS)
		} else {
			fmt.Fprintf(&b, "  Burst:       %d sent | %d acked | %d observed in %.1f ms\n", r.Sent, r.Acked, r.Observed, r.BurstMS)
		}
	}
	fmt.Fprintf(&b, "  Stability:   %d disconnects | %d dropped updates | %.1f s total\n", r.Disconnects, r.DroppedUpdates, r.ElapsedMS/1000.0)
	fmt.Fprintf(&b, "------------------------------------------------------------\n")
	fmt.Fprintf(&b, "  %-14s %6s %6s %9s %9s %9s %9s\n", "Metric", "OK", "Fail", "p50", "p95", "p99", "max")
	writeRow := func(label string, m metric) {
		if m.Count == 0 && m.Failures == 0 {
			return
		}
		fmt.Fprintf(&b, "  %-14s %6d %6d %7.1fms %7.1fms %7.1fms %7.1fms\n",
			label, m.Count, m.Failures, m.P50MS, m.P95MS, m.P99MS, m.MaxMS)
	}
	writeRow("Join", r.Joins)
	writeRow("Answer ACK", r.Acks)
	writeRow("Event Poll", r.Polls)
	writeRow("Media Fetch", r.Media)
	if len(r.Problems) > 0 {
		fmt.Fprintf(&b, "------------------------------------------------------------\n")
		fmt.Fprintf(&b, "  Problems:\n")
		for _, p := range r.Problems {
			fmt.Fprintf(&b, "    - %s\n", p)
		}
	}
	fmt.Fprintf(&b, "============================================================\n\n")
	return b.String()
}

func observeBurst(c *client, question, expected int, timeout time.Duration) (int, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	observed := 0
	for observed < expected {
		select {
		case <-timer.C:
			return observed, errors.New("answer observation timed out")
		case msg, ok := <-c.messages:
			if !ok {
				return observed, errors.New("observer disconnected")
			}
			var state struct {
				QuestionIndex int `json:"questionIndex"`
				AnsweredCount int `json:"answeredCount"`
			}
			if msg.Type == "sync:minimal" && json.Unmarshal(msg.Payload, &state) == nil && state.QuestionIndex == question && state.AnsweredCount > observed {
				observed = state.AnsweredCount
			}
		}
	}
	return observed, nil
}

func requestSample(ctx context.Context, client *http.Client, endpoint string, samples *sampleSet) {
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		samples.fail()
		return
	}
	response, err := client.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			samples.fail()
		}
		return
	}
	var readErr error
	if req.URL.Query().Get("userId") != "" {
		var event struct {
			ParticipantStatus json.RawMessage `json:"participantStatus"`
		}
		readErr = json.NewDecoder(io.LimitReader(response.Body, 32*1024*1024)).Decode(&event)
		if len(event.ParticipantStatus) == 0 || string(event.ParticipantStatus) == "null" {
			readErr = errors.New("personal event response omitted participantStatus")
		}
	}
	_, drainErr := io.Copy(io.Discard, response.Body)
	if drainErr != nil {
		readErr = drainErr
	}
	_ = response.Body.Close()
	if ctx.Err() != nil {
		return
	}
	if readErr != nil || response.StatusCode < 200 || response.StatusCode >= 300 || !validResponse(response.Header) {
		samples.fail()
		return
	}
	samples.add(time.Since(started))
}

func validResponse(headers http.Header) bool {
	contentType := headers.Get("Content-Type")
	if strings.Contains(contentType, "text/html") {
		return false
	}
	return contentType != ""
}

func registerParticipant(client *http.Client, endpoint, name string) (string, string, error) {
	body, _ := json.Marshal(map[string]string{"joinKey": name, "displayName": name})
	response, err := client.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return "", "", fmt.Errorf("participant registration: HTTP %d", response.StatusCode)
	}
	var p struct {
		ID         string `json:"id"`
		JoinSecret string `json:"joinSecret"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1024*1024)).Decode(&p); err != nil {
		return "", "", err
	}
	if p.ID == "" || p.JoinSecret == "" {
		return "", "", errors.New("participant registration returned no ID or secret")
	}
	return p.ID, p.JoinSecret, nil
}
