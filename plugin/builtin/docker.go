package builtin

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
)

const (
	dockerSocket      = "unix:///var/run/docker.sock"
	dockerEvery       = 30 * time.Second
	dockerUpdateEvery = 12 * time.Hour
	restartWindow     = 10 * time.Minute
	restartLimit      = 3
)

type dockerConfig struct {
	Address   string   `yaml:"address"`
	Ignore    []string `yaml:"ignore"`
	OneOff    bool     `yaml:"one_off"`
	Stopped   bool     `yaml:"stopped"`
	Unhealthy bool     `yaml:"unhealthy"`
	Restarts  bool     `yaml:"restarts"`
	Updates   bool     `yaml:"updates"`
	Priority  int      `yaml:"priority"`
}

type containerState struct {
	ID       string    `json:"id"`
	Image    string    `json:"image"`
	Now      string    `json:"now"`
	Up       bool      `json:"up"`
	Missed   int       `json:"missed"`
	Stopped  bool      `json:"stopped"`
	Sick     bool      `json:"sick"`
	Looping  bool      `json:"looping"`
	Since    time.Time `json:"since"`
	Restarts int       `json:"restarts"`
	// Recent holds the times of the latest automatic restarts.
	Recent []time.Time `json:"recent,omitempty"`
	// Update is the digest of a newer image, Told the last one announced.
	Update string `json:"update,omitempty"`
	Told   string `json:"told,omitempty"`
}

type dockerState struct {
	Containers map[string]containerState `json:"containers"`
	Updates    time.Time                 `json:"updates"`
	Problem    string                    `json:"problem"`
	Fails      int                       `json:"fails"`
	Lost       bool                      `json:"lost"`
	Checked    time.Time                 `json:"checked"`
	OneOff     int                       `json:"oneOff"`
}

type dockerWatch struct {
	*host
	mu    sync.Mutex
	conf  dockerConfig
	state dockerState
}

func newDocker(h *host) worker { return &dockerWatch{host: h} }

func (d *dockerWatch) defaults() any {
	return &dockerConfig{
		Address: dockerSocket, Ignore: []string{},
		Stopped: true, Unhealthy: true, Restarts: true, Updates: true, Priority: priorityProblem,
	}
}

func (d *dockerWatch) panel() compat.Panel {
	return compat.Panel{
		Steps: []string{
			"Monita needs to reach Docker. Add -v /var/run/docker.sock:/var/run/docker.sock to its container.",
			"That socket gives full control of Docker. To allow reading only, run a Docker socket proxy and enter its address below, like tcp://socket-proxy:2375.",
		},
		Fields: []compat.Field{
			{Key: "address", Label: "Docker address", Type: compat.FieldText, Placeholder: dockerSocket},
			{Key: "stopped", Label: "A container stops", Type: compat.FieldSwitch},
			{Key: "unhealthy", Label: "A container is unhealthy", Type: compat.FieldSwitch},
			{Key: "restarts", Label: "A container keeps restarting", Type: compat.FieldSwitch},
			{Key: "updates", Label: "An image has an update", Type: compat.FieldSwitch},
			{
				Key: "one_off", Label: "Include containers that do not start by themselves", Type: compat.FieldSwitch,
				Help: "Builds and one-time jobs stop on purpose, so they are left out.",
			},
			{
				Key: "ignore", Label: "Containers to leave out", Type: compat.FieldLines, Placeholder: "backup-*",
				Help: "One name per line. Use * for any text.",
			},
			priorityField(),
		},
	}
}

func (d *dockerWatch) configure(config any) error {
	conf := *config.(*dockerConfig)
	conf.Address = strings.TrimSpace(conf.Address)
	if conf.Address == "" {
		conf.Address = dockerSocket
	}
	if strings.HasPrefix(conf.Address, "/") {
		conf.Address = "unix://" + conf.Address
	}
	if _, _, err := dockerClient(conf.Address); err != nil {
		return err
	}
	conf.Ignore = cleanLines(conf.Ignore)
	for _, pattern := range conf.Ignore {
		if _, err := path.Match(pattern, ""); err != nil {
			return fmt.Errorf("%s is not a name", pattern)
		}
	}
	if err := checkPriority(conf.Priority); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.conf = conf
	return nil
}

func dockerClient(address string) (*http.Client, string, error) {
	parsed, err := url.Parse(address)
	if err == nil {
		switch parsed.Scheme {
		case "unix":
			if parsed.Path != "" {
				transport := &http.Transport{
					DisableKeepAlives: true,
					DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
						return (&net.Dialer{}).DialContext(ctx, "unix", parsed.Path)
					},
				}
				return &http.Client{Transport: transport, Timeout: 30 * time.Second}, "http://docker", nil
			}
		case "tcp", "http", "https":
			if parsed.Host != "" {
				scheme := parsed.Scheme
				if scheme == "tcp" {
					scheme = "http"
				}
				return &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 30 * time.Second}, scheme + "://" + parsed.Host, nil
			}
		}
	}
	return nil, "", errors.New("the Docker address must look like unix:///var/run/docker.sock or tcp://socket-proxy:2375")
}

