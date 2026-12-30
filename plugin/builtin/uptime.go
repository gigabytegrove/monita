package builtin

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
)

type uptimeCheck struct {
	Name       string `yaml:"name"`
	Address    string `yaml:"address"`
	SelfSigned bool   `yaml:"self_signed"`
}

type uptimeConfig struct {
	Checks   []uptimeCheck `yaml:"checks"`
	Every    int           `yaml:"every_seconds"`
	Timeout  int           `yaml:"timeout_seconds"`
	Failures int           `yaml:"failures"`
	Priority int           `yaml:"priority"`
}

type uptimeState struct {
	Down    bool      `json:"down"`
	Fails   int       `json:"fails"`
	Since   time.Time `json:"since"`
	Checked time.Time `json:"checked"`
	Took    int64     `json:"took"`
	Problem string    `json:"problem"`
}

type uptime struct {
	*host
	mu    sync.Mutex
	conf  uptimeConfig
	state map[string]uptimeState
}

func newUptime(h *host) worker { return &uptime{host: h, state: map[string]uptimeState{}} }

func (u *uptime) defaults() any {
	return &uptimeConfig{Checks: []uptimeCheck{}, Every: 60, Timeout: 10, Failures: 2, Priority: priorityProblem}
}

func (u *uptime) panel() compat.Panel {
	return compat.Panel{Fields: []compat.Field{
		{
			Key: "checks", Label: "What to check", Type: compat.FieldRows, AddLabel: "Add a check",
			Help: "Use a web address like https://example.com, or a server and port like 192.168.0.10:22.",
			Fields: []compat.Field{
				{Key: "name", Label: "Name", Type: compat.FieldText, Placeholder: "Home Assistant"},
				{Key: "address", Label: "Address", Type: compat.FieldText, Placeholder: "https://example.com"},
				{Key: "self_signed", Label: "Accept any certificate", Type: compat.FieldSwitch},
			},
		},
		{Key: "every_seconds", Label: "Seconds between checks", Type: compat.FieldNumber, Min: 20, Max: 86400},
		{Key: "timeout_seconds", Label: "Seconds to wait for an answer", Type: compat.FieldNumber, Min: 1, Max: 60},
		{Key: "failures", Label: "Failed checks before you are told", Type: compat.FieldNumber, Min: 1, Max: 20},
		priorityField(),
	}}
}

