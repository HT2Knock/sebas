package main

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func formatHistory(messages []message, streamingText string, pendingTool *message) string {
	var b strings.Builder
	for _, msg := range messages {
		switch msg.Role {
		case msgUser:
			b.WriteString(userStyle.Render("You:"))
			b.WriteString("  ")
			b.WriteString(msg.Content)

		case msgAssistant:
			b.WriteString(assistantStyle.Render("Assistant:"))
			b.WriteString("  ")
			b.WriteString(msg.Content)

		case msgToolCall:
			b.WriteString(toolStyle.Render("  " + symGear + " " + msg.ToolName + "(" + msg.ToolArgs + ")"))

		case msgToolResult:
			first, _, _ := strings.Cut(msg.Content, "\n")
			b.WriteString(resultStyle.Render("  " + symArrow + " " + first))
		}
		b.WriteString("\n\n")
	}
	if pendingTool != nil {
		b.WriteString(toolStyle.Render("  " + symGear + " " + pendingTool.ToolName + "(" + pendingTool.ToolArgs + ")..."))
		b.WriteString("\n\n")
	}
	if streamingText != "" {
		b.WriteString(assistantStyle.Render("Assistant:"))
		b.WriteString("  ")
		b.WriteString(streamingText)
		b.WriteString(cursorStyle.Render(" " + symCursor))
	}
	return b.String()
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
