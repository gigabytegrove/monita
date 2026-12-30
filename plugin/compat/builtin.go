package compat

// BuiltInPlugin is implemented by plugins that are compiled into Monita. They
// are updated with Monita itself and cannot be uninstalled or replaced.
type BuiltInPlugin interface {
	Plugin
	// AdminOnly reports whether only administrators may use the plugin.
	AdminOnly() bool
}

// BuiltInInstance is a plugin instance with a settings form and a live status.
type BuiltInInstance interface {
	PluginInstance
	Panel() Panel
	Status() Status
	CheckNow() error
	// SetAdminCheck provides a live check of the owner's administrator role.
	SetAdminCheck(check func() bool)
}

// Panel describes the settings page of a built-in plugin.
type Panel struct {
	// Steps explains how to connect the other side, one step per entry.
	Steps []string `json:"steps"`
	// WebhookPath is set when the plugin receives events. It is relative to
	// the plugin's private address.
	WebhookPath string `json:"webhookPath,omitempty"`
	// CanCheck reports whether the plugin can check on demand.
	CanCheck bool    `json:"canCheck"`
	Fields   []Field `json:"fields"`
}

// Field types understood by the settings form.
const (
	FieldText   = "text"
	FieldSecret = "secret"
	FieldNumber = "number"
	FieldSwitch = "switch"
	FieldSelect = "select"
	FieldLines  = "lines"
	FieldRows   = "rows"
)

// Field is one setting. Key matches the setting's name in the YAML config.
type Field struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Help        string   `json:"help,omitempty"`
	Type        string   `json:"type"`
	Placeholder string   `json:"placeholder,omitempty"`
	Min         int      `json:"min,omitempty"`
	Max         int      `json:"max,omitempty"`
	Options     []Option `json:"options,omitempty"`
	// Fields holds the columns of a "rows" field.
	Fields []Field `json:"fields,omitempty"`
	// AddLabel is the button text of a "rows" field.
	AddLabel string `json:"addLabel,omitempty"`
}

// Option is one choice of a "select" field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Status tones.
const (
	ToneOK      = "ok"
	ToneProblem = "problem"
	ToneWaiting = "waiting"
)

// Status is what the plugin knows right now.
type Status struct {
	Tone  string       `json:"tone"`
	Text  string       `json:"text"`
	Items []StatusItem `json:"items"`
}

// StatusItem is one watched thing or one recent event.
type StatusItem struct {
	Tone   string `json:"tone"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}