func isWeb(address string) bool {
	lower := strings.ToLower(address)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

func (u *uptime) configure(config any) error {
	conf := *config.(*uptimeConfig)
	checks := make([]uptimeCheck, 0, len(conf.Checks))
	seen := map[string]bool{}
	for _, check := range conf.Checks {
		check.Name, check.Address = strings.TrimSpace(check.Name), strings.TrimSpace(check.Address)
		if check.Name == "" && check.Address == "" {
			continue
		}
		if check.Address == "" {
			return fmt.Errorf("enter an address for %s", check.Name)
		}
		if isWeb(check.Address) {
			if parsed, err := url.Parse(check.Address); err != nil || parsed.Hostname() == "" {
				return fmt.Errorf("%s is not a web address", check.Address)
			}
		} else if hostname, port, err := net.SplitHostPort(check.Address); err != nil || hostname == "" || !isPort(port) {
			return fmt.Errorf("%s needs https:// in front, or a port at the end like example.com:22", check.Address)
		}
		if check.Name == "" {
			check.Name = check.Address
		}
		if seen[check.Address] {
			return fmt.Errorf("%s is in the list twice", check.Address)
		}
		seen[check.Address] = true
		checks = append(checks, check)
	}
	if len(checks) > 200 {
		return errors.New("no more than 200 checks are possible")
	}
	conf.Checks = checks
	if err := errors.Join(
		between(conf.Every, 20, 86400, "the seconds between checks"),
		between(conf.Timeout, 1, 60, "the seconds to wait"),
		between(conf.Failures, 1, 20, "the failed checks"),
		checkPriority(conf.Priority),
	); err != nil {
		return err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.conf = conf
	return nil
}

func isPort(value string) bool {
	port, err := strconv.Atoi(value)
	return err == nil && port > 0 && port < 65536
}

func (u *uptime) start() {
	state := map[string]uptimeState{}
	u.load(&state)
	u.mu.Lock()
	defer u.mu.Unlock()
	if state != nil {
		u.state = state
	}
}

func (u *uptime) every() time.Duration {
	u.mu.Lock()
	defer u.mu.Unlock()
	return time.Duration(u.conf.Every) * time.Second
}

func probe(ctx context.Context, check uptimeCheck, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if !isWeb(check.Address) {
		conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", check.Address)
		if err != nil {
			return err
		}
		return conn.Close()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, check.Address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", userAgent)
	client := &http.Client{Transport: &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DisableKeepAlives: true,
		ForceAttemptHTTP2: true,
		//nolint:gosec // Chosen per check for home servers with their own certificate. Nothing private is sent.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: check.SelfSigned},
	}}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_, _ = io.CopyN(io.Discard, response.Body, 4096)
	// A sign-in page that says "not signed in" is a working service.
	if response.StatusCode >= 400 && response.StatusCode != http.StatusUnauthorized && response.StatusCode != http.StatusForbidden {
		return httpStatusError(response.StatusCode)
	}
	return nil
}

func (u *uptime) run(ctx context.Context, _ bool) {
	u.mu.Lock()
	conf, before := u.conf, maps.Clone(u.state)
	u.mu.Unlock()

	problems, took := make([]error, len(conf.Checks)), make([]time.Duration, len(conf.Checks))
	inParallel(len(conf.Checks), func(index int) {
		began := time.Now()
		problems[index] = probe(ctx, conf.Checks[index], time.Duration(conf.Timeout)*time.Second)
		took[index] = time.Since(began)
	})
	if ctx.Err() != nil {
		return
	}

	now := u.now()
	after := make(map[string]uptimeState, len(conf.Checks))
	var down, up []uptimeCheck
	for index, check := range conf.Checks {
		state := before[check.Address]
		state.Checked, state.Took = now, took[index].Milliseconds()
		if problems[index] == nil {
			if state.Down {
				up = append(up, check)
			}
			state.Fails, state.Problem = 0, ""
		} else {
			if state.Fails == 0 && !state.Down {
				state.Since = now
			}
			state.Fails++
			state.Problem = reason(problems[index])
			if !state.Down && state.Fails >= conf.Failures {
				down = append(down, check)
			}
		}
		after[check.Address] = state
	}

	if len(down) > 0 && u.notify(ctx, downMessage(down, after, conf)) == nil {
		for _, check := range down {
			state := after[check.Address]
			state.Down = true
			after[check.Address] = state
		}
	}
	if len(up) > 0 && u.notify(ctx, upMessage(up, after, now)) == nil {
		for _, check := range up {
			state := after[check.Address]
			state.Down, state.Since = false, time.Time{}
			after[check.Address] = state
		}
	}

	u.mu.Lock()
	u.state = after
	u.mu.Unlock()
	u.save(after)
}

func downMessage(checks []uptimeCheck, state map[string]uptimeState, conf uptimeConfig) compat.Message {
	if len(checks) == 1 {
		check := checks[0]
		link := ""
		if isWeb(check.Address) {
			link = check.Address
		}
		return compat.Message{
			Title:    check.Name + " is down",
			Message:  state[check.Address].Problem + ".",
			Priority: conf.Priority,
			Extras:   extras(link, "Open", [2]string{"Address", check.Address}),
		}
	}
	lines := make([]string, 0, len(checks))
	for _, check := range checks {
		lines = append(lines, check.Name+": "+state[check.Address].Problem)
	}
	return compat.Message{
		Title:    fmt.Sprintf("%d services are down", len(checks)),
		Message:  strings.Join(lines, "\n"),
		Priority: conf.Priority,
	}
}

func upMessage(checks []uptimeCheck, state map[string]uptimeState, now time.Time) compat.Message {
	if len(checks) == 1 {
		return compat.Message{
			Title:    checks[0].Name + " is back",
			Message:  "It was down for " + span(now.Sub(state[checks[0].Address].Since)) + ".",
			Priority: priorityRecovered,
		}
	}
	lines := make([]string, 0, len(checks))
	for _, check := range checks {
		lines = append(lines, check.Name+": down for "+span(now.Sub(state[check.Address].Since)))
	}
	return compat.Message{
		Title:    fmt.Sprintf("%d services are back", len(checks)),
		Message:  strings.Join(lines, "\n"),
		Priority: priorityRecovered,
	}
}

func (u *uptime) status() compat.Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.conf.Checks) == 0 {
		return compat.Status{Tone: compat.ToneWaiting, Text: "Add something to check"}
	}
	result := compat.Status{Tone: compat.ToneOK}
	answering, waiting := 0, 0
	for _, check := range u.conf.Checks {
		state, known := u.state[check.Address]
		item := compat.StatusItem{Title: check.Name, Tone: compat.ToneOK}
		switch {
		case !known || state.Checked.IsZero():
			item.Tone, item.Detail = compat.ToneWaiting, "Not checked yet"
			waiting++
		case state.Down:
			item.Tone, item.Detail = compat.ToneProblem, state.Problem+", down for "+span(u.now().Sub(state.Since))
		case state.Fails > 0:
			item.Tone, item.Detail = compat.ToneWaiting, state.Problem+", checking again"
		default:
			item.Detail = fmt.Sprintf("Answered in %d ms", state.Took)
			answering++
		}
		if item.Tone == compat.ToneProblem {
			result.Tone = compat.ToneProblem
		}
		result.Items = append(result.Items, item)
	}
	if waiting == len(u.conf.Checks) {
		result.Tone, result.Text = compat.ToneWaiting, "Checking"
	} else {
		result.Text = fmt.Sprintf("%d of %d answering", answering, len(u.conf.Checks))
	}
	return result
}
