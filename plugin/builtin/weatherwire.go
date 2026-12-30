package builtin

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
)

const (
	weatherSite = "https://wwxnetwork.com"
	// EnvWeatherSite points the weather plugin at another Weather Wire Network site.
	EnvWeatherSite  = "MONITA_WEATHERWIRE_URL"
	weatherEvery    = time.Minute
	weatherFailures = 10
	weatherCounties = 25
)

type weatherConfig struct {
	Counties []string `yaml:"counties"`
	Show     string   `yaml:"show"`
	Priority int      `yaml:"priority"`
}

type county struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type weatherState struct {
	// Seen holds the alerts already sent and when they may be forgotten.
	Seen    map[string]time.Time `json:"seen"`
	Active  []compat.StatusItem  `json:"active"`
	Checked time.Time            `json:"checked"`
	Problem string               `json:"problem"`
	Fails   int                  `json:"fails"`
	Told    bool                 `json:"told"`
	Unknown []string             `json:"unknown"`
}

type weather struct {
	*host
	site   string
	client *http.Client

	mu    sync.Mutex
	conf  weatherConfig
	state weatherState

	// Only used by run.
	index   map[string]county
	fetched time.Time
}

func newWeather(h *host) worker {
	site := strings.TrimRight(strings.TrimSpace(os.Getenv(EnvWeatherSite)), "/")
	if webLink(site) == "" {
		site = weatherSite
	}
	return &weather{host: h, site: site, client: &http.Client{Timeout: 20 * time.Second}}
}

func (w *weather) defaults() any {
	return &weatherConfig{Counties: []string{}, Show: "all", Priority: priorityProblem}
}

func (w *weather) panel() compat.Panel {
	return compat.Panel{
		Steps: []string{"Use this next to your weather radio and phone alerts, not instead of them. Messages can be late or not arrive."},
		Fields: []compat.Field{
			{
				Key: "counties", Label: "Counties", Type: compat.FieldLines, Placeholder: "Walker, AL",
				Help: "One per line, with the state.",
			},
			{Key: "show", Label: "Which alerts", Type: compat.FieldSelect, Options: []compat.Option{
				{Value: "all", Label: "Everything"},
				{Value: "watches", Label: "Watches and warnings"},
				{Value: "warnings", Label: "Warnings only"},
			}},
			{
				Key: "priority", Label: "Priority of warnings", Type: compat.FieldNumber, Min: 0, Max: 10,
				Help: "8 or higher puts them under “needs you”. Extreme alerts always use 10. Watches and statements are quieter.",
			},
		},
	}
}

func (w *weather) configure(config any) error {
	conf := *config.(*weatherConfig)
	conf.Counties = cleanLines(conf.Counties)
	if len(conf.Counties) > weatherCounties {
		return fmt.Errorf("no more than %d counties are possible", weatherCounties)
	}
	if !slices.Contains([]string{"all", "watches", "warnings"}, conf.Show) {
		return errors.New("choose which alerts you want")
	}
	if err := checkPriority(conf.Priority); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.conf = conf
	return nil
}

func (w *weather) start() {
	var state weatherState
	w.load(&state)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state = state
}

func (w *weather) every() time.Duration { return weatherEvery }

// countyKey makes "Walker County, AL", "walker al" and "walker-al" the same.
func countyKey(value string) string {
	words := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return r == ',' || r == ' ' || r == '-' || r == '.' || r == '\''
	})
	words = slices.DeleteFunc(words, func(word string) bool { return word == "county" || word == "parish" })
	for index, word := range words {
		if word == "saint" {
			words[index] = "st"
		}
	}
	return strings.Join(words, "")
}

func (w *weather) loadCounties(ctx context.Context) error {
	if w.index != nil && w.now().Sub(w.fetched) < 24*time.Hour {
		return nil
	}
	// Each entry is [fips, label, slug, coverage].
	var list struct {
		Counties [][]any `json:"counties"`
	}
	if err := getJSON(ctx, w.client, w.site+"/api/counties", &list); err != nil {
		if w.index != nil {
			return nil
		}
		return err
	}
	index := map[string]county{}
	for _, entry := range list.Counties {
		if len(entry) < 3 {
			continue
		}
		fips, _ := entry[0].(string)
		label, _ := entry[1].(string)
		slug, _ := entry[2].(string)
		if slug == "" {
			continue
		}
		found := county{Slug: slug, Label: label}
		for _, key := range []string{fips, countyKey(slug), countyKey(label)} {
			if _, taken := index[key]; !taken && key != "" {
				index[key] = found
			}
		}
	}
	if len(index) == 0 {
		return errors.New("empty county list")
	}
	w.index, w.fetched = index, w.now()
	return nil
}

