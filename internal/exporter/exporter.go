package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

func JSON(w io.Writer, snapshot model.Snapshot) error {
	return ValueJSON(w, snapshot)
}

func ValueJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func CSV(w io.Writer, hosts []model.Host) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"ip", "status", "hostname", "mac", "open_tcp", "latency_ms", "selected"}); err != nil {
		return err
	}
	for _, h := range hosts {
		ports := make([]string, len(h.OpenTCP))
		for i, p := range h.OpenTCP {
			ports[i] = strconv.Itoa(p)
		}
		if err := writer.Write([]string{h.IP, string(h.Status), h.Hostname, h.MAC, strings.Join(ports, ";"), fmt.Sprint(h.Latency), strconv.FormatBool(h.Selected)}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
