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
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type bench struct {
	mu       sync.Mutex
	messages []compat.Message
	stored   []byte
	fail     error
	clock    time.Time
}

func (b *bench) SendMessage(message compat.Message) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail != nil {
		return b.fail
	}
	b.messages = append(b.messages, message)
	return nil
}

func (b *bench) Save(raw []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stored = append([]byte(nil), raw...)
	return nil
}

func (b *bench) Load() ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stored, nil
}

// take returns the messages since the last call.
func (b *bench) take() []compat.Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := b.messages
	b.messages = nil
	return result
}

func (b *bench) titles() []string {
	result := []string{}
	for _, message := range b.take() {
		result = append(result, message.Title)
	}
	return result
}

func newBench() *bench { return &bench{clock: time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)} }

func (b *bench) host() *host {
	return &host{key: "test", now: func() time.Time { return b.clock }, send: b, store: b}
}

func set[T any](t *testing.T, w worker, change func(conf T)) {
	t.Helper()
	conf := w.defaults().(T)
	change(conf)
	require.NoError(t, w.configure(conf))
}

func run(w worker) { w.(poller).run(context.Background(), true) }

func TestEveryPluginHasACompleteForm(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range All() {
		info := p.PluginInfo()
		assert.False(t, seen[info.ModulePath])
		seen[info.ModulePath] = true
		assert.NotEmpty(t, info.Description, info.Name)
		_, builtIn := p.(compat.BuiltInPlugin)
		assert.True(t, builtIn)

		instance := p.NewPluginInstance(compat.UserContext{Admin: true}).(compat.BuiltInInstance)
		require.NoError(t, instance.ValidateAndSetConfig(instance.DefaultConfig()), info.Name)

		raw, err := yaml.Marshal(instance.DefaultConfig())
		require.NoError(t, err)
		settings := map[string]any{}
		require.NoError(t, yaml.Unmarshal(raw, &settings))
		keys := map[string]bool{}
		for _, field := range instance.Panel().Fields {
			keys[field.Key] = true
			assert.Contains(t, settings, field.Key, info.Name)
			assert.NotEmpty(t, field.Label)
		}
		for key := range settings {
			assert.True(t, keys[key], "%s: %s is missing from the form", info.Name, key)
		}
		assert.Equal(t, "Off", instance.Status().Text)
		assert.NotNil(t, instance.Status().Items)
		assert.Equal(t, compat.HasSupport(instance, compat.Webhooker), instance.Panel().WebhookPath != "")
	}
	assert.Len(t, seen, 6)
}

func TestInstanceRunsOnlyForItsOwner(t *testing.T) {
	old := startDelay
	startDelay = 10 * time.Millisecond
	defer func() { startDelay = old }()

	instance := definitions[0].NewPluginInstance(compat.UserContext{Admin: false}).(*instance)
	assert.Error(t, instance.Enable())

	admin := true
	var mu sync.Mutex
	instance.SetAdminCheck(func() bool { mu.Lock(); defer mu.Unlock(); return admin })
	b := newBench()
	instance.SetMessageHandler(b)
	instance.SetStorageHandler(b)
	assert.Error(t, instance.CheckNow(), "it is off")

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	conf := instance.DefaultConfig().(*uptimeConfig)
	conf.Checks = []uptimeCheck{{Address: listener.Addr().String()}}
	require.NoError(t, instance.ValidateAndSetConfig(conf))
	require.NoError(t, instance.Enable())
	require.NoError(t, instance.Enable(), "turning on twice is harmless")
	assert.Eventually(t, func() bool { return instance.Status().Text == "1 of 1 answering" }, 5*time.Second, 10*time.Millisecond)
	require.NoError(t, instance.CheckNow())

	mu.Lock()
	admin = false
	mu.Unlock()
	assert.Contains(t, instance.Status().Text, "Only administrators")
	require.NoError(t, instance.Disable())
	require.NoError(t, instance.Disable())
	assert.Equal(t, "Off", instance.Status().Text)
}

