package controller

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"virology/c2/internal/protocol"
)

func TestKillSwitchDisablesLab(t *testing.T) {
	session := NewSession()
	if session.State()["enabled"] != true {
		t.Fatal("new session should be enabled")
	}
	session.KillSwitch()
	if session.State()["enabled"] != false {
		t.Fatal("kill switch did not disable the session")
	}
	audit := session.Audit()
	if audit[len(audit)-1]["action"] != "kill_switch" {
		t.Fatal("kill switch event was not audited")
	}
	if _, err := session.SimulateCapability("keylogging"); err == nil {
		t.Fatal("simulation should be rejected after kill switch")
	}
}

func TestCapabilitiesAreSyntheticOnly(t *testing.T) {
	session := NewSession()
	for capability, details := range SimulatedCapabilities {
		result, err := session.SimulateCapability(capability)
		if err != nil {
			t.Fatal(err)
		}
		if result["technique"] != details.Technique || result["simulated"] != "true" {
			t.Errorf("unexpected simulation result for %q: %#v", capability, result)
		}
	}
	if got := len(session.Audit()); got != len(SimulatedCapabilities) {
		t.Fatalf("audit has %d events, want %d", got, len(SimulatedCapabilities))
	}
}

func TestExecuteUsesOnlyWhitelistedCommand(t *testing.T) {
	session := NewSession()
	if _, err := session.Execute("powershell"); err == nil {
		t.Fatal("unlisted command was not refused")
	}

	controllerSide, agentSide := net.Pipe()
	defer agentSide.Close()
	hello, _ := (protocol.Message{Kind: "hello", AgentID: "demo-agent", Payload: map[string]any{"mode": "simulation"}}).Encode()
	go func() { _, _ = agentSide.Write(hello) }()
	if err := session.Attach(controllerSide); err != nil {
		t.Fatal(err)
	}
	defer controllerSide.Close()

	go func() {
		reader := bufio.NewReader(agentSide)
		_, _ = reader.ReadString('\n')
		response, _ := (protocol.Message{Kind: "result", AgentID: "demo-agent", Payload: map[string]any{"alive": true}}).Encode()
		_, _ = agentSide.Write(response)
	}()
	result, err := session.Execute("heartbeat")
	if err != nil {
		t.Fatal(err)
	}
	if result["alive"] != true {
		t.Fatalf("unexpected command response: %#v", result)
	}
}

func TestDashboardAPI(t *testing.T) {
	session := NewSession()
	request := httptest.NewRequest("POST", "/api/simulate?capability=keylogging", nil)
	response := httptest.NewRecorder()
	handler(session).ServeHTTP(response, request)
	if response.Code != 200 {
		t.Fatalf("simulate status = %d, want 200", response.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	data := body["data"].(map[string]any)
	if data["simulated"] != "true" {
		t.Fatalf("simulation response is not marked synthetic: %#v", body)
	}

	request = httptest.NewRequest("GET", "/api/kill-switch", nil)
	response = httptest.NewRecorder()
	handler(session).ServeHTTP(response, request)
	if response.Code != 405 {
		t.Fatalf("GET kill-switch status = %d, want 405", response.Code)
	}

	request = httptest.NewRequest("POST", "/api/kill-switch", nil)
	response = httptest.NewRecorder()
	handler(session).ServeHTTP(response, request)
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"ok":true`) {
		t.Fatalf("unexpected kill-switch response: %d %s", response.Code, response.Body.String())
	}
}

func TestDashboardServesReactApp(t *testing.T) {
	response := httptest.NewRecorder()
	handler(NewSession()).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))

	if response.Code != 200 {
		t.Fatalf("dashboard status = %d, want 200", response.Code)
	}
	if response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("dashboard content type = %q", response.Header().Get("Content-Type"))
	}
	if !strings.Contains(response.Body.String(), `<div id="root"></div>`) {
		t.Fatal("dashboard response does not contain the React app root")
	}
}
