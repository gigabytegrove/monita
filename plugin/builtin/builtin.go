// Package builtin contains the plugins that ship with Monita. They are turned
// off until somebody turns them on.
package builtin

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const modulePrefix = "github.com/gigabytegrove/monita/plugin/builtin/"

// startDelay leaves room for the server to finish starting, and for a settings
// change that is still being stored.
var startDelay = 2 * time.Second

const (
	priorityInfo      = 3
	priorityRecovered = 4
	priorityNotice    = 5
	priorityProblem   = 8
)

// worker is the part that differs between the plugins.
type worker interface {
	defaults() any
	panel() compat.Panel
	// configure validates and applies a config made by defaults.
	configure(config any) error
	status() compat.Status
	// start restores the saved state. It is called each time the plugin is turned on.
	start()
}

// poller is a worker that checks something regularly.
type poller interface {
	every() time.Duration
	run(ctx context.Context, force bool)
}

// receiver is a worker that is told about events.
type receiver interface {
	receive(ctx *gin.Context)
}

type definition struct {
	key         string
	name        string
	description string
	website     string
	adminOnly   bool
	create      func(h *host) worker
}

// All returns every built-in plugin.
func All() []compat.Plugin {
	result := make([]compat.Plugin, 0, len(definitions))
	for _, item := range definitions {
		result = append(result, item)
	}
	return result
}

var definitions = []*definition{
	{
		key: "uptime", name: "Uptime", adminOnly: true,
		description: "Tells you when a website or server stops answering, and when it is back.",
		create:      newUptime,
	},
	{
		key: "certificates", name: "Certificates and domains", adminOnly: true,
		description: "Warns you before a certificate or a domain name runs out.",
		create:      newCertificates,
	},
	{
		key: "docker", name: "Docker watch", adminOnly: true,
		description: "Tells you when a container stops, becomes unhealthy, keeps restarting or has an update.",
		create:      newDocker,
	},
	{
		key: "weatherwire", name: "Weather Wire Network", website: "https://wwxnetwork.com",
		description: "Weather alerts for the counties you choose.",
		create:      newWeather,
	},
	{
		key: "agcm", name: "AdGuard Cluster Manager", adminOnly: true,
		website:     "https://github.com/gigabytegrove/adguard-cluster-manager",
		description: "Events from your DNS cluster, and a warning when no node answers.",
		create:      newAGCM,
	},
	{
		key: "repodepot", name: "Repo Depot", website: "https://github.com/AC3Labs/RepoDepot",
		description: "App updates, failed installs, stopped apps and offline machines from Repo Depot.",
		create:      newRepoDepot,
	},
}

func (d *definition) PluginInfo() compat.Info {
	return compat.Info{
		Name:        d.name,
		ModulePath:  modulePrefix + d.key,
		Description: d.description,
		Website:     d.website,
		Author:      "Gigabyte Grove",
		License:     "MIT",
	}
}

func (d *definition) APIVersion() string { return "v1" }

// AdminOnly implements compat.BuiltInPlugin.
func (d *definition) AdminOnly() bool { return d.adminOnly }

// NewPluginInstance implements compat.Plugin.
func (d *definition) NewPluginInstance(user compat.UserContext) compat.PluginInstance {
	h := &host{key: d.key, now: time.Now}
	return &instance{
		def: d, host: h, worker: d.create(h),
		allowed: func() bool { return !d.adminOnly || user.Admin },
		wake:    make(chan bool, 1),
	}
}

// host is what a worker may use of Monita.
type host struct {
	key   string
	now   func() time.Time
	send  compat.MessageHandler
	store compat.StorageHandler
}

var errNoMessages = errors.New("messages are not available")

func (h *host) notify(ctx context.Context, message compat.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.send == nil {
		return errNoMessages
	}
	if message.Message == "" {
		message.Message = message.Title
	}
	if err := h.send.SendMessage(message); err != nil {
		log.Error().Err(err).Str("plugin", h.key).Msg("Plugin message could not be sent")
		return err
	}
	return nil
}

func (h *host) load(target any) {
	if h.store == nil {
		return
	}
	raw, err := h.store.Load()
	if err != nil {
		log.Error().Err(err).Str("plugin", h.key).Msg("Plugin state could not be read")
		return
	}
	if len(raw) == 0 {
		return
	}
	if err := json.Unmarshal(raw, target); err != nil {
		log.Warn().Err(err).Str("plugin", h.key).Msg("Plugin state was not readable and starts empty")
	}
}

func (h *host) save(source any) {
	if h.store == nil {
		return
	}
	raw, err := json.Marshal(source)
	if err == nil {
		err = h.store.Save(raw)
	}
	if err != nil {
		log.Error().Err(err).Str("plugin", h.key).Msg("Plugin state could not be saved")
	}
}

type instance struct {
	def     *definition
	host    *host
	worker  worker
	wake    chan bool
	running sync.Mutex

	mu      sync.Mutex
	allowed func() bool
	cancel  context.CancelFunc
}

