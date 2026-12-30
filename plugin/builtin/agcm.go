package builtin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
)

const (
	agcmEvery    = time.Minute
	agcmFailures = 2
)

var agcmLevels = []string{"info", "warning", "error", "critical"}

// agcmClears names the event that ends a problem.
var agcmClears = map[string]string{
	"node.online": "node.offline", "quorum.restored": "quorum.lost",
	"dns.recovered": "dns.unhealthy", "resolver.recovered": "resolver.unhealthy",
}

type agcmConfig struct {
	Secret   string   `yaml:"secret"`
	Level    string   `yaml:"level"`
	Nodes    []string `yaml:"nodes"`
	Priority int      `yaml:"priority"`
}

type agcmEvent struct {
	ID        string `json:"id"`
	Event     string `json:"event"`
	Severity  string `json:"severity"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Cluster   string `json:"cluster"`
	Node      string `json:"node"`
	Subject   string `json:"subject"`
	Timestamp string `json:"timestamp"`
}

type agcmState struct {
	IDs    []string    `json:"ids"`
	Recent []pastEvent `json:"recent"`
	// Open holds problems the cluster has not reported as over.
	Open map[string]pastEvent `json:"open"`
	// Nodes holds what each address answered, empty when it is fine.
	Nodes map[string]string `json:"nodes"`
	Fails int               `json:"fails"`
	Gone  bool              `json:"gone"`
	Since time.Time         `json:"since"`
}

type agcm struct {
	*host
	client *http.Client
	mu     sync.Mutex
	conf   agcmConfig
	state  agcmState
}

func newAGCM(h *host) worker {
	return &agcm{host: h, client: &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			//nolint:gosec // Nodes start with their own certificate. Only the open health page is read.
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (a *agcm) defaults() any {
	return &agcmConfig{Level: "info", Nodes: []string{}, Priority: priorityProblem}
}

func (a *agcm) panel() compat.Panel {
	return compat.Panel{
		Steps: []string{
			"In AdGuard Cluster Manager, add a notification channel of the type Webhook.",
			"Paste the private address from this page as its URL.",
			"Make up a secret and enter the same one there and here. Monita then refuses events that are not from your cluster.",
		},
		Fields: []compat.Field{
			{Key: "secret", Label: "Secret", Type: compat.FieldSecret, Help: "The same secret as in the notification channel."},
			{Key: "level", Label: "Send me", Type: compat.FieldSelect, Options: []compat.Option{
				{Value: "info", Label: "Everything"},
				{Value: "warning", Label: "Warnings and worse"},
				{Value: "error", Label: "Errors and worse"},
				{Value: "critical", Label: "Critical only"},
			}},
			{
				Key: "nodes", Label: "Node addresses", Type: compat.FieldLines, Placeholder: "https://192.168.0.11:8443",
				Help: "Optional. Monita tells you when none of them answers, because then the cluster can't tell you itself.",
			},
			priorityField(),
		},
	}
}

func (a *agcm) configure(config any) error {
	conf := *config.(*agcmConfig)
	conf.Secret = strings.TrimSpace(conf.Secret)
	if !slices.Contains(agcmLevels, conf.Level) {
		return errors.New("choose which events you want")
	}
	nodes := []string{}
	for _, value := range cleanLines(conf.Nodes) {
		if !strings.Contains(value, "://") {
			value = "https://" + value
		}
		parsed, err := url.Parse(value)
		if err != nil || webLink(value) == "" {
			return fmt.Errorf("%s is not a node address", value)
		}
		if parsed.Port() == "" {
			parsed.Host += ":8443"
		}
		nodes = append(nodes, parsed.Scheme+"://"+parsed.Host)
	}
	conf.Nodes = cleanLines(nodes)
	if len(conf.Nodes) > 50 {
		return errors.New("no more than 50 nodes are possible")
	}
	if err := checkPriority(conf.Priority); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.conf = conf
	return nil
}

func (a *agcm) start() {
	var state agcmState
	a.load(&state)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state = state
}

func (a *agcm) priority(severity string, limit int) int {
	switch severity {
	case "critical":
		if limit >= priorityProblem {
			return min(limit+1, 10)
		}
		return limit
	case "error":
		return limit
	case "warning":
		return min(6, limit)
	}
	return min(priorityInfo, limit)
}

func validSignature(body []byte, header, secret string) bool {
	given, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(header), "sha256="))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(given, mac.Sum(nil))
}

func (a *agcm) receive(ctx *gin.Context) {
	body, ok := eventBody(ctx)
	if !ok {
		return
	}
	// One event at a time, so a repeated delivery is noticed.
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.conf.Secret != "" && !validSignature(body, ctx.GetHeader("X-AGCM-Signature"), a.conf.Secret) {
		ctx.AbortWithError(http.StatusUnauthorized, errors.New("the secret does not match"))
		return
	}
	var event agcmEvent
	if err := json.Unmarshal(body, &event); err != nil || strings.TrimSpace(event.Title) == "" {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("this is not an AdGuard Cluster Manager event"))
		return
	}
	if event.ID != "" && slices.Contains(a.state.IDs, event.ID) {
		ctx.Status(http.StatusNoContent)
		return
	}
	level := max(slices.Index(agcmLevels, strings.ToLower(event.Severity)), 0)
	severity := agcmLevels[level]
	title := shorten(event.Title, 200)

	if a.state.Open == nil {
		a.state.Open = map[string]pastEvent{}
	}
	about := event.Cluster + "|" + event.Subject
	ended := agcmClears[event.Event]
	_, wasOpen := a.state.Open[ended+"|"+about]

	// The end of a problem you were told about always comes through.
	if level >= slices.Index(agcmLevels, a.conf.Level) || (ended != "" && wasOpen) {
		priority := a.priority(severity, a.conf.Priority)
		if ended != "" {
			priority = priorityRecovered
		}
		text := shorten(event.Message, 2000)
		message := compat.Message{
			Title: title, Message: text, Priority: priority,
			Extras: extras("", "", [2]string{"Cluster", shorten(event.Cluster, 100)}, [2]string{"Node", shorten(event.Node, 100)}),
		}
		if a.notify(ctx.Request.Context(), message) != nil {
			// The cluster sends it again.
			ctx.AbortWithError(http.StatusServiceUnavailable, errors.New("the event could not be delivered"))
			return
		}
	}

	line := pastEvent{At: a.now(), Tone: compat.ToneOK, Title: title, From: shorten(event.Node, 100)}
	if level > 0 {
		line.Tone = compat.ToneProblem
	}
	if ended != "" {
		delete(a.state.Open, ended+"|"+about)
	}
	for _, start := range agcmClears {
		if start == event.Event && len(a.state.Open) < 200 {
			a.state.Open[start+"|"+about] = line
		}
	}
	a.state.Recent = remember(a.state.Recent, line, eventsKept)
	if event.ID != "" {
		a.state.IDs = remember(a.state.IDs, shorten(event.ID, 100), idsKept)
	}
	a.save(a.state)
	ctx.Status(http.StatusNoContent)
}

func (a *agcm) every() time.Duration { return agcmEvery }

func (a *agcm) run(ctx context.Context, _ bool) {
	a.mu.Lock()
	conf := a.conf
	a.mu.Unlock()

	problems := make([]string, len(conf.Nodes))
	inParallel(len(conf.Nodes), func(index int) {
		var answer struct {
			OK bool `json:"ok"`
		}
		if err := getJSON(ctx, a.client, conf.Nodes[index]+"/api/v1/health", &answer); err != nil {
			problems[index] = reason(err)
		} else if !answer.OK {
			problems[index] = "It is not AdGuard Cluster Manager"
		}
	})
	if ctx.Err() != nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	nodes := map[string]string{}
	answering := 0
	for index, node := range conf.Nodes {
		nodes[node] = problems[index]
		if problems[index] == "" {
			answering++
		}
	}
	if len(conf.Nodes) == 0 && len(a.state.Nodes) == 0 && !a.state.Gone {
		return
	}
	a.state.Nodes = nodes
	if len(conf.Nodes) > 0 && answering == 0 {
		if a.state.Fails == 0 {
			a.state.Since = now
		}
		a.state.Fails++
		if a.state.Fails >= agcmFailures && !a.state.Gone {
			a.state.Gone = a.notify(ctx, compat.Message{
				Title: "Your DNS cluster is not answering", Message: "None of its nodes can be reached. Names may not be found on your network.",
				Priority: a.priority("critical", conf.Priority),
			}) == nil
		}
	} else {
		if a.state.Gone && len(conf.Nodes) > 0 {
			_ = a.notify(ctx, compat.Message{
				Title: "Your DNS cluster is answering again", Message: "It did not answer for " + span(now.Sub(a.state.Since)) + ".", Priority: priorityRecovered,
			})
		}
		a.state.Fails, a.state.Gone = 0, false
	}
	a.save(a.state)
}

func (a *agcm) status() compat.Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := compat.Status{Tone: compat.ToneWaiting, Text: "Waiting for the first event"}
	bad := 0
	for _, node := range a.conf.Nodes {
		problem, checked := a.state.Nodes[node]
		item := compat.StatusItem{Tone: compat.ToneOK, Title: node, Detail: "Answering"}
		if !checked {
			item.Tone, item.Detail = compat.ToneWaiting, "Not checked yet"
		} else if problem != "" {
			item.Tone, item.Detail = compat.ToneProblem, problem
			bad++
		}
		result.Items = append(result.Items, item)
	}
	switch {
	case bad > 0:
		result.Tone, result.Text = compat.ToneProblem, fmt.Sprintf("%d of %d nodes answering", len(a.conf.Nodes)-bad, len(a.conf.Nodes))
	case len(a.state.Open) > 0:
		result.Tone, result.Text = compat.ToneProblem, plural(len(a.state.Open), "problem", "problems")+" not over yet"
	case len(a.state.Nodes) > 0 && len(a.conf.Nodes) > 0:
		result.Tone, result.Text = compat.ToneOK, "All nodes answering"
	case len(a.state.Recent) > 0:
		result.Tone, result.Text = compat.ToneOK, "Receiving events"
	}
	result.Items = append(result.Items, recentItems(a.state.Recent, a.now())...)
	return result
}