func (d *dockerWatch) start() {
	var state dockerState
	d.load(&state)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.state = state
}

func (d *dockerWatch) every() time.Duration { return dockerEvery }

type containerDetails struct {
	ID           string `json:"Id"`
	Name         string `json:"Name"`
	Image        string `json:"Image"`
	RestartCount int    `json:"RestartCount"`
	State        struct {
		Status    string `json:"Status"`
		Running   bool   `json:"Running"`
		ExitCode  int    `json:"ExitCode"`
		OOMKilled bool   `json:"OOMKilled"`
		Health    *struct {
			Status string `json:"Status"`
		} `json:"Health"`
	} `json:"State"`
	Config struct {
		Image string `json:"Image"`
	} `json:"Config"`
	HostConfig struct {
		RestartPolicy struct {
			Name string `json:"Name"`
		} `json:"RestartPolicy"`
	} `json:"HostConfig"`
}

func (d dockerConfig) ignored(name string) bool {
	return slices.ContainsFunc(d.Ignore, func(pattern string) bool {
		match, _ := path.Match(strings.ToLower(pattern), strings.ToLower(name))
		return match
	})
}

func readContainers(ctx context.Context, client *http.Client, base string) ([]containerDetails, error) {
	var list []struct {
		ID string `json:"Id"`
	}
	if err := getJSON(ctx, client, base+"/containers/json?all=1", &list); err != nil {
		return nil, err
	}
	details, problems := make([]containerDetails, len(list)), make([]error, len(list))
	inParallel(len(list), func(index int) {
		problems[index] = getJSON(ctx, client, base+"/containers/"+url.PathEscape(list[index].ID)+"/json", &details[index])
	})
	result := details[:0]
	for index, item := range details {
		var status httpStatusError
		if errors.As(problems[index], &status) && int(status) == http.StatusNotFound {
			continue // Removed between the two questions.
		}
		if problems[index] != nil {
			return nil, problems[index]
		}
		item.Name = strings.TrimPrefix(item.Name, "/")
		result = append(result, item)
	}
	return result, nil
}

func (d *dockerWatch) run(ctx context.Context, force bool) {
	d.mu.Lock()
	conf, state := d.conf, d.state
	d.mu.Unlock()
	now := d.now()
	before := state.Containers
	state.Checked = now

	client, base, err := dockerClient(conf.Address)
	var containers []containerDetails
	if err == nil {
		containers, err = readContainers(ctx, client, base)
	}
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		state.Fails++
		state.Problem = reason(err)
		// Say so only if it worked before. A wrong setup shows on the settings page.
		if len(before) > 0 && state.Fails >= 4 && !state.Lost {
			state.Lost = d.notify(ctx, compat.Message{
				Title: "Monita can't reach Docker", Message: state.Problem + ". Containers are not being watched.", Priority: conf.Priority,
			}) == nil
		}
		d.keep(state)
		return
	}
	if state.Lost {
		_ = d.notify(ctx, compat.Message{Title: "Monita can reach Docker again", Priority: priorityRecovered})
	}
	state.Fails, state.Problem, state.Lost, state.OneOff = 0, "", false, 0

	after := map[string]containerState{}
	seen := map[string]containerDetails{}
	for _, item := range containers {
		if conf.ignored(item.Name) {
			continue
		}
		policy := item.HostConfig.RestartPolicy.Name
		if (policy == "" || policy == "no") && !conf.OneOff {
			state.OneOff++
			continue
		}
		seen[item.Name] = item
		old, known := before[item.Name]
		after[item.Name] = d.compare(ctx, conf, item, old, known, now)
	}
	// An update replaces a container, so give it a minute to come back.
	for name, old := range before {
		if _, found := seen[name]; found || conf.ignored(name) || slices.ContainsFunc(containers, func(c containerDetails) bool { return c.Name == name }) {
			continue
		}
		old.Missed++
		if old.Missed < 3 {
			after[name] = old
			continue
		}
		if conf.Stopped && !old.Stopped {
			_ = d.notify(ctx, compat.Message{Title: name + " was removed", Message: "The container is no longer on this server.", Priority: priorityNotice})
		}
	}

	if conf.Updates && (force || now.Sub(state.Updates) >= dockerUpdateEvery) {
		d.findUpdates(ctx, client, base, seen, after)
		if ctx.Err() != nil {
			return
		}
		state.Updates = now
	}
	state.Containers = after
	d.keep(state)
}

