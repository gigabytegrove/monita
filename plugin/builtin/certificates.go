package builtin

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

// ianaRegistry lists which registry answers for which domain ending (RFC 9224).
const ianaRegistry = "https://data.iana.org/rdap/dns.json"

const (
	certificateEvery = 6 * time.Hour
	// Registries limit how often they may be asked.
	domainEvery        = 20 * time.Hour
	expiryFailures     = 3
	expiryUrgentWithin = 7
)

type certificatesConfig struct {
	Certificates []string `yaml:"certificates"`
	Domains      []string `yaml:"domains"`
	WarnDays     string   `yaml:"warn_days"`
	Priority     int      `yaml:"priority"`
}

type expiryState struct {
	Expires time.Time `json:"expires"`
	Checked time.Time `json:"checked"`
	Problem string    `json:"problem"`
	Note    string    `json:"note"`
	Fails   int       `json:"fails"`
	// Warned is the smallest number of days already announced for Expires.
	Warned *int `json:"warned,omitempty"`
	// NoDate is set when the registry publishes no expiry date.
	NoDate bool `json:"noDate"`
}

type certificates struct {
	*host
	registry string
	client   *http.Client

	mu       sync.Mutex
	conf     certificatesConfig
	warnDays []int
	state    map[string]expiryState

	listMu   sync.Mutex
	services map[string]string
	fetched  time.Time
}

func newCertificates(h *host) worker {
	return &certificates{
		host: h, registry: ianaRegistry, client: &http.Client{Timeout: 20 * time.Second},
		state: map[string]expiryState{},
	}
}

func (c *certificates) defaults() any {
	return &certificatesConfig{Certificates: []string{}, Domains: []string{}, WarnDays: "30, 14, 7, 3, 1", Priority: priorityProblem}
}

func (c *certificates) panel() compat.Panel {
	return compat.Panel{Fields: []compat.Field{
		{
			Key: "certificates", Label: "Certificates to watch", Type: compat.FieldLines, Placeholder: "example.com",
			Help: "One server per line. Add a port if it is not 443, like mail.example.com:993.",
		},
		{
			Key: "domains", Label: "Domain names to watch", Type: compat.FieldLines, Placeholder: "example.com",
			Help: "One domain name per line. Some registries do not publish expiry dates. You will see that below.",
		},
		{
			Key: "warn_days", Label: "Days before it runs out", Type: compat.FieldText, Placeholder: "30, 14, 7, 3, 1",
			Help: "You get one message at each of these.",
		},
		{
			Key: "priority", Label: "Priority in the last 7 days", Type: compat.FieldNumber, Min: 0, Max: 10,
			Help: "8 or higher puts it under “needs you”. Earlier warnings are quieter.",
		},
	}}
}

// hostPort accepts a name, name:port or web address.
func hostPort(value string) (string, error) {
	fail := fmt.Errorf("%s is not a server name", value)
	if strings.Contains(value, "://") {
		parsed, err := url.Parse(value)
		if err != nil || parsed.Host == "" {
			return "", fail
		}
		value = parsed.Host
	}
	name, port, err := net.SplitHostPort(value)
	if err != nil {
		name, port = strings.Trim(value, "[]"), "443"
	}
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if name == "" || strings.ContainsAny(name, "/ @") || !isPort(port) {
		return "", fail
	}
	return net.JoinHostPort(name, port), nil
}

// domainName returns the name that is registered: example.co.uk for www.example.co.uk.
func domainName(value string) (string, error) {
	fail := fmt.Errorf("%s is not a domain name", value)
	if strings.Contains(value, "://") {
		parsed, err := url.Parse(value)
		if err != nil {
			return "", fail
		}
		value = parsed.Hostname()
	}
	ascii, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.ToLower(value), "."))
	if err != nil || net.ParseIP(ascii) != nil {
		return "", fail
	}
	// Only endings run by a registry count. Private ones like github.io have no registration of their own.
	suffix, icann := publicsuffix.PublicSuffix(ascii)
	for !icann && strings.Contains(suffix, ".") {
		suffix = suffix[strings.Index(suffix, ".")+1:]
		var parent string
		if parent, icann = publicsuffix.PublicSuffix(suffix); icann {
			suffix = parent
		}
	}
	rest := strings.TrimSuffix(ascii, "."+suffix)
	if rest == ascii || rest == "" {
		return "", fail
	}
	return rest[strings.LastIndex(rest, ".")+1:] + "." + suffix, nil
}

