package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNavigation(t *testing.T) {
	tests := []struct {
		name string
		from page
		key  rune
		want page
	}{
		{"About", homePage, 'a', aboutPage},
		{"Experience", homePage, 'e', experiencePage},
		{"Contact", homePage, 'c', contactPage},
		{"Home", experiencePage, 'h', homePage},
		{"Escape", contactPage, tea.KeyEscape, homePage},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m := model{page: test.from}
			next, _ := m.Update(tea.KeyPressMsg{Code: test.key})
			if got := next.(model).page; got != test.want {
				t.Fatalf("page = %v, want %v", got, test.want)
			}
		})
	}
}

func TestQuit(t *testing.T) {
	m := model{}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q'})
	if cmd == nil {
		t.Fatal("q returned no command")
	}
	if msg := cmd(); msg != (tea.QuitMsg{}) {
		t.Fatalf("q returned %T, want tea.QuitMsg", msg)
	}
}
