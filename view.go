package main

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func formatHistory(m *model) {
	contentWidth := m.terminalWidth - (viewportPaddingSide * 2)
	if contentWidth < 10 {
		contentWidth = 10
	}

	var b strings.Builder
	for i, msg := range m.history {
		if msg.Rendered != "" {
			b.WriteString(msg.Rendered)
			b.WriteString("\n\n")
			continue
		}

		var rendered strings.Builder
		switch msg.Role {
		case msgUser:
			rendered.WriteString(userStyle.Width(m.terminalWidth).Render(msg.Content))

		case msgAssistant:
			rendered.WriteString(renderMarkdown(msg.Content, contentWidth))

		case msgToolCall:
			rendered.WriteString(toolStyle.Render("  " + symGear + " " + msg.ToolName + "(" + msg.ToolArgs + ")"))

		case msgToolResult:
			first, _, _ := strings.Cut(msg.Content, "\n")
			rendered.WriteString(resultStyle.Render("  " + symArrow + " " + first))
		}

		s := rendered.String()
		m.history[i].Rendered = s
		b.WriteString(s)
		b.WriteString("\n\n")
	}

	if m.pendingTool != nil {
		b.WriteString(toolStyle.Render("  " + symGear + " " + m.pendingTool.ToolName + "(" + m.pendingTool.ToolArgs + ")..."))
		b.WriteString("\n\n")
	}

	if m.streamText != "" {
		b.WriteString(renderMarkdown(m.streamText, contentWidth))
		b.WriteString(cursorStyle.Render(" " + symCursor))
	}

	m.viewport.SetContent(messageStyle.Width(m.terminalWidth).Render(b.String()))
}

func renderFooter(loading bool, modelName string) string {
	if loading {
		return footerStyle.Render(symProcessing + " Processing  " + symSeparator + "  " + modelName)
	}
	return footerStyle.Render(modelName + "  " + symSeparator + "  ctrl+c to quit")
}

func renderView(m model) tea.View {
	m.viewport.Style = viewportStyle
	body := m.viewport.View()
	input := inputStyle.Render(m.input.View())
	footer := renderFooter(m.loading, m.cfg.Model)

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, body, input, footer))
	view.AltScreen = true
	return view
}
