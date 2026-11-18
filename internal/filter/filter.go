package filter

import "github.com/StrangerKLG/poweripscanner/internal/model"

func Hosts(in []model.Host, status string, selectedOnly bool) []model.Host {
	out := make([]model.Host, 0, len(in))
	for _, host := range in {
		if status != "" && status != "all" && string(host.Status) != status {
			continue
		}
		if selectedOnly && !host.Selected {
			continue
		}
		out = append(out, host)
	}
	return out
}
