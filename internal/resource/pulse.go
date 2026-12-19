package resource

import (
	"context"
	"fmt"
	"time"
)

type pulseView struct{ b *Backend }

func NewPulse(b *Backend) Resource { return &pulseView{b: b} }

func (v *pulseView) Meta() Meta {
	return Meta{Name: "pulse", Aliases: []string{"health"}, Title: "Pulse", Refresh: RefreshTimed, IntervalSec: 10}
}

func (v *pulseView) Columns(wide bool) []Column {
	return []Column{
		col("SERVICE", 20, "string"),
		col("NODE", 16, "string"),
		col("STATE", 12, "string"),
		col("VERSION", 14, "string"),
		col("LATENCY", 10, "int"),
	}
}

func (v *pulseView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	var rows []Row
	health, lat, err := v.b.SY.Health(ctx)
	if err == nil {
		state := health.Router.State
		if state == "" {
			state = "HEALTHY"
		}
		rows = append(rows, pulseRow("router", health.Router.NodeID, state, "", lat))
		for _, svc := range health.Services {
			name := svc.ServiceID
			if name == "" {
				name = "service"
			}
			rows = append(rows, pulseRow(name, svc.NodeID, svc.State, "", 0))
		}
	}
	if body, plat, err := v.b.SY.ArtifactoryPing(ctx); err == nil {
		ver, _ := v.b.SY.ArtifactoryVersion(ctx)
		rows = append(rows, pulseRow("artifactory", "", body, ver.Version, plat))
	} else {
		rows = append(rows, pulseRow("artifactory", "", "ERROR", "", 0))
	}
	if body, plat, err := v.b.SY.XrayPing(ctx); err == nil {
		ver, _ := v.b.SY.XrayVersion(ctx)
		rows = append(rows, pulseRow("xray", "", body, ver.XrayVersion, plat))
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func pulseRow(service, node, state, version string, lat time.Duration) Row {
	ms := lat.Milliseconds()
	latS := ""
	if lat > 0 {
		latS = fmt.Sprintf("%dms", ms)
	}
	return Row{
		Key:    service + "/" + node,
		Cells:  []string{service, node, state, version, latS},
		Sort:   []any{service, node, state, version, ms},
		Object: map[string]any{"service": service, "node": node, "state": state, "version": version, "latency_ms": ms},
	}
}

func (v *pulseView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *pulseView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *pulseView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *pulseView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
