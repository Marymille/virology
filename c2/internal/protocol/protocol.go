package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
)

var allowedCommands = map[string]struct{}{
	"status":       {},
	"heartbeat":    {},
	"get_demo_log": {},
}

type Message struct {
	Kind    string         `json:"kind"`
	AgentID string         `json:"agent_id"`
	Payload map[string]any `json:"payload"`
}

func (message Message) Encode() ([]byte, error) {
	raw, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func Decode(raw []byte) (Message, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(bytes.TrimSpace(raw), &fields); err != nil {
		return Message{}, err
	}
	if fields == nil {
		return Message{}, errors.New("message must be an object")
	}
	for _, field := range []string{"kind", "agent_id", "payload"} {
		if _, ok := fields[field]; !ok {
			return Message{}, errors.New("message fields are incomplete")
		}
	}

	var message Message
	if err := json.Unmarshal(raw, &message); err != nil {
		return Message{}, err
	}
	if message.Payload == nil {
		return Message{}, errors.New("payload must be an object")
	}
	if message.Kind == "" || message.AgentID == "" {
		return Message{}, errors.New("message fields are incomplete")
	}
	var payloadType map[string]json.RawMessage
	if err := json.Unmarshal(fields["payload"], &payloadType); err != nil || payloadType == nil {
		return Message{}, errors.New("payload must be an object")
	}
	return message, nil
}

func ValidateCommand(command string) bool {
	_, ok := allowedCommands[command]
	return ok
}
