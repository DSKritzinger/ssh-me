package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m model) View() tea.View {
	const footer = "\n\nh Home | q Quit"

	switch m.page {
	case aboutPage:
		return tea.NewView("About" + footer)
	case experiencePage:
		return tea.NewView("Experience" + footer)
	case contactPage:
		return tea.NewView("Contact" + footer)
	default:
		return tea.NewView(renderBanner(m.bannerLength) +
			"\n\na About\ne Experience\nc Contact\nq Quit")
	}
}

func renderBanner(visibleLength int) string {
	width := len(siteName)
	border := "+" + strings.Repeat("-", width+2) + "+"

	return fmt.Sprintf("%s\n| %-*s |\n%s",
		border, width, siteName[:visibleLength], border)
}