// keep holds the state in memory and in the database.
func (d *dockerWatch) keep(state dockerState) {
	d.mu.Lock()
	d.state = state
	d.mu.Unlock()
	d.save(state)
}

func (d *dockerWatch) compare(ctx context.Context, conf dockerConfig, item containerDetails, old containerState, known bool, now time.Time) containerState {
	fresh := old
	fresh.Image, fresh.Now, fresh.Missed = item.Config.Image, item.State.Status, 0
	replaced := old.ID != item.ID
	if replaced {
		fresh.ID, fresh.Restarts, fresh.Recent = item.ID, item.RestartCount, nil
		fresh.Update = ""
	}

	// Restarts by Docker itself. A restart by hand sets the count back.
	if added := item.RestartCount - fresh.Restarts; added > 0 {
		for range min(added, restartLimit) {
			fresh.Recent = append(fresh.Recent, now)
		}
	}
	fresh.Restarts = item.RestartCount
	fresh.Recent = slices.DeleteFunc(slices.Clone(fresh.Recent), func(t time.Time) bool { return now.Sub(t) > restartWindow })
	looping := len(fresh.Recent) >= restartLimit
	if conf.Restarts && looping && !old.Looping {
		text := fmt.Sprintf("It restarted %d times in the last 10 minutes.", len(fresh.Recent))
		if item.State.OOMKilled {
			text += " It ran out of memory."
		}
		looping = d.notify(ctx, compat.Message{Title: item.Name + " keeps restarting", Message: text, Priority: conf.Priority, Extras: containerFields(item)}) == nil
		if looping {
			fresh.Since = now
		}
	} else if old.Looping && len(fresh.Recent) == 0 && item.State.Running {
		if conf.Restarts {
			_ = d.notify(ctx, compat.Message{Title: item.Name + " is running normally again", Priority: priorityRecovered})
		}
		looping = false
	} else if old.Looping {
		looping = true
	}
	fresh.Looping = looping

	up := item.State.Running || item.State.Status == "restarting" || item.State.Status == "paused"
	switch {
	case up && old.Stopped:
		if conf.Stopped {
			_ = d.notify(ctx, compat.Message{Title: item.Name + " is running again", Message: "It was stopped for " + span(now.Sub(old.Since)) + ".", Priority: priorityRecovered})
		}
		fresh.Stopped = false
	case !up && known && !old.Stopped && (old.Up || replaced):
		// Seen running last time. Look once more, since a restart also stops it for a moment.
		fresh.Up = false
		fresh.Since = now
		return fresh
	case !up && known && !old.Stopped && !old.Up:
		if conf.Stopped && !old.Since.IsZero() {
			if d.notify(ctx, stoppedMessage(item, conf.Priority)) != nil {
				return fresh
			}
		}
		fresh.Stopped = true
	case !up && !known:
		// Already stopped when Monita first looked. That is not news.
		fresh.Stopped, fresh.Since = true, now
	}
	fresh.Up = up

	sick := item.State.Running && item.State.Health != nil && item.State.Health.Status == "unhealthy"
	well := item.State.Running && (item.State.Health == nil || item.State.Health.Status == "healthy")
	switch {
	case sick && !old.Sick:
		if conf.Unhealthy {
			sick = d.notify(ctx, compat.Message{Title: item.Name + " is unhealthy", Message: "Its own health check is failing.", Priority: conf.Priority, Extras: containerFields(item)}) == nil
		}
		if sick {
			fresh.Sick, fresh.Since = true, now
		}
	case well && old.Sick:
		if conf.Unhealthy {
			_ = d.notify(ctx, compat.Message{Title: item.Name + " is healthy again", Message: "It was unhealthy for " + span(now.Sub(old.Since)) + ".", Priority: priorityRecovered})
		}
		fresh.Sick = false
	case !item.State.Running:
		fresh.Sick = false
	}
	return fresh
}

func containerFields(item containerDetails) map[string]any {
	return extras("", "", [2]string{"Image", item.Config.Image})
}

func stoppedMessage(item containerDetails, priority int) compat.Message {
	// Docker starts these containers again by itself, so a clean stop was somebody's choice.
	text := fmt.Sprintf("It stopped with an error (code %d).", item.State.ExitCode)
	switch {
	case item.State.OOMKilled:
		text = "It ran out of memory."
	case item.State.ExitCode == 0, item.State.ExitCode == 143:
		text, priority = "It was stopped normally.", min(priority, priorityNotice)
	case item.State.ExitCode == 137:
		text = "It was stopped by force."
	}
	return compat.Message{Title: item.Name + " stopped", Message: text, Priority: priority, Extras: containerFields(item)}
}