func parseDays(value string) ([]int, error) {
	var days []int
	for _, part := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		day, err := strconv.Atoi(part)
		if err != nil || day < 0 || day > 365 {
			return nil, errors.New("the days must be numbers from 0 to 365, like 30, 14, 7")
		}
		if !slices.Contains(days, day) {
			days = append(days, day)
		}
	}
	if len(days) == 0 {
		return nil, errors.New("enter at least one number of days")
	}
	slices.Sort(days)
	return days, nil
}

func (c *certificates) configure(config any) error {
	conf := *config.(*certificatesConfig)
	servers := []string{}
	for _, value := range cleanLines(conf.Certificates) {
		server, err := hostPort(value)
		if err != nil {
			return err
		}
		servers = append(servers, strings.TrimSuffix(server, ":443"))
	}
	domains := []string{}
	for _, value := range cleanLines(conf.Domains) {
		domain, err := domainName(value)
		if err != nil {
			return err
		}
		domains = append(domains, domain)
	}
	conf.Certificates, conf.Domains = cleanLines(servers), cleanLines(domains)
	if len(conf.Certificates)+len(conf.Domains) > 200 {
		return errors.New("no more than 200 names are possible")
	}
	days, err := parseDays(conf.WarnDays)
	if err != nil {
		return err
	}
	if err := checkPriority(conf.Priority); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conf, c.warnDays = conf, days
	return nil
}

func (c *certificates) start() {
	state := map[string]expiryState{}
	c.load(&state)
	c.mu.Lock()
	defer c.mu.Unlock()
	if state != nil {
		c.state = state
	}
}

func (c *certificates) every() time.Duration { return time.Hour }

type expiryTarget struct {
	key, name, kind string
	domain          bool
}

func (c certificatesConfig) targets() []expiryTarget {
	var result []expiryTarget
	for _, name := range c.Certificates {
		result = append(result, expiryTarget{key: "certificate " + name, name: name, kind: "certificate"})
	}
	for _, name := range c.Domains {
		result = append(result, expiryTarget{key: "domain " + name, name: name, kind: "domain name", domain: true})
	}
	return result
}

func (c *certificates) run(ctx context.Context, force bool) {
	c.mu.Lock()
	conf, warnDays, before := c.conf, c.warnDays, maps.Clone(c.state)
	c.mu.Unlock()

	now := c.now()
	targets := conf.targets()
	var due []expiryTarget
	for _, target := range targets {
		state := before[target.key]
		wait := certificateEvery
		if target.domain {
			wait = domainEvery
		}
		if state.Problem != "" {
			wait = time.Hour / 2
		}
		if force || now.Sub(state.Checked) >= wait {
			due = append(due, target)
		}
	}

	found := make([]expiryState, len(due))
	inParallel(len(due), func(index int) {
		if due[index].domain {
			found[index] = c.checkDomain(ctx, due[index].name)
		} else {
			found[index] = checkCertificate(ctx, due[index].name)
		}
	})
	if ctx.Err() != nil {
		return
	}

	after := make(map[string]expiryState, len(targets))
	for _, target := range targets {
		after[target.key] = before[target.key]
	}
	for index, target := range due {
		old, state := before[target.key], found[index]
		state.Checked = now
		if state.Problem != "" {
			state.Fails, state.Expires, state.Warned = old.Fails+1, old.Expires, old.Warned
			if state.Fails == expiryFailures {
				_ = c.notify(ctx, compat.Message{
					Title:    "Can't check the " + target.kind + " of " + target.name,
					Message:  state.Problem + ". Monita keeps trying.",
					Priority: priorityNotice,
				})
			}
		} else if state.Expires.Equal(old.Expires) {
			state.Warned = old.Warned
		} else if old.Warned != nil && state.Expires.After(old.Expires) {
			_ = c.notify(ctx, compat.Message{
				Title:    target.name + " was renewed",
				Message:  "The " + target.kind + " is good until " + longDate(state.Expires) + ".",
				Priority: priorityInfo,
			})
		}
		after[target.key] = state
	}

	// Warnings go by the calendar, so they do not wait for the next check.
	for _, target := range targets {
		state := after[target.key]
		if state.Expires.IsZero() || state.NoDate {
			continue
		}
		left := daysLeft(state.Expires, now)
		step := -1
		if left >= 0 {
			index := slices.IndexFunc(warnDays, func(day int) bool { return left <= day })
			if index < 0 {
				continue
			}
			step = warnDays[index]
		}
		if state.Warned != nil && *state.Warned <= step {
			continue
		}
		if c.notify(ctx, expiryMessage(target, state.Expires, left, conf.Priority)) == nil {
			state.Warned = &step
			after[target.key] = state
		}
	}

	c.mu.Lock()
	c.state = after
	c.mu.Unlock()
	c.save(after)
}

