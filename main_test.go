package main

import (
	"context"
	"encoding/json"
	"testing"

	v2 "github.com/brokenbots/criteria-adapter-proto/criteria/v2"
	"github.com/brokenbots/criteria-go-adapter-sdk/adapterhost"
)

// collectingSender implements adapterhost.ExecuteEventSender and records every
// event the adapter sends.
type collectingSender struct {
	events []*v2.ExecuteEvent
}

var _ adapterhost.ExecuteEventSender = (*collectingSender)(nil)

func (s *collectingSender) Send(ev *v2.ExecuteEvent) error {
	s.events = append(s.events, ev)
	return nil
}

// results returns the result events recorded by the sender, failing the test
// if any recorded event is not a result.
func (s *collectingSender) result(t *testing.T) []*v2.ExecuteResult {
	t.Helper()
	results := make([]*v2.ExecuteResult, len(s.events))
	for i, ev := range s.events {
		res := ev.GetResult()
		if res == nil {
			t.Fatalf("expected a result event, got %T", ev.GetEvent())
		}
		results[i] = res
	}
	return results
}

func singleResult(t *testing.T, sender *collectingSender) *v2.ExecuteResult {
	t.Helper()
	results := sender.result(t)
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 result, got %d", len(results))
	}
	return results[0]
}

func executeWithInput(t *testing.T, name string) *collectingSender {
	t.Helper()
	input := map[string]string{}
	if name != "" {
		input["name"] = name
	}
	sender := &collectingSender{}
	err := greeterAdapter{}.Execute(context.Background(), &v2.ExecuteRequest{Input: input}, sender)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	return sender
}

func TestExecuteGreetsProvidedName(t *testing.T) {
	res := singleResult(t, executeWithInput(t, "Criteria"))
	if res.Outcome != "greet" {
		t.Errorf("outcome = %q, want %q", res.Outcome, "greet")
	}
	var outputs map[string]any
	if err := json.Unmarshal(res.OutputsJson, &outputs); err != nil {
		t.Fatalf("outputs_json not valid JSON: %v", err)
	}
	if got, ok := outputs["greeting"].(string); !ok || got != "Hello, Criteria!" {
		t.Errorf("greeting = %q (ok=%v), want %q", got, ok, "Hello, Criteria!")
	}
}

func TestExecuteDefaultsToHelloWorld(t *testing.T) {
	res := singleResult(t, executeWithInput(t, ""))
	var outputs map[string]any
	if err := json.Unmarshal(res.OutputsJson, &outputs); err != nil {
		t.Fatalf("outputs_json not valid JSON: %v", err)
	}
	if got, ok := outputs["greeting"].(string); !ok || got != "Hello, world!" {
		t.Errorf("greeting = %q (ok=%v), want %q", got, ok, "Hello, world!")
	}
}

func TestInfoDeclaresExecuteCapabilityAndMetadata(t *testing.T) {
	info, err := greeterAdapter{}.Info(context.Background(), &v2.InfoRequest{})
	if err != nil {
		t.Fatalf("Info returned error: %v", err)
	}
	if info.Name == "" || info.Version == "" || info.SourceUrl == "" {
		t.Errorf("Info metadata must be complete (name/version/source_url), got %+v", info)
	}
	found := false
	for _, c := range info.Capabilities {
		if c == "execute" {
			found = true
		}
	}
	if !found {
		t.Errorf("Info capabilities %v must include %q", info.Capabilities, "execute")
	}
}

func TestSessionLifecycleIsNoop(t *testing.T) {
	a := greeterAdapter{}
	open, err := a.OpenSession(context.Background(), &v2.OpenSessionRequest{})
	if err != nil || open == nil {
		t.Errorf("OpenSession = (%v, err %v), want (response, nil)", open, err)
	}
	if _, err := a.CloseSession(context.Background(), &v2.CloseSessionRequest{}); err != nil {
		t.Errorf("CloseSession error: %v", err)
	}
}