func (i *instance) isAllowed() bool {
	i.mu.Lock()
	allowed := i.allowed
	i.mu.Unlock()
	return allowed()
}

// SetAdminCheck implements compat.BuiltInInstance.
func (i *instance) SetAdminCheck(check func() bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.allowed = func() bool { return !i.def.adminOnly || check() }
}

// Enable must not wait for a check: the plugin manager is locked meanwhile.
func (i *instance) Enable() error {
	if !i.isAllowed() {
		return errors.New("only administrators can use this plugin")
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	i.cancel = cancel
	i.worker.start()
	if p, ok := i.worker.(poller); ok {
		go i.loop(ctx, p)
	}
	return nil
}

func (i *instance) Disable() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		i.cancel()
		i.cancel = nil
	}
	return nil
}

func (i *instance) loop(ctx context.Context, p poller) {
	// Turning a plugin off and on again must not run two checks at once.
	i.running.Lock()
	defer i.running.Unlock()

	timer := time.NewTimer(startDelay)
	defer timer.Stop()
	force := false
	for {
		select {
		case <-ctx.Done():
			return
		case force = <-i.wake:
		case <-timer.C:
			force = false
		}
		if ctx.Err() != nil {
			return
		}
		if i.isAllowed() {
			i.runOnce(ctx, p, force)
		}
		timer.Reset(p.every())
	}
}

// runOnce keeps a fault in one plugin from taking the server down.
func (i *instance) runOnce(ctx context.Context, p poller, force bool) {
	defer func() {
		if problem := recover(); problem != nil {
			log.Error().Interface("panic", problem).Str("plugin", i.def.key).Msg("Plugin check failed")
		}
	}()
	p.run(ctx, force)
}

func (i *instance) on() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.cancel != nil
}

// CheckNow implements compat.BuiltInInstance.
func (i *instance) CheckNow() error {
	if _, ok := i.worker.(poller); !ok {
		return errors.New("this plugin waits for events and has nothing to check")
	}
	if !i.on() {
		return errors.New("turn the plugin on first")
	}
	i.trigger(true)
	return nil
}

func (i *instance) trigger(force bool) {
	select {
	case i.wake <- force:
	default:
	}
}

func (i *instance) Panel() compat.Panel {
	panel := i.worker.panel()
	if panel.Steps == nil {
		panel.Steps = []string{}
	}
	if _, ok := i.worker.(receiver); ok {
		panel.WebhookPath = "events"
	}
	_, panel.CanCheck = i.worker.(poller)
	return panel
}

func (i *instance) Status() compat.Status {
	status := compat.Status{Tone: compat.ToneWaiting, Text: "Off"}
	if i.on() {
		if i.isAllowed() {
			status = i.worker.status()
		} else {
			status = compat.Status{Tone: compat.ToneProblem, Text: "Paused. Only administrators can use this plugin."}
		}
	}
	if status.Items == nil {
		status.Items = []compat.StatusItem{}
	}
	return status
}

func (i *instance) DefaultConfig() any { return i.worker.defaults() }

func (i *instance) ValidateAndSetConfig(config any) error {
	if err := i.worker.configure(config); err != nil {
		return err
	}
	if _, ok := i.worker.(poller); ok && i.on() {
		// Wait a moment, so the new settings are stored before the check saves its state.
		time.AfterFunc(startDelay/2, func() { i.trigger(false) })
	}
	return nil
}

func (i *instance) GetDisplay(*url.URL) string { return i.Status().Text }

func (i *instance) SetMessageHandler(handler compat.MessageHandler) { i.host.send = handler }

func (i *instance) SetStorageHandler(handler compat.StorageHandler) { i.host.store = handler }

func (i *instance) RegisterWebhook(_ string, group *gin.RouterGroup) {
	r, ok := i.worker.(receiver)
	if !ok {
		return
	}
	group.POST("/events", func(ctx *gin.Context) {
		if !i.on() || !i.isAllowed() {
			ctx.AbortWithError(403, errors.New("plugin is turned off"))
			return
		}
		r.receive(ctx)
	})
}

func (i *instance) Supports() compat.Capabilities {
	result := compat.Capabilities{compat.Configurer, compat.Messenger, compat.Storager}
	if _, ok := i.worker.(receiver); ok {
		result = append(result, compat.Webhooker)
	}
	return result
}

// extras builds the display details Monita's apps understand.
func extras(link, label string, fields ...[2]string) map[string]any {
	display := map[string]any{}
	result := map[string]any{}
	if link = webLink(link); link != "" {
		result["client::notification"] = map[string]any{"click": map[string]any{"url": link}}
		display["actions"] = []map[string]string{{"label": label, "url": link}}
	}
	var list []map[string]string
	for _, field := range fields {
		if field[1] != "" {
			list = append(list, map[string]string{"label": field[0], "value": field[1]})
		}
	}
	if len(list) > 0 {
		display["fields"] = list
	}
	if len(display) > 0 {
		result["monita::display"] = display
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// webLink returns an absolute web address, or nothing.
func webLink(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	return parsed.String()
}
