package resource

import (
	"encoding/json"
	"sync"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/client/access"
	"github.com/rakeshavasarala/jf9s/internal/client/artifactory"
	"github.com/rakeshavasarala/jf9s/internal/client/system"
	"github.com/rakeshavasarala/jf9s/internal/client/xray"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type Backend struct {
	Client        *client.Client
	RT            *artifactory.API
	XR            *xray.API
	AC            *access.API
	SY            *system.API
	Contexts      []config.Context
	Current       config.Context
	Caps          Capabilities
	XrayAvailable bool
	Platform      model.PlatformInfo
	Logs          *LogBuffer
	SavedAQL      map[string]string
	OnSwitch      func(id string) error
	OnPing        func(id string) string
}

func NewBackend(c *client.Client, contexts []config.Context, current config.Context) *Backend {
	return &Backend{
		Client:   c,
		RT:       artifactory.New(c),
		XR:       xray.New(c),
		AC:       access.New(c),
		SY:       system.New(c),
		Contexts: contexts,
		Current:  current,
		Logs:     NewLogBuffer(500),
		SavedAQL: map[string]string{},
		Caps: Capabilities{
			User:          current.User,
			ReadOnly:      c.ReadOnly(),
			WritesEnabled: !c.ReadOnly(),
		},
	}
}

type LogBuffer struct {
	mu      sync.Mutex
	entries []client.LogEntry
	max     int
}

func NewLogBuffer(max int) *LogBuffer {
	return &LogBuffer{max: max}
}

func (l *LogBuffer) Add(e client.LogEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, e)
	if len(l.entries) > l.max {
		l.entries = l.entries[len(l.entries)-l.max:]
	}
}

func (l *LogBuffer) Entries() []client.LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]client.LogEntry, len(l.entries))
	copy(out, l.entries)
	return out
}

func prettyJSON(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return []byte("{}")
	}
	return b
}