// findUpdates asks Docker to compare each image with its registry.
func (d *dockerWatch) findUpdates(ctx context.Context, client *http.Client, base string, containers map[string]containerDetails, state map[string]containerState) {
	type question struct{ name, image, id string }
	var questions []question
	for name, item := range containers {
		if item.Config.Image != "" && !strings.Contains(item.Config.Image, "@") && !strings.HasPrefix(item.Config.Image, "sha256:") {
			questions = append(questions, question{name, item.Config.Image, item.Image})
		}
	}
	slices.SortFunc(questions, func(a, b question) int { return strings.Compare(a.name, b.name) })

	type answer struct {
		digest string
		known  bool
	}
	answers := make([]answer, len(questions))
	var mu sync.Mutex
	remote := map[string]string{}
	inParallel(len(questions), func(index int) {
		q := questions[index]
		var local struct {
			RepoDigests []string `json:"RepoDigests"`
		}
		if getJSON(ctx, client, base+"/images/"+url.PathEscape(q.id)+"/json", &local) != nil || len(local.RepoDigests) == 0 {
			return // Built on this server, so no registry has it.
		}
		mu.Lock()
		digest, asked := remote[q.image]
		mu.Unlock()
		if !asked {
			var found struct {
				Descriptor struct {
					Digest string `json:"digest"`
				} `json:"Descriptor"`
			}
			if getJSON(ctx, client, base+"/distribution/"+escapeImage(q.image)+"/json", &found) == nil {
				digest = found.Descriptor.Digest
			}
			mu.Lock()
			remote[q.image] = digest
			mu.Unlock()
		}
		if digest == "" {
			return
		}
		current := slices.ContainsFunc(local.RepoDigests, func(item string) bool { return strings.HasSuffix(item, "@"+digest) })
		if current {
			digest = ""
		}
		answers[index] = answer{digest, true}
	})
	if ctx.Err() != nil {
		return
	}

	var news []string
	var changed []string
	for index, q := range questions {
		if !answers[index].known {
			continue
		}
		item := state[q.name]
		item.Update = answers[index].digest
		if item.Update != "" && item.Update != item.Told {
			news = append(news, q.name+" ("+q.image+")")
			changed = append(changed, q.name)
		}
		state[q.name] = item
	}
	if len(news) == 0 {
		return
	}
	message := compat.Message{Title: "Update for " + changed[0], Message: "A newer image is available: " + strings.TrimSuffix(strings.SplitN(news[0], " (", 2)[1], ")"), Priority: priorityNotice}
	if len(news) > 1 {
		message.Title, message.Message = fmt.Sprintf("Updates for %d containers", len(news)), strings.Join(news, "\n")
	}
	if d.notify(ctx, message) == nil {
		for _, name := range changed {
			item := state[name]
			item.Told = item.Update
			state[name] = item
		}
	}
}

// escapeImage keeps the slashes of an image name, as Docker expects.
func escapeImage(image string) string {
	parts := strings.Split(image, "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	return strings.Join(parts, "/")
}

func (d *dockerWatch) status() compat.Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case d.state.Problem != "":
		return compat.Status{Tone: compat.ToneProblem, Text: "Can't reach Docker", Items: []compat.StatusItem{
			{Tone: compat.ToneProblem, Title: d.conf.Address, Detail: d.state.Problem},
		}}
	case d.state.Checked.IsZero():
		return compat.Status{Tone: compat.ToneWaiting, Text: "Checking"}
	}
	result := compat.Status{Tone: compat.ToneOK}
	running := 0
	for _, name := range slices.Sorted(maps.Keys(d.state.Containers)) {
		state := d.state.Containers[name]
		item := compat.StatusItem{Title: name, Tone: compat.ToneOK, Detail: "Running"}
		switch {
		case state.Missed > 0:
			item.Tone, item.Detail = compat.ToneWaiting, "Being replaced"
		case state.Looping:
			item.Tone, item.Detail = compat.ToneProblem, "Keeps restarting"
		case !state.Up:
			item.Tone, item.Detail = compat.ToneProblem, "Stopped"
		case state.Sick:
			item.Tone, item.Detail = compat.ToneProblem, "Unhealthy"
		}
		if state.Up {
			running++
		}
		if state.Update != "" {
			item.Detail += ", update available"
		}
		if item.Tone == compat.ToneProblem {
			result.Tone = compat.ToneProblem
		}
		result.Items = append(result.Items, item)
	}
	result.Text = fmt.Sprintf("%d of %d running", running, len(d.state.Containers))
	if len(d.state.Containers) == 0 {
		result.Tone, result.Text = compat.ToneWaiting, "No containers to watch"
	}
	if d.state.OneOff > 0 {
		result.Text += fmt.Sprintf(", %s left out", plural(d.state.OneOff, "one-time container", "one-time containers"))
	}
	return result
}
