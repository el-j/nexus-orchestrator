package main

import (
	"context"
	"errors"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
	"nexus-orchestrator/internal/testutil/fakes"
)

type erroringReporter struct{}

func (erroringReporter) GetCapabilities(context.Context, string) (domain.Capabilities, error) {
	return domain.Capabilities{}, errors.New("boom")
}

func TestApp_GetCapabilities(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	app := NewApp(fakes.NewOrchestrator(), "x")
	if _, err := app.GetCapabilities(""); err == nil {
		t.Error("an app without a reporter says so")
	}
	app.withCapabilities(services.NewCapabilityService(domain.BuildInfo{Version: "1.2.3"}, nil, nil, true))
	got, err := app.GetCapabilities(domain.APIVersion)
	if err != nil || got.Build.Version != "1.2.3" || got.Compatibility == nil || !got.Compatibility.Compatible {
		t.Fatalf("got %+v, %v", got, err)
	}
	app.withCapabilities(erroringReporter{})
	if _, err := app.GetCapabilities(""); err == nil {
		t.Error("a reporter failure is passed on")
	}
}
