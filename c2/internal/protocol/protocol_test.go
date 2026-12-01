package protocol

import (
	"bytes"
	"testing"
)

func TestMessageRoundTrip(t *testing.T) {
	original := Message{Kind: "result", AgentID: "demo-agent", Payload: map[string]any{"alive": true}}
	encoded, err := original.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(bytes.TrimSpace(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Kind != original.Kind || decoded.AgentID != original.AgentID || decoded.Payload["alive"] != true {
		t.Fatalf("round trip mismatch: %#v", decoded)
	}
}

func TestOnlyDemoCommandsAreAllowed(t *testing.T) {
	for _, command := range []string{"status", "heartbeat", "get_demo_log"} {
		if !ValidateCommand(command) {
			t.Errorf("expected %q to be allowed", command)
		}
	}
	for _, command := range []string{"whoami", "powershell"} {
		if ValidateCommand(command) {
			t.Errorf("expected %q to be refused", command)
		}
	}
}

func TestDecodeRejectsInvalidPayload(t *testing.T) {
	for _, input := range []string{
		`{"kind":"hello","agent_id":"demo-agent"}`,
		`{"kind":"hello","agent_id":"demo-agent","payload":[]}`,
		`{"kind":"hello","agent_id":"demo-agent","payload":null}`,
	} {
		if _, err := Decode([]byte(input)); err == nil {
			t.Errorf("expected malformed message to be rejected: %s", input)
		}
	}
}
