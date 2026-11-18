package monitor

import (
	"reflect"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

func Compare(before, after model.Snapshot) model.Diff {
	left := make(map[string]model.Host, len(before.Hosts))
	right := make(map[string]model.Host, len(after.Hosts))
	for _, host := range before.Hosts {
		left[host.IP] = host
	}
	for _, host := range after.Hosts {
		right[host.IP] = host
	}

	var diff model.Diff
	for ip, current := range right {
		previous, ok := left[ip]
		if !ok && current.Status == model.StatusOnline {
			diff.Appeared = append(diff.Appeared, current)
			continue
		}
		if ok && !reflect.DeepEqual(previous, current) {
			diff.Changed = append(diff.Changed, current)
		}
	}
	for ip, previous := range left {
		current, ok := right[ip]
		if previous.Status == model.StatusOnline && (!ok || current.Status != model.StatusOnline) {
			diff.Disappeared = append(diff.Disappeared, previous)
		}
	}
	return diff
}