func TestUptime(t *testing.T) {
	code := 200
	var mu sync.Mutex
	answer := func(value int) { mu.Lock(); code = value; mu.Unlock() }
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.WriteHeader(code)
	}))
	defer site.Close()

	b := newBench()
	u := newUptime(b.host())
	set(t, u, func(c *uptimeConfig) { c.Checks = []uptimeCheck{{Name: "Site", Address: site.URL}} })
	run(u)
	assert.Empty(t, b.titles())
	answer(401)
	run(u)
	assert.Equal(t, "1 of 1 answering", u.status().Text, "a sign-in page is a working service")

	answer(502)
	run(u)
	assert.Empty(t, b.titles(), "one failure can be a hiccup")
	assert.Equal(t, compat.ToneWaiting, u.status().Items[0].Tone)
	b.clock = b.clock.Add(time.Minute)
	run(u)
	down := b.take()
	require.Len(t, down, 1)
	assert.Equal(t, "Site is down", down[0].Title)
	assert.Equal(t, "It answered with an error (HTTP 502).", down[0].Message)
	assert.Equal(t, priorityProblem, down[0].Priority)
	run(u)
	assert.Empty(t, b.titles(), "an outage is announced once")

	// A restart of Monita must not announce it again, and must still know when it began.
	u = newUptime(b.host())
	set(t, u, func(c *uptimeConfig) { c.Checks = []uptimeCheck{{Name: "Site", Address: site.URL}} })
	u.start()
	run(u)
	assert.Empty(t, b.titles())
	answer(200)
	b.clock = b.clock.Add(9 * time.Minute)
	run(u)
	up := b.take()
	require.Len(t, up, 1)
	assert.Equal(t, "Site is back", up[0].Title)
	assert.Equal(t, "It was down for 10 minutes.", up[0].Message)
	assert.Less(t, up[0].Priority, priorityProblem)
	run(u)
	assert.Empty(t, b.titles())
}

func TestUptimeGroupsOutagesAndRetriesDelivery(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closed := listener.Addr().String()
	listener.Close()
	self := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer self.Close()

	b := newBench()
	u := newUptime(b.host())
	set(t, u, func(c *uptimeConfig) {
		c.Failures = 1
		c.Checks = []uptimeCheck{{Name: "Port", Address: closed}, {Name: "Own certificate", Address: self.URL}}
	})
	b.fail = errors.New("no")
	run(u)
	b.fail = nil
	run(u)
	messages := b.take()
	require.Len(t, messages, 1, "a message that did not arrive is sent again")
	assert.Equal(t, "2 services are down", messages[0].Title)
	assert.Contains(t, messages[0].Message, "Port: The connection was refused")
	assert.Contains(t, messages[0].Message, "Own certificate: The certificate is not trusted")

	set(t, u, func(c *uptimeConfig) {
		c.Checks = []uptimeCheck{{Name: "Own certificate", Address: self.URL, SelfSigned: true}}
	})
	run(u)
	assert.Equal(t, []string{"Own certificate is back"}, b.titles())
}

func TestUptimeRefusesBadSettings(t *testing.T) {
	u := newUptime(newBench().host())
	for _, address := range []string{"example.com", "https://", "host:0", "host:99999", ":22"} {
		conf := u.defaults().(*uptimeConfig)
		conf.Checks = []uptimeCheck{{Address: address}}
		assert.Error(t, u.configure(conf), address)
	}
	conf := u.defaults().(*uptimeConfig)
	conf.Every = 1
	assert.Error(t, u.configure(conf))
	conf = u.defaults().(*uptimeConfig)
	conf.Checks = []uptimeCheck{{Address: "a:1"}, {Address: "a:1"}}
	assert.Error(t, u.configure(conf))
}

