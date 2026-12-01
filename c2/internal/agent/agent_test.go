package agent

import (
	"reflect"
	"testing"
)

func TestHandleCommandReturnsOnlyDemoPayloads(t *testing.T) {
	tests := []struct {
		command string
		key     string
		value   any
	}{
		{"status", "mode", "simulation"},
		{"heartbeat", "alive", true},
		{"get_demo_log", "events", []string{"DEMO_CREDENTIAL_ACCESS", "DEMO_PERSISTENCE"}},
	}
	for _, test := range tests {
		response := HandleCommand(test.command)
		if response.Kind != "result" {
			t.Errorf("%s returned kind %q", test.command, response.Kind)
		}
		if test.command == "get_demo_log" {
			if !reflect.DeepEqual(response.Payload["events"], test.value) {
				t.Errorf("%s returned %v, want %v", test.command, response.Payload["events"], test.value)
			}
			continue
		}
		if response.Payload[test.key] != test.value {
			t.Errorf("%s returned %v for %s", test.command, response.Payload[test.key], test.key)
		}
	}
}

func TestUnknownCommandIsRefused(t *testing.T) {
	response := HandleCommand("powershell")
	if response.Kind != "error" {
		t.Fatalf("unknown command returned kind %q", response.Kind)
	}
}
