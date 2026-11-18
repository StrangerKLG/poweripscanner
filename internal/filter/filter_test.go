package filter

import (
	"testing"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

func TestHosts(t *testing.T) {
	hosts := []model.Host{{IP: "1", Status: model.StatusOnline, Selected: true}, {IP: "2", Status: model.StatusOffline}}
	if got := Hosts(hosts, "online", false); len(got) != 1 || got[0].IP != "1" {
		t.Fatalf("online filter: %#v", got)
	}
	if got := Hosts(hosts, "all", true); len(got) != 1 || got[0].IP != "1" {
		t.Fatalf("selected filter: %#v", got)
	}
}
