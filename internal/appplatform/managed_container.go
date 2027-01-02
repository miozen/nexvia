package appplatform

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Identify an optional service by its managed Compose project, never by a
// substring in an unrelated container name or image.
func findManagedContainer(ctx context.Context, appID, service string) (string, bool) {
	bin, err := exec.LookPath("docker")
	if err != nil {
		return "", false
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "ps", "-a", "--no-trunc", "--filter",
		"label=com.docker.compose.project=nexvia-app-"+appID, "--format", `{{.ID}}{{"\t"}}{{.Label "com.docker.compose.service"}}`).Output()
	if err != nil {
		return "", false
	}
	return selectManagedContainer(string(out), service)
}

func selectManagedContainer(raw, preferredService string) (string, bool) {
	var all, preferred []string
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.SplitN(strings.TrimSpace(line), "\t", 2)
		if len(fields) != 2 || len(fields[0]) != 64 {
			continue
		}
		all = append(all, fields[0])
		if fields[1] == preferredService {
			preferred = append(preferred, fields[0])
		}
	}
	if len(preferred) == 1 {
		return preferred[0], true
	}
	if len(all) == 1 {
		return all[0], true
	}
	return "", false
}

type publishedContainerPort struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

// Read the current Docker-published local endpoints for this exact owned
// container. Refuse uninstalled/stopped services and arbitrary targets.
func managedDiagnosticEndpoint(ctx context.Context, appID, container, protocol, requested string) (string, error) {
	if container == "" {
		return "", fmt.Errorf("managed component container unavailable")
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "container", "inspect", container).Output()
	if err != nil {
		return "", fmt.Errorf("cannot inspect managed component endpoint: %w", err)
	}
	var records []struct {
		Config struct {
			Labels map[string]string `json:"Labels"`
		} `json:"Config"`
		State struct {
			Running bool `json:"Running"`
		} `json:"State"`
		NetworkSettings struct {
			Ports map[string][]publishedContainerPort `json:"Ports"`
		} `json:"NetworkSettings"`
	}
	if err := json.Unmarshal(out, &records); err != nil || len(records) != 1 ||
		!records[0].State.Running || records[0].Config.Labels["com.docker.compose.project"] != "nexvia-app-"+appID {
		return "", fmt.Errorf("managed component is unavailable")
	}
	local := map[string]bool{"127.0.0.1": true, "::1": true}
	if addresses, err := net.InterfaceAddrs(); err == nil {
		for _, addr := range addresses {
			if ip, _, err := net.ParseCIDR(addr.String()); err == nil {
				local[ip.String()] = true
			}
		}
	}
	return selectDiagnosticEndpoint(records[0].NetworkSettings.Ports, local, protocol, requested)
}

func selectDiagnosticEndpoint(ports map[string][]publishedContainerPort, local map[string]bool, protocol, requested string) (string, error) {
	allowed := map[string]bool{}
	for port, bindings := range ports {
		if !strings.HasSuffix(port, "/"+protocol) {
			continue
		}
		for _, b := range bindings {
			host := b.HostIP
			switch host {
			case "", "0.0.0.0":
				host = "127.0.0.1"
			case "::":
				host = "::1"
			}
			ip := net.ParseIP(host)
			p, err := strconv.Atoi(b.HostPort)
			if ip == nil || !local[ip.String()] || err != nil || p < 1 || p > 65535 {
				continue
			}
			allowed[net.JoinHostPort(ip.String(), strconv.Itoa(p))] = true
		}
	}
	host, port, err := net.SplitHostPort(strings.TrimSpace(requested))
	if err == nil {
		ip := net.ParseIP(host)
		p, err := strconv.Atoi(port)
		if ip != nil && err == nil && p > 0 && p <= 65535 {
			endpoint := net.JoinHostPort(ip.String(), strconv.Itoa(p))
			if allowed[endpoint] {
				return endpoint, nil
			}
		}
	}
	return "", fmt.Errorf("diagnostic target must be a published endpoint of the running managed component")
}
