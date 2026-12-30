package builtin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
)

type repoDepotConfig struct {
	Problems bool `yaml:"problems"`
	Updates  bool `yaml:"updates"`
	Done     bool `yaml:"done"`
	News     bool `yaml:"news"`
	Priority int  `yaml:"priority"`
}

type repoDepotEvent struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Link    string `json:"link"`
	Event   string `json:"event"`
	App     string `json:"app"`
	Time    string `json:"time"`
}

type repoDepotState struct {
	Recent []pastEvent `json:"recent"`
}

type repoDepot struct {
	*host
	mu    sync.Mutex
	conf  repoDepotConfig
	state repoDepotState
}

func newRepoDepot(h *host) worker { return &repoDepot{host: h} }

func (r *repoDepot) defaults() any {
	return &repoDepotConfig{Problems: true, Updates: true, Done: true, News: true, Priority: priorityProblem}
}

func (r *repoDepot) panel() compat.Panel {
	return compat.Panel{
		Steps: []string{
			"In Repo Depot, open Settings and then Notifications.",
			"Paste the private address from this page as the webhook, and choose the JSON format.",
			"Send a test from there. It shows up below and in your messages.",
		},
		Fields: []compat.Field{
			{Key: "problems", Label: "Problems", Type: compat.FieldSwitch, Help: "Apps that stopped, machines that went offline, and failed installs, updates or backups."},
			{Key: "updates", Label: "Updates that are ready", Type: compat.FieldSwitch},
			{Key: "done", Label: "Finished work", Type: compat.FieldSwitch, Help: "Installed, updated, restored or removed, and machines that are back online."},
			{Key: "news", Label: "News about your own repositories", Type: compat.FieldSwitch},
			priorityField(),
		},
	}
}

func (r *repoDepot) configure(config any) error {
	conf := *config.(*repoDepotConfig)
	if err := checkPriority(conf.Priority); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conf = conf
	return nil
}

func (r *repoDepot) start() {
	var state repoDepotState
	r.load(&state)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state = state
}

func (r *repoDepot) receive(ctx *gin.Context) {
	body, ok := eventBody(ctx)
	if !ok {
		return
	}
	var event repoDepotEvent
	if err := json.Unmarshal(body, &event); err != nil || strings.TrimSpace(event.Title) == "" {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("choose the JSON format in Repo Depot"))
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	wanted, priority, tone := true, priorityInfo, compat.ToneOK
	switch event.Event {
	case "warning", "x":
		wanted, priority, tone = r.conf.Problems, r.conf.Priority, compat.ToneProblem
	case "package":
		wanted, priority, tone = r.conf.Updates, priorityNotice, compat.ToneWaiting
	case "white_check_mark", "wastebasket":
		wanted = r.conf.Done
	case "star":
		wanted = r.conf.News
	}
	title, app := shorten(event.Title, 200), shorten(event.App, 100)
	if wanted {
		if r.notify(ctx.Request.Context(), compat.Message{
			Title: title, Message: shorten(event.Message, 4000), Priority: priority,
			Extras: extras(event.Link, "Open Repo Depot"),
		}) != nil {
			ctx.AbortWithError(http.StatusServiceUnavailable, errors.New("the event could not be delivered"))
			return
		}
	}
	r.state.Recent = remember(r.state.Recent, pastEvent{At: r.now(), Tone: tone, Title: title, From: app}, eventsKept)
	r.save(r.state)
	ctx.Status(http.StatusNoContent)
}

func (r *repoDepot) status() compat.Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.state.Recent) == 0 {
		return compat.Status{Tone: compat.ToneWaiting, Text: "Waiting for the first event"}
	}
	now := r.now()
	last := r.state.Recent[len(r.state.Recent)-1]
	return compat.Status{Tone: compat.ToneOK, Text: "Last event " + span(now.Sub(last.At)) + " ago", Items: recentItems(r.state.Recent, now)}
}