func TestDomainNames(t *testing.T) {
	for given, want := range map[string]string{
		"www.example.com": "example.com", "https://shop.example.co.uk/x": "example.co.uk",
		"EXAMPLE.org.": "example.org", "bücher.de": "xn--bcher-kva.de", "me.github.io": "github.io",
	} {
		got, err := domainName(given)
		assert.NoError(t, err, given)
		assert.Equal(t, want, got)
	}
	for _, bad := range []string{"com", "10.0.0.1", "", "co.uk"} {
		_, err := domainName(bad)
		assert.Error(t, err, bad)
	}
	for given, want := range map[string]string{"example.com": "example.com:443", "https://a.b:8443/x": "a.b:8443", "[::1]:993": "[::1]:993"} {
		got, err := hostPort(given)
		assert.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestDomainExpiry(t *testing.T) {
	b := newBench()
	expires := b.clock.Add(40 * 24 * time.Hour)
	asked, code := 0, 200
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dns.json" {
			fmt.Fprintf(w, `{"services":[[["com","net"],["http://%s/rdap/"]]]}`, r.Host)
			return
		}
		assert.Equal(t, "/rdap/domain/example.com", r.URL.Path)
		asked++
		if code != 200 {
			w.WriteHeader(code)
			return
		}
		fmt.Fprintf(w, `{"events":[{"eventAction":"registration","eventDate":"2001-01-01T00:00:00Z"},{"eventAction":"expiration","eventDate":%q}]}`, expires.Format(time.RFC3339))
	}))
	defer registry.Close()

	c := newCertificates(b.host()).(*certificates)
	c.registry = registry.URL + "/dns.json"
	set(t, c, func(conf *certificatesConfig) { conf.Domains = []string{"www.example.com", "example.xyz"} })
	c.run(context.Background(), false)
	assert.Empty(t, b.titles())
	status := c.status()
	assert.Contains(t, status.Items[0].Detail, "40 days left")
	assert.Contains(t, status.Items[1].Detail, "does not publish")

	c.run(context.Background(), false)
	assert.Equal(t, 1, asked, "registries are asked about once a day")

	step := func(days int) []compat.Message {
		b.clock = b.clock.Add(time.Duration(days) * 24 * time.Hour)
		c.run(context.Background(), false)
		return b.take()
	}
	first := step(10)
	require.Len(t, first, 1)
	assert.Equal(t, "example.com: domain name runs out in 30 days", first[0].Title)
	assert.Equal(t, priorityNotice, first[0].Priority)
	assert.Empty(t, step(1), "each warning comes once")
	assert.Len(t, step(15), 1)
	soon := step(8)
	require.Len(t, soon, 1)
	assert.Equal(t, priorityProblem, soon[0].Priority)

	expires = expires.Add(365 * 24 * time.Hour)
	renewed := step(1)
	require.Len(t, renewed, 1)
	assert.Equal(t, "example.com was renewed", renewed[0].Title)

	code = 500
	b.take()
	for range 5 {
		c.run(context.Background(), true)
	}
	assert.Equal(t, []string{"Can't check the domain name of example.com"}, b.titles())
	b.clock = expires.Add(time.Hour)
	c.run(context.Background(), false)
	assert.Equal(t, []string{"The domain name example.com has run out"}, b.titles(), "known dates still count when the registry is down")
}

func TestCertificateExpiry(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	end := server.Certificate().NotAfter

	b := newBench()
	b.clock = end.Add(-5*24*time.Hour - time.Hour)
	c := newCertificates(b.host())
	set(t, c, func(conf *certificatesConfig) { conf.Certificates = []string{server.URL} })
	run(c)
	messages := b.take()
	require.Len(t, messages, 1)
	assert.Contains(t, messages[0].Title, "certificate runs out in 5 days")
	assert.Equal(t, priorityProblem, messages[0].Priority)
	assert.Equal(t, "1 needs renewing", c.status().Text)
	b.clock = end.Add(time.Hour)
	run(c)
	assert.Contains(t, b.titles()[0], "has run out")
}

// fakeDocker answers like the Docker API.
type fakeDocker struct {
	mu         sync.Mutex
	containers map[string]*fakeContainer
	digest     string
}
type fakeContainer struct {
	id, status, health, policy, image string
	code, restarts                    int
	oom                               bool
}

func (f *fakeDocker) change(fn func()) { f.mu.Lock(); defer f.mu.Unlock(); fn() }

func (f *fakeDocker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := r.URL.Path
	switch {
	case p == "/containers/json":
		list := []map[string]string{}
		for _, c := range f.containers {
			list = append(list, map[string]string{"Id": c.id})
		}
		_ = json.NewEncoder(w).Encode(list)
	case strings.HasPrefix(p, "/containers/"):
		for name, c := range f.containers {
			if p == "/containers/"+c.id+"/json" {
				state := map[string]any{"Status": c.status, "Running": c.status == "running", "ExitCode": c.code, "OOMKilled": c.oom}
				if c.health != "" {
					state["Health"] = map[string]string{"Status": c.health}
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"Id": c.id, "Name": "/" + name, "Image": "sha256:" + c.image, "RestartCount": c.restarts, "State": state,
					"Config":     map[string]string{"Image": c.image},
					"HostConfig": map[string]any{"RestartPolicy": map[string]string{"Name": c.policy}},
				})
				return
			}
		}
		w.WriteHeader(404)
	case strings.HasPrefix(p, "/images/"):
		digests := []string{"ghcr.io/x/app@sha256:old"}
		if strings.Contains(p, "local") {
			digests = nil
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"RepoDigests": digests})
	case p == "/distribution/ghcr.io/x/app:latest/json":
		fmt.Fprintf(w, `{"Descriptor":{"digest":%q}}`, f.digest)
	default:
		w.WriteHeader(404)
	}
}

