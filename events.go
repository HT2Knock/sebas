package main

type eventType int

const (
	eventText eventType = iota
	eventTextDone
	eventToolCall
	eventToolResult
	eventDone
	eventError
)

type streamEvent struct {
	err        error
	text       string
	toolCallID string
	toolName   string
	toolArgs   string
	toolResult string
	history    []*message
	typ        eventType
}

type streamEventMsg struct {
	event streamEvent
}

type startStreamMsg struct {
	ch chan streamEvent
}
