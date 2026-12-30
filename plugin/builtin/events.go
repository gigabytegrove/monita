package builtin

import (
	"slices"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
)

const (
	eventsKept = 20
	idsKept    = 300
)

// pastEvent is one line in the list of recent events.
type pastEvent struct {
	At    time.Time `json:"at"`
	Tone  string    `json:"tone"`
	Title string    `json:"title"`
	From  string    `json:"from"`
}

func recentItems(events []pastEvent, now time.Time) []compat.StatusItem {
	items := make([]compat.StatusItem, 0, len(events))
	for _, event := range slices.Backward(events) {
		detail := span(now.Sub(event.At)) + " ago"
		if event.From != "" {
			detail = event.From + ", " + detail
		}
		items = append(items, compat.StatusItem{Tone: event.Tone, Title: event.Title, Detail: detail})
	}
	return items
}