func TestDocker(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "docker.sock")
	listener, err := net.Listen("unix", socket)
	require.NoError(t, err)
	web := &fakeContainer{id: "1", status: "running", policy: "unless-stopped", image: "ghcr.io/x/app:latest"}
	fake := &fakeDocker{digest: "sha256:old", containers: map[string]*fakeContainer{
		"web":    web,
		"build":  {id: "2", status: "running", image: "local"},
		"off":    {id: "3", status: "exited", policy: "always", image: "local"},
		"backup": {id: "4", status: "running", policy: "always", image: "local"},
	}}
	server := &http.Server{Handler: fake}
	go server.Serve(listener)

	b := newBench()
	d := newDocker(b.host()).(*dockerWatch)
	set(t, d, func(c *dockerConfig) { c.Address = socket; c.Ignore = []string{"back*"} })
	tick := func() []string {
		b.clock = b.clock.Add(dockerEvery)
		d.run(context.Background(), false)
		return b.titles()
	}
	assert.Empty(t, tick(), "what was stopped before is not news")
	assert.Equal(t, "1 of 2 running, 1 one-time container left out", d.status().Text)

	fake.change(func() { web.status = "exited"; web.code = 1 })
	assert.Empty(t, tick(), "it may just be restarting")
	assert.Equal(t, []string{"web stopped"}, tick())
	assert.Empty(t, tick())
	fake.change(func() { web.status = "running" })
	assert.Equal(t, []string{"web is running again"}, tick())

	fake.change(func() { web.health = "unhealthy" })
	assert.Equal(t, []string{"web is unhealthy"}, tick())
	fake.change(func() { web.health = "starting" })
	assert.Empty(t, tick())
	fake.change(func() { web.health = "healthy" })
	assert.Equal(t, []string{"web is healthy again"}, tick())

	for range 2 {
		fake.change(func() { web.restarts++ })
		assert.Empty(t, tick())
	}
	fake.change(func() { web.restarts++; web.status = "restarting" })
	assert.Equal(t, []string{"web keeps restarting"}, tick())
	fake.change(func() { web.restarts += 5 })
	assert.Empty(t, tick())
	fake.change(func() { web.status = "running" })
	b.clock = b.clock.Add(restartWindow)
	assert.Equal(t, []string{"web is running normally again"}, tick())

	// Updating removes the container and makes a new one with the same name.
	fake.change(func() { delete(fake.containers, "web") })
	assert.Empty(t, tick())
	fake.change(func() { web.id, web.restarts = "9", 0; fake.containers["web"] = web })
	assert.Empty(t, tick())
	fake.change(func() { delete(fake.containers, "off"); delete(fake.containers, "web") })
	assert.Empty(t, tick())
	assert.Empty(t, tick())
	assert.Equal(t, []string{"web was removed"}, tick())
	fake.change(func() { fake.containers["web"] = web })
	tick()

	fake.change(func() { fake.digest = "sha256:new" })
	b.clock = b.clock.Add(dockerUpdateEvery)
	assert.Equal(t, []string{"Update for web"}, tick())
	assert.Contains(t, d.status().Items[0].Detail, "update available")
	b.clock = b.clock.Add(dockerUpdateEvery)
	assert.Empty(t, tick(), "each update is announced once")
	fake.change(func() { fake.digest = "sha256:old" })
	b.clock = b.clock.Add(dockerUpdateEvery)
	assert.Empty(t, tick())
	assert.NotContains(t, d.status().Items[0].Detail, "update")

	server.Close()
	for range 3 {
		assert.Empty(t, tick())
	}
	assert.Equal(t, []string{"Monita can't reach Docker"}, tick())
	assert.Empty(t, tick())
	assert.Equal(t, "Can't reach Docker", d.status().Text)
}

func TestDockerSettings(t *testing.T) {
	d := newDocker(newBench().host())
	for address, good := range map[string]bool{
		"": true, "/run/docker.sock": true, "tcp://proxy:2375": true, "http://proxy:2375": true, "proxy:2375": false, "unix://": false, "ftp://x": false,
	} {
		conf := d.defaults().(*dockerConfig)
		conf.Address = address
		assert.Equal(t, good, d.configure(conf) == nil, address)
	}
	assert.Equal(t, "ghcr.io/x/app:latest", escapeImage("ghcr.io/x/app:latest"))
	assert.Equal(t, "a%3Fb/c", escapeImage("a?b/c"))
}

