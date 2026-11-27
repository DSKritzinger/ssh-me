package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type page int

const (
	homePage page = iota
	aboutPage
	experiencePage
	contactPage
)

const siteName = "DANIELSTRAUSSKRITZINGER.SSH"

type model struct {
	page         page
	bannerLength int
}

type bannerTickMsg struct{}

func nextBannerTick() tea.Cmd {
	return tea.Tick(65*time.Millisecond, func(time.Time) tea.Msg {
		return bannerTickMsg{}
	})
}

func (m model) Init() tea.Cmd {
	return nextBannerTick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "h", "esc":
			m.page = homePage
		case "a":
			m.page = aboutPage
		case "e":
			m.page = experiencePage
		case "c":
			m.page = contactPage
		case "q", "ctrl+c":
			return m, tea.Quit

		}

	case bannerTickMsg:
		m.bannerLength = min(m.bannerLength+3, len(siteName))
		if m.bannerLength < len(siteName) {
			return m, nextBannerTick()
		}
	}

	return m, nil
}
