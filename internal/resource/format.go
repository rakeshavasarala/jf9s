package resource

import (
	"time"

	tui "github.com/rakeshavasarala/tui9s/resource"
)

func FormatBytes(n int64) string   { return tui.FormatBytes(n) }
func ParseSize(s string) int64     { return tui.ParseSize(s) }
func FormatAge(t time.Time) string { return tui.FormatAge(t) }
func ParseTime(s string) time.Time { return tui.ParseTime(s) }
func ShortSHA(s string) string     { return tui.ShortSHA(s) }
func Comma(n int64) string         { return tui.Comma(n) }
func AsString(v any) string        { return tui.AsString(v) }
func AsInt(v any) int64            { return tui.AsInt(v) }
