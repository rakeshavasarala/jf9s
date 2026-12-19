# ADR-0001: Use tview for the terminal UI

## Status

Accepted

## Context

jf9s is a k9s-style terminal UI. The two realistic Go TUI stacks are tview (used by k9s) and Bubble Tea. jf9s needs large, constantly refreshing tables, nested pages, a command bar, confirm dialogs and skins.

## Decision

Use `github.com/rivo/tview` with `github.com/gdamore/tcell/v2`. tview's virtualised tables handle 100k+ rows, and its focus/page model matches k9s. Bubble Tea is pleasant for small apps, but large refreshing tables and nested pages are where tview is stronger.

## Consequences

- Layout, keymaps, skins and the command bar can follow proven k9s patterns without copying k9s source.
- `internal/resource` and `internal/model` must never import tview or tcell, so the data layer stays testable without a screen.
