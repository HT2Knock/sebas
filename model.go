package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	streamChan     chan streamEvent
	pendingTool    *message
	cfg            config
	streamText     string
	history        []message
	input          textinput.Model
	viewport       viewport.Model
	terminalWidth  int
	terminalHeight int
	loading        bool
	ready          bool
}

func initialModel(cfg config) model {
	ti := textinput.New()
	ti.Placeholder = "Ask something..."
	ti.Focus()

	return model{
		viewport: viewport.Model{},
		input:    ti,
		history:  []message{},
		loading:  false,
		cfg:      cfg,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	case startStreamMsg:
		m.streamChan = msg.ch
		return m, waitForStreamEvent(m.streamChan)
	case streamEventMsg:
		return m.handleStreamEvent(msg)
	case tea.WindowSizeMsg:
		return m.handleResize(msg)
	case cursor.BlinkMsg:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "enter":
		if m.loading {
			return m, nil
		}
		prompt := strings.TrimSpace(m.input.Value())
		if prompt == "" {
			return m, nil
		}
		m.history = append(m.history, message{Role: msgUser, Content: prompt})
		m.input.SetValue("")
		m.loading = true
		m.streamText = ""
		m.pendingTool = nil
		return m, startStreamCmd(m.cfg, m.history)
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) handleStreamEvent(msg streamEventMsg) (tea.Model, tea.Cmd) {
	evt := msg.event
	switch evt.typ {
	case eventText:
		m.streamText = evt.text
		m.viewport.SetContent(formatHistory(m.history, m.streamText, m.pendingTool))
		m.viewport.GotoBottom()
		return m, waitForStreamEvent(m.streamChan)

	case eventTextDone:
		m.history = append(m.history, message{Role: msgAssistant, Content: evt.text})
		m.streamText = ""
		m.viewport.SetContent(formatHistory(m.history, "", m.pendingTool))
		m.viewport.GotoBottom()
		return m, waitForStreamEvent(m.streamChan)

	case eventToolCall:
		m.pendingTool = &message{
			ToolName: evt.toolName,
			ToolArgs: evt.toolArgs,
		}
		m.viewport.SetContent(formatHistory(m.history, m.streamText, m.pendingTool))
		m.viewport.GotoBottom()
		return m, waitForStreamEvent(m.streamChan)

	case eventToolResult:
		m.history = append(m.history, message{
			Role:       msgToolCall,
			ToolCallID: evt.toolCallID,
			ToolName:   evt.toolName,
			ToolArgs:   evt.toolArgs,
		})
		m.history = append(m.history, message{
			Role:       msgToolResult,
			ToolCallID: evt.toolCallID,
			Content:    evt.toolResult,
		})
		m.pendingTool = nil
		m.viewport.SetContent(formatHistory(m.history, m.streamText, nil))
		m.viewport.GotoBottom()
		return m, waitForStreamEvent(m.streamChan)

	case eventDone:
		m.history = evt.history
		m.loading = false
		m.streamText = ""
		m.pendingTool = nil
		m.streamChan = nil
		m.input.Focus()
		m.viewport.SetContent(formatHistory(m.history, "", nil))
		m.viewport.GotoBottom()

	case eventError:
		m.history = append(m.history, message{
			Role:    msgAssistant,
			Content: fmt.Sprintf("Error: %v", evt.err),
		})
		m.loading = false
		m.streamText = ""
		m.pendingTool = nil
		m.streamChan = nil
		m.viewport.SetContent(formatHistory(m.history, "", nil))
		m.viewport.GotoBottom()
	}
	return m, nil
}

func (m model) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.terminalWidth = msg.Width
	m.terminalHeight = msg.Height
	m.input.SetWidth(msg.Width)

	if !m.ready {
		m.viewport = viewport.New(
			viewport.WithWidth(msg.Width),
			viewport.WithHeight(msg.Height-viewportInitOffset),
		)
		m.input.SetWidth(msg.Width - inputWidthOffset)
		m.ready = true
	} else {
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height - viewportResizeOffset)
	}

	return m, nil
}

func (m model) View() tea.View {
	return renderView(m)
}
