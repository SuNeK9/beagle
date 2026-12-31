package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestNamespaceSort(t *testing.T) {
	older, newer := time.Unix(1, 0), time.Unix(2, 0)
	sortKey := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}}
	check := func(t *testing.T, v *reposView, order, names string) {
		t.Helper()
		var rows []string
		for _, row := range v.list.rows {
			rows = append(rows, row[0])
		}
		if got := strings.Join(rows, " "); got != names {
			t.Errorf("%s: got %s, want %s", order, got, names)
		}
		h := ansi.Strip(header(nil, v.hints(), 110))
		if !strings.Contains(h, "<o>") || !strings.Contains(h, "sort: "+order) {
			t.Errorf("missing sort hint %q in header:\n%s", order, h)
		}
	}

	t.Run("Docker Hub", func(t *testing.T) {
		v := newNamespaceView("org")
		v.update(nil, reposLoadedMsg{repos: []repoItem{
			{name: "c", pulls: 20, stars: 3, updated: newer},
			{name: "a", pulls: 10, stars: 3, updated: older},
			{name: "b", pulls: 30, stars: 1},
		}})
		check(t, v, "[name]/pulls/stars/updated", "a b c")
		v.update(nil, sortKey)
		check(t, v, "name/[pulls]/stars/updated", "b c a")
		v.update(nil, sortKey)
		check(t, v, "name/pulls/[stars]/updated", "a c b")
		v.update(nil, sortKey)
		check(t, v, "name/pulls/stars/[updated]", "c a b")
		v.update(nil, sortKey)
		check(t, v, "[name]/pulls/stars/updated", "a b c")
	})

	t.Run("GHCR", func(t *testing.T) {
		v := newNamespaceView("org")
		v.update(nil, reposLoadedMsg{repos: []repoItem{
			{name: "a", updated: older},
			{name: "b", updated: newer},
		}})
		check(t, v, "[name]/updated", "a b")
		v.update(nil, sortKey)
		check(t, v, "name/[updated]", "b a")
		v.update(nil, sortKey)
		check(t, v, "[name]/updated", "a b")
	})
}