func longDate(t time.Time) string { return t.Format("2 January 2006") }

// daysLeft is negative once the moment has passed.
func daysLeft(expires, now time.Time) int {
	left := expires.Sub(now)
	if left < 0 {
		return -1
	}
	return int(left / (24 * time.Hour))
}

func inDays(days int) string {
	switch days {
	case 0:
		return "in less than a day"
	case 1:
		return "in 1 day"
	}
	return fmt.Sprintf("in %d days", days)
}

func expiryMessage(target expiryTarget, expires time.Time, left, urgent int) compat.Message {
	message := compat.Message{Priority: priorityNotice}
	if left <= expiryUrgentWithin {
		message.Priority = urgent
	}
	what := "certificate"
	if target.domain {
		what = "domain name"
	}
	if left < 0 {
		message.Title = "The " + what + " of " + target.name + " has run out"
		message.Message = "It ran out on " + longDate(expires) + "."
		if target.domain {
			message.Title = "The domain name " + target.name + " has run out"
		}
	} else {
		message.Title = target.name + ": " + what + " runs out " + inDays(left)
		message.Message = "It is good until " + longDate(expires) + "."
	}
	if target.domain {
		message.Message += " Renew it with your registrar."
	}
	return message
}

func checkCertificate(ctx context.Context, name string) expiryState {
	address, err := hostPort(name)
	if err != nil {
		return expiryState{Problem: err.Error()}
	}
	server, _, _ := net.SplitHostPort(address)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	//nolint:gosec // The certificate is only read here, also when it has expired. It is verified below.
	conn, err := (&tls.Dialer{Config: &tls.Config{ServerName: server, InsecureSkipVerify: true}}).DialContext(ctx, "tcp", address)
	if err != nil {
		return expiryState{Problem: explain(err)}
	}
	defer conn.Close()
	chain := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(chain) == 0 {
		return expiryState{Problem: "The server sent no certificate"}
	}
	state := expiryState{Expires: chain[0].NotAfter.UTC()}
	between := x509.NewCertPool()
	for _, item := range chain[1:] {
		between.AddCert(item)
	}
	if _, err := chain[0].Verify(x509.VerifyOptions{DNSName: server, Intermediates: between}); err != nil && time.Now().Before(state.Expires) {
		state.Note = explain(err)
	}
	return state
}

