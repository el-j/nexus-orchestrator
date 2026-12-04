package activity_network_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/activity_network"
)

func TestLMStudioActivityIncludesOnlyLoadedLLMInstances(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/models":
			fmt.Fprint(w, `{"models":[
				{"type":"llm","key":"downloaded","loaded_instances":[]},
				{"type":"embedding","key":"embed","loaded_instances":[{"id":"embed"}]},
				{"type":"llm","key":"loaded","loaded_instances":[{"id":"loaded-instance"}]}
			]}`)
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"downloaded"},{"id":"embed"},{"id":"loaded"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := unreachableURL(closed)
	reader := activity_network.NewNetworkProbeReaderWithURLs(srv.URL+"/v1", closedURL, closedURL)
	activities, err := reader.ReadActivities(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(activities) != 1 || activities[0].Model != "loaded-instance" {
		t.Fatalf("activities = %+v, want only loaded-instance", activities)
	}
}

func TestLMStudioActivityDoesNotTreatDownloadedModelsAsLoaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/models" {
			fmt.Fprint(w, `{"models":[{"type":"llm","key":"downloaded","loaded_instances":[]}]}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"downloaded"}]}`)
	}))
	defer srv.Close()
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := unreachableURL(closed)
	reader := activity_network.NewNetworkProbeReaderWithURLs(srv.URL+"/v1", closedURL, closedURL)
	activities, err := reader.ReadActivities(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(activities) != 0 {
		t.Fatalf("downloaded model reported as loaded: %+v", activities)
	}
}
