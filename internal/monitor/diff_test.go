package monitor

import (
	"testing"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

func TestCompare(t *testing.T) {
	before := model.Snapshot{Hosts: []model.Host{{IP: "10.0.0.1", Status: model.StatusOnline}}}
	after := model.Snapshot{Hosts: []model.Host{{IP: "10.0.0.1", Status: model.StatusOffline}, {IP: "10.0.0.2", Status: model.StatusOnline}}}
	d := Compare(before, after)
	if len(d.Appeared) != 1 || len(d.Disappeared) != 1 {
		t.Fatalf("unexpected diff: %#v", d)
	}
}