func (c *certificates) service(ctx context.Context, domain string) (string, error) {
	c.listMu.Lock()
	defer c.listMu.Unlock()
	if c.services == nil || c.now().Sub(c.fetched) > 7*24*time.Hour {
		var list struct {
			Services [][][]string `json:"services"`
		}
		if err := getJSON(ctx, c.client, c.registry, &list); err != nil {
			if c.services == nil {
				return "", err
			}
		} else {
			services := map[string]string{}
			for _, entry := range list.Services {
				if len(entry) < 2 || len(entry[1]) == 0 {
					continue
				}
				address := entry[1][0]
				for _, option := range entry[1] {
					if strings.HasPrefix(option, "https://") {
						address = option
					}
				}
				for _, ending := range entry[0] {
					services[strings.ToLower(ending)] = strings.TrimSuffix(address, "/")
				}
			}
			c.services, c.fetched = services, c.now()
		}
	}
	// The longest listed ending wins.
	for rest := domain; ; {
		_, after, more := strings.Cut(rest, ".")
		if !more {
			return "", nil
		}
		if address, ok := c.services[after]; ok {
			return address, nil
		}
		rest = after
	}
}

func (c *certificates) checkDomain(ctx context.Context, domain string) expiryState {
	service, err := c.service(ctx, domain)
	if err != nil {
		return expiryState{Problem: "The list of registries could not be read"}
	}
	if service == "" {
		return expiryState{NoDate: true, Note: "The registry does not publish expiry dates"}
	}
	var record struct {
		Events []struct {
			Action string `json:"eventAction"`
			Date   string `json:"eventDate"`
		} `json:"events"`
	}
	if err := getJSON(ctx, c.client, service+"/domain/"+url.PathEscape(domain), &record); err != nil {
		var status httpStatusError
		if errors.As(err, &status) {
			switch int(status) {
			case http.StatusNotFound:
				return expiryState{Problem: "The registry does not know this name"}
			case http.StatusTooManyRequests:
				return expiryState{Problem: "The registry asked Monita to slow down"}
			}
		}
		return expiryState{Problem: "The registry could not be asked. " + reason(err)}
	}
	for _, event := range record.Events {
		if strings.EqualFold(event.Action, "expiration") {
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
				if expires, err := time.Parse(layout, event.Date); err == nil {
					return expiryState{Expires: expires.UTC()}
				}
			}
		}
	}
	return expiryState{NoDate: true, Note: "The registry does not publish expiry dates"}
}

func (c *certificates) status() compat.Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	targets := c.conf.targets()
	if len(targets) == 0 {
		return compat.Status{Tone: compat.ToneWaiting, Text: "Add a certificate or domain name to watch"}
	}
	result := compat.Status{Tone: compat.ToneOK}
	now := c.now()
	soon, checked := 0, 0
	problems := 0
	for _, target := range targets {
		state := c.state[target.key]
		item := compat.StatusItem{Title: target.name, Tone: compat.ToneOK}
		kind := "Certificate"
		if target.domain {
			kind = "Domain name"
		}
		left := daysLeft(state.Expires, now)
		if !state.Checked.IsZero() {
			checked++
		}
		switch {
		case state.Checked.IsZero():
			item.Tone, item.Detail = compat.ToneWaiting, kind+" not checked yet"
		case state.Problem != "":
			item.Tone, item.Detail = compat.ToneProblem, kind+": "+state.Problem
			problems++
		case state.NoDate:
			item.Tone, item.Detail = compat.ToneWaiting, state.Note
		case left < 0:
			item.Tone, item.Detail = compat.ToneProblem, kind+" ran out on "+longDate(state.Expires)
			soon++
		default:
			item.Detail = kind + " good until " + longDate(state.Expires) + ", " + plural(left, "day", "days") + " left"
			if left <= c.warnDays[len(c.warnDays)-1] {
				item.Tone = compat.ToneProblem
				soon++
			}
			if state.Note != "" {
				item.Detail += ". " + state.Note
			}
		}
		result.Items = append(result.Items, item)
	}
	switch {
	case checked == 0:
		result.Tone, result.Text = compat.ToneWaiting, "Checking"
	case soon > 0:
		result.Tone, result.Text = compat.ToneProblem, plural(soon, "needs", "need")+" renewing"
	case problems > 0:
		result.Tone, result.Text = compat.ToneProblem, fmt.Sprintf("%d could not be checked", problems)
	default:
		result.Text = "Nothing runs out soon"
	}
	return result
}