type weatherRecord struct {
	ID       string `json:"id"`
	Event    string `json:"event"`
	Severity string `json:"severity"`
	Area     string `json:"area"`
	Expires  string `json:"expires_at"`
	Active   bool   `json:"active"`

	counties []string
	until    time.Time
}

func (r weatherRecord) wanted(show string) bool {
	event := strings.ToLower(r.Event)
	warning := strings.Contains(event, "warning") || strings.Contains(event, "emergency") || strings.Contains(event, "immediate") || r.Severity == "Extreme"
	switch show {
	case "warnings":
		return warning
	case "watches":
		return warning || strings.Contains(event, "watch")
	}
	return true
}

func (r weatherRecord) priority(warning int) int {
	switch {
	case r.Severity == "Extreme" && r.wanted("warnings") && !strings.Contains(strings.ToLower(r.Event), "watch"):
		return 10
	case r.wanted("warnings") && !strings.Contains(strings.ToLower(r.Event), "watch"):
		return warning
	case r.wanted("watches"):
		return min(priorityNotice, warning)
	}
	return min(priorityInfo, warning)
}

func (w *weather) run(ctx context.Context, _ bool) {
	w.mu.Lock()
	conf, state := w.conf, w.state
	w.mu.Unlock()
	now := w.now()

	records, unknown, err := w.read(ctx, conf)
	if ctx.Err() != nil {
		return
	}
	state.Checked = now
	if err != nil {
		state.Problem = weatherProblem(err)
		state.Fails++
		if state.Fails >= weatherFailures && !state.Told {
			state.Told = w.notify(ctx, compat.Message{
				Title:    "Weather alerts are not coming in",
				Message:  state.Problem + ". Use another source until this is fixed.",
				Priority: conf.Priority,
			}) == nil
		}
		w.keep(state)
		return
	}
	if state.Told {
		_ = w.notify(ctx, compat.Message{Title: "Weather alerts are coming in again", Priority: priorityRecovered})
	}
	state.Problem, state.Fails, state.Told, state.Unknown = "", 0, false, unknown

	seen := maps.Clone(state.Seen)
	if seen == nil {
		seen = map[string]time.Time{}
	}
	maps.DeleteFunc(seen, func(_ string, until time.Time) bool { return now.After(until) })
	active := []compat.StatusItem{}
	for _, record := range records {
		if !record.wanted(conf.Show) {
			continue
		}
		detail := strings.Join(record.counties, "; ")
		if !record.until.IsZero() {
			detail += ", ends in " + span(record.until.Sub(now))
		}
		active = append(active, compat.StatusItem{Tone: compat.ToneProblem, Title: record.Event, Detail: detail})
		if _, done := seen[record.ID]; done {
			continue
		}
		if w.notify(ctx, w.message(ctx, record, conf)) == nil {
			// A site lists an alert for 24 hours, so remember it for longer.
			until := now
			if record.until.After(now) {
				until = record.until
			}
			seen[record.ID] = until.Add(48 * time.Hour)
		}
	}
	state.Seen, state.Active = seen, active
	w.keep(state)
}

func (w *weather) keep(state weatherState) {
	w.mu.Lock()
	w.state = state
	w.mu.Unlock()
	w.save(state)
}

var errStaleWeather = errors.New("stale")

func weatherProblem(err error) string {
	if errors.Is(err, errStaleWeather) {
		return "Weather Wire Network has not heard from the National Weather Service lately"
	}
	var status httpStatusError
	if errors.As(err, &status) && int(status) == http.StatusUnauthorized {
		return "Weather Wire Network is open to signed-in members only right now"
	}
	return "Weather Wire Network could not be read. " + reason(err)
}