func TestWeather(t *testing.T) {
	b := newBench()
	type record = map[string]any
	ends := b.clock.Add(45 * time.Minute).Format(time.RFC3339)
	walker := []record{
		{"id": "aaaaaaaaaaaa", "event": "Tornado Warning", "severity": "Extreme", "area": "Walker", "expires_at": ends, "active": true},
		{"id": "bbbbbbbbbbbb", "event": "Flood Warning", "severity": "Severe", "area": "Walker", "expires_at": ends, "active": false},
	}
	stale, code := false, 200
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code != 200 {
			w.WriteHeader(code)
			return
		}
		var body any
		switch r.URL.Path {
		case "/api/counties":
			body = map[string]any{"counties": [][]any{{"01127", "Walker County, AL", "walker-al", 2}, {"22071", "Orleans Parish, LA", "orleans-la", 0}, {"01115", "St. Clair County, AL", "st-clair-al", 0}}}
		case "/api/alerts":
			body = map[string]any{"data_available": true, "stale": stale}
		case "/api/counties/walker-al":
			body = map[string]any{"records": walker}
		case "/api/counties/st-clair-al":
			body = map[string]any{"records": walker[:min(1, len(walker))]}
		case "/api/counties/orleans-la":
			body = map[string]any{"records": []record{}}
		case "/api/records/aaaaaaaaaaaa":
			body = map[string]any{"headline": "Tornado Warning until 1 PM", "official": map[string]any{"What to do": "TAKE COVER NOW", "Office": "BMX"}}
		default:
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer site.Close()
	t.Setenv(EnvWeatherSite, site.URL+"/")

	w := newWeather(b.host())
	assert.Equal(t, "Add a county", w.status().Text)
	set(t, w, func(c *weatherConfig) {
		c.Counties = []string{"walker, al", "Saint Clair County, AL", "Orleans LA", "Atlantis, ZZ"}
	})
	run(w)
	messages := b.take()
	require.Len(t, messages, 1, "one alert for two of your counties is one message")
	assert.Equal(t, "Tornado Warning: Walker County, AL; St. Clair County, AL", messages[0].Title)
	assert.Equal(t, 10, messages[0].Priority)
	assert.Contains(t, messages[0].Message, "TAKE COVER NOW")
	assert.Contains(t, fmt.Sprint(messages[0].Extras), site.URL+"/record/aaaaaaaaaaaa")
	assert.Equal(t, "1 active alert, 1 county not found", w.status().Text)
	run(w)
	assert.Empty(t, b.titles())

	walker = append([]record{
		{"id": "cccccccccccc", "event": "Severe Thunderstorm Watch", "severity": "Severe", "area": "Walker", "expires_at": ends, "active": true},
		{"id": "dddddddddddd", "event": "High Wind Warning", "severity": "Severe", "area": "Walker area", "expires_at": ends, "active": true},
	}, walker...)
	set(t, w, func(c *weatherConfig) { c.Counties = []string{"walker-al"}; c.Show = "warnings" })
	run(w)
	messages = b.take()
	require.Len(t, messages, 1)
	assert.Equal(t, "High Wind Warning: Walker County, AL", messages[0].Title)
	assert.Equal(t, "Walker area", messages[0].Message, "it goes out without the details")
	assert.Equal(t, priorityProblem, messages[0].Priority)

	walker, stale = nil, true
	for range weatherFailures + 2 {
		run(w)
	}
	assert.Equal(t, []string{"Weather alerts are not coming in"}, b.titles())
	stale = false
	run(w)
	assert.Equal(t, []string{"Weather alerts are coming in again"}, b.titles())
	assert.Equal(t, "No active alerts", w.status().Text)
	code = 401
	run(w)
	assert.Contains(t, w.status().Text, "signed-in members")
}

func post(t *testing.T, w worker, body string, headers ...string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	engine := gin.New()
	engine.POST("/events", w.(receiver).receive)
	request := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	for index := 0; index+1 < len(headers); index += 2 {
		request.Header.Set(headers[index], headers[index+1])
	}
	engine.ServeHTTP(recorder, request)
	return recorder.Code
}

func sign(body, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestAGCMEvents(t *testing.T) {
	b := newBench()
	a := newAGCM(b.host())
	set(t, a, func(c *agcmConfig) { c.Secret = "s3cret"; c.Level = "error" })
	event := func(id, kind, severity, title string) string {
		return fmt.Sprintf(`{"id":%q,"event":%q,"severity":%q,"title":%q,"message":"","cluster":"Home","node":"dns1","subject":"n1","timestamp":"2026-12-30T12:00:00Z","source":"adguard-cluster-manager"}`, id, kind, severity, title)
	}
	send := func(body string) int { return post(t, a, body, "X-AGCM-Signature", sign(body, "s3cret")) }

	offline := event("ev1", "node.offline", "critical", "dns1 is offline")
	assert.Equal(t, 401, post(t, a, offline))
	assert.Equal(t, 401, post(t, a, offline, "X-AGCM-Signature", sign(offline, "wrong")))
	assert.Equal(t, 401, post(t, a, offline, "X-AGCM-Signature", "nonsense"))
	assert.Empty(t, b.titles())

	b.fail = errors.New("no")
	assert.Equal(t, 503, send(offline))
	b.fail = nil
	assert.Equal(t, 204, send(offline), "the cluster tries again")
	assert.Equal(t, 204, send(offline))
	messages := b.take()
	require.Len(t, messages, 1, "a repeated delivery is one message")
	assert.Equal(t, 9, messages[0].Priority)
	assert.Equal(t, "1 problem not over yet", a.status().Text)

	assert.Equal(t, 204, send(event("ev2", "config.drift", "warning", "Changed by hand")))
	assert.Empty(t, b.titles(), "below the chosen level")
	assert.Equal(t, 204, send(event("ev3", "node.online", "info", "dns1 is back online")))
	assert.Equal(t, []string{"dns1 is back online"}, b.titles(), "the end of a problem always comes through")
	assert.Equal(t, "Receiving events", a.status().Text)
	assert.Len(t, a.status().Items, 3)

	assert.Equal(t, 400, send("{}"))
	assert.Equal(t, 400, send("nope"))
	assert.Equal(t, 413, send(strings.Repeat("x", maxEventBody+1)))
}

func TestAGCMClusterNotAnswering(t *testing.T) {
	node := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/health", r.URL.Path)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	node.Config.ErrorLog = nil
	node.TLS.MinVersion = tls.VersionTLS12
	b := newBench()
	a := newAGCM(b.host())
	set(t, a, func(c *agcmConfig) { c.Nodes = []string{node.URL, "https://127.0.0.1:1"} })
	run(a)
	run(a)
	assert.Empty(t, b.titles(), "one node is enough")
	assert.Equal(t, "1 of 2 nodes answering", a.status().Text)
	node.Close()
	run(a)
	assert.Empty(t, b.titles())
	run(a)
	run(a)
	assert.Equal(t, []string{"Your DNS cluster is not answering"}, b.titles())

	conf := a.defaults().(*agcmConfig)
	conf.Nodes = []string{"192.168.0.11"}
	require.NoError(t, a.configure(conf))
	assert.Equal(t, []string{"https://192.168.0.11:8443"}, a.(*agcm).conf.Nodes)
}

func TestRepoDepot(t *testing.T) {
	b := newBench()
	r := newRepoDepot(b.host())
	set(t, r, func(c *repoDepotConfig) { c.News = false })
	event := func(kind, title, link string) string {
		return fmt.Sprintf(`{"title":%q,"message":"1.0 → 1.1 on nas","link":%q,"event":%q,"app":"The Repo Depot","time":"2026-12-30T12:00:00Z"}`, title, link, kind)
	}
	assert.Equal(t, 204, post(t, r, event("package", "Update for Jellyfin", "http://nas:8470/apps/4")))
	assert.Equal(t, 204, post(t, r, event("warning", "nas went offline", "javascript:alert(1)")))
	assert.Equal(t, 204, post(t, r, event("star", "x on GitHub", "")))
	assert.Equal(t, 204, post(t, r, event("test", "The Repo Depot test", "/settings")))
	messages := b.take()
	require.Len(t, messages, 3)
	assert.Equal(t, priorityNotice, messages[0].Priority)
	assert.Contains(t, fmt.Sprint(messages[0].Extras), "http://nas:8470/apps/4")
	assert.Equal(t, priorityProblem, messages[1].Priority)
	assert.Nil(t, messages[1].Extras, "only web links are passed on")
	assert.Equal(t, "The Repo Depot test", messages[2].Title)
	assert.Len(t, r.status().Items, 4)
	assert.Equal(t, 400, post(t, r, `{"username":"x","embeds":[]}`), "the Discord format is not understood")
}
