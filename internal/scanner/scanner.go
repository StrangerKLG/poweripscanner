package scanner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StrangerKLG/poweripscanner/internal/model"
)

type Options struct {
	Network     string
	Concurrency int
	Timeout     time.Duration
	TCPPorts    []int
}

type Scanner struct{ options Options }

func New(options Options) (*Scanner, error) {
	if options.Concurrency <= 0 {
		options.Concurrency = 64
	}
	if options.Timeout <= 0 {
		options.Timeout = 700 * time.Millisecond
	}
	if len(options.TCPPorts) == 0 {
		options.TCPPorts = []int{22, 80, 443, 445, 3389, 5985, 8000, 8080, 8123}
	}
	_, network, err := net.ParseCIDR(options.Network)
	if err != nil {
		return nil, fmt.Errorf("invalid network: %w", err)
	}
	ones, bits := network.Mask.Size()
	if bits != 32 {
		return nil, errors.New("MVP currently supports IPv4 only")
	}
	if bits-ones > 16 {
		return nil, errors.New("network is larger than /16; refusing without a future explicit override")
	}
	return &Scanner{options: options}, nil
}

func (s *Scanner) Scan(ctx context.Context) (model.Snapshot, error) {
	started := time.Now().UTC()
	ips, err := hosts(s.options.Network)
	if err != nil {
		return model.Snapshot{}, err
	}
	jobs := make(chan net.IP)
	results := make(chan model.Host, len(ips))
	var wg sync.WaitGroup
	for i := 0; i < s.options.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				results <- s.probe(ctx, ip.String())
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, ip := range ips {
			select {
			case jobs <- ip:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	result := make([]model.Host, 0, len(ips))
	for host := range results {
		result = append(result, host)
	}
	if err := ctx.Err(); err != nil {
		return model.Snapshot{}, err
	}
	sort.Slice(result, func(i, j int) bool { return ipNumber(result[i].IP) < ipNumber(result[j].IP) })
	return model.Snapshot{ID: started.Format("20060102T150405.000000000Z"), Network: s.options.Network, StartedAt: started, EndedAt: time.Now().UTC(), Hosts: result}, nil
}

func (s *Scanner) probe(parent context.Context, ip string) model.Host {
	ctx, cancel := context.WithTimeout(parent, s.options.Timeout)
	defer cancel()
	started := time.Now()
	host := model.Host{IP: ip, Status: model.StatusOffline}
	online := ping(ctx, ip)
	for _, port := range s.options.TCPPorts {
		address := net.JoinHostPort(ip, strconv.Itoa(port))
		conn, err := (&net.Dialer{Timeout: s.options.Timeout / 2}).DialContext(ctx, "tcp", address)
		if err == nil {
			host.OpenTCP = append(host.OpenTCP, port)
			online = true
			conn.Close()
		}
		if ctx.Err() != nil {
			break
		}
	}
	if online {
		host.Status = model.StatusOnline
		host.Latency = time.Since(started).Milliseconds()
		if names, err := net.LookupAddr(ip); err == nil && len(names) > 0 {
			host.Hostname = strings.TrimSuffix(names[0], ".")
		}
		host.MAC = neighborMAC(ip)
	}
	return host
}

func ping(ctx context.Context, ip string) bool {
	args := []string{"-c", "1", "-W", "1", ip}
	if runtime.GOOS == "windows" {
		args = []string{"-n", "1", "-w", "700", ip}
	}
	return exec.CommandContext(ctx, "ping", args...).Run() == nil
}

func Ping(ctx context.Context, address string) (string, error) {
	ip := net.ParseIP(address)
	if ip == nil {
		return "", fmt.Errorf("invalid IP address %q", address)
	}
	args := []string{"-c", "4", "-W", "2", ip.String()}
	if runtime.GOOS == "windows" {
		args = []string{"-n", "4", "-w", "2000", ip.String()}
	}
	output, err := exec.CommandContext(ctx, "ping", args...).CombinedOutput()
	return string(output), err
}

func PingOnce(ctx context.Context, address string) (time.Duration, string, error) {
	ip := net.ParseIP(address)
	if ip == nil {
		return 0, "", fmt.Errorf("invalid IP address %q", address)
	}
	args := []string{"-c", "1", "-W", "1", ip.String()}
	if runtime.GOOS == "windows" {
		args = []string{"-n", "1", "-w", "1000", ip.String()}
	}
	started := time.Now()
	output, err := exec.CommandContext(ctx, "ping", args...).CombinedOutput()
	return time.Since(started), string(output), err
}

func neighborMAC(ip string) string {
	var out []byte
	var err error
	switch runtime.GOOS {
	case "linux":
		out, err = exec.Command("ip", "neigh", "show", ip).Output()
	case "windows":
		out, err = exec.Command("arp", "-a", ip).Output()
	default:
		return ""
	}
	if err != nil {
		return ""
	}
	return parseNeighborMAC(string(out))
}

func parseNeighborMAC(output string) string {
	fields := strings.Fields(output)
	for i, field := range fields {
		if field == "lladdr" && i+1 < len(fields) {
			return fields[i+1]
		}
		candidate := strings.ReplaceAll(field, "-", ":")
		if mac, err := net.ParseMAC(candidate); err == nil && len(mac) == 6 {
			return strings.ToLower(mac.String())
		}
	}
	return ""
}

func hosts(cidr string) ([]net.IP, error) {
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}
	var result []net.IP
	for current := ip.Mask(network.Mask); network.Contains(current); increment(current) {
		result = append(result, append(net.IP(nil), current...))
	}
	if len(result) > 2 {
		result = result[1 : len(result)-1]
	}
	return result, nil
}

func increment(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

func ipNumber(value string) uint32 {
	ip := net.ParseIP(value).To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func ParsePorts(value string) ([]int, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var ports []int
	scanner := bufio.NewScanner(strings.NewReader(value))
	scanner.Split(splitComma)
	for scanner.Scan() {
		p, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || p < 1 || p > 65535 {
			return nil, fmt.Errorf("invalid port %q", scanner.Text())
		}
		ports = append(ports, p)
	}
	return ports, scanner.Err()
}

func splitComma(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := strings.IndexByte(string(data), ','); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