// read returns the active alerts of the chosen counties, newest first.
func (w *weather) read(ctx context.Context, conf weatherConfig) ([]*weatherRecord, []string, error) {
	if len(conf.Counties) == 0 {
		return nil, nil, nil
	}
	if err := w.loadCounties(ctx); err != nil {
		return nil, nil, err
	}
	var feed struct {
		Available bool `json:"data_available"`
		Stale     bool `json:"stale"`
	}
	if err := getJSON(ctx, w.client, w.site+"/api/alerts", &feed); err != nil {
		return nil, nil, err
	}
	// Alerts that did arrive are still sent when the feed is late, so look at the counties first.
	var chosen []county
	var unknown []string
	for _, name := range conf.Counties {
		if found, ok := w.index[countyKey(name)]; !ok {
			unknown = append(unknown, name)
		} else if !slices.Contains(chosen, found) {
			chosen = append(chosen, found)
		}
	}
	type page struct {
		Records []*weatherRecord `json:"records"`
	}
	pages, problems := make([]page, len(chosen)), make([]error, len(chosen))
	inParallel(len(chosen), func(index int) {
		problems[index] = getJSON(ctx, w.client, w.site+"/api/counties/"+url.PathEscape(chosen[index].Slug), &pages[index])
	})
	if err := errors.Join(problems...); err != nil {
		return nil, nil, err
	}
	var result []*weatherRecord
	byID := map[string]*weatherRecord{}
	for index, item := range pages {
		for _, record := range item.Records {
			if record == nil || record.ID == "" || !record.Active {
				continue
			}
			if known, ok := byID[record.ID]; ok {
				known.counties = append(known.counties, chosen[index].Label)
				continue
			}
			record.counties = []string{chosen[index].Label}
			record.until, _ = time.Parse(time.RFC3339, record.Expires)
			byID[record.ID] = record
			result = append(result, record)
		}
	}
	if len(result) == 0 && (feed.Stale || !feed.Available) {
		return nil, nil, errStaleWeather
	}
	return result, unknown, nil
}

func (w *weather) message(ctx context.Context, record *weatherRecord, conf weatherConfig) compat.Message {
	var detail struct {
		Headline string `json:"headline"`
		// PHP writes an empty object or an object here.
		Official map[string]any `json:"official"`
	}
	text := ""
	// The alert goes out even when its details cannot be read.
	short, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := getJSON(short, w.client, w.site+"/api/records/"+url.PathEscape(record.ID), &detail); err == nil {
		text = shorten(detail.Headline, 400)
		if advice, ok := detail.Official["What to do"].(string); ok && strings.TrimSpace(advice) != "" {
			text += "\n\n" + shorten(advice, 900)
		}
	}
	if strings.TrimSpace(text) == "" {
		text = shorten(record.Area, 400)
	}
	places := strings.Join(record.counties, "; ")
	return compat.Message{
		Title:    shorten(record.Event, 80) + ": " + shorten(places, 120),
		Message:  strings.TrimSpace(text),
		Priority: record.priority(conf.Priority),
		Extras:   extras(w.site+"/record/"+url.PathEscape(record.ID), "Open the alert", [2]string{"Counties", places}),
	}
}

func (w *weather) status() compat.Status {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.conf.Counties) == 0 {
		return compat.Status{Tone: compat.ToneWaiting, Text: "Add a county"}
	}
	if w.state.Checked.IsZero() {
		return compat.Status{Tone: compat.ToneWaiting, Text: "Checking"}
	}
	if w.state.Problem != "" {
		return compat.Status{Tone: compat.ToneProblem, Text: w.state.Problem}
	}
	result := compat.Status{Tone: compat.ToneOK, Text: "No active alerts"}
	if count := len(w.state.Active); count > 0 {
		result.Tone, result.Text = compat.ToneProblem, plural(count, "active alert", "active alerts")
	}
	for _, name := range w.state.Unknown {
		result.Tone = compat.ToneProblem
		result.Items = append(result.Items, compat.StatusItem{Tone: compat.ToneProblem, Title: name, Detail: "This county was not found. Write it like Walker, AL"})
	}
	if len(w.state.Unknown) > 0 {
		result.Text += ", " + plural(len(w.state.Unknown), "county not found", "counties not found")
	}
	result.Items = append(result.Items, w.state.Active...)
	return result
}
