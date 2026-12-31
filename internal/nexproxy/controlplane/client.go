package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultDelayTestURL = "https://www.gstatic.com/generate_204"

// Client communicates with sing-box's Clash API control plane without touching disk config or restarting sing-box.
type Client struct {
	BaseURL    string
	Secret     string
	HTTPClient *http.Client
}

func NewClient(controller, secret string) *Client {
	base := strings.TrimRight(strings.TrimSpace(controller), "/")
	if base == "" {
		base = "127.0.0.1:9090"
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	return &Client{
		BaseURL: base,
		Secret:  strings.TrimSpace(secret),
		HTTPClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, dst any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rdr)
	if err != nil {
		return err
	}
	if c.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.Secret)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("clash api %s %s returned HTTP %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if dst != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, dst); err != nil {
			return fmt.Errorf("decode clash api response: %w", err)
		}
	}
	return nil
}

// Version checks whether the Clash API is reachable and returns the sing-box version string.
func (c *Client) Version(ctx context.Context) (string, error) {
	var resp struct {
		Version string `json:"version"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/version", nil, &resp); err != nil {
		return "", err
	}
	return resp.Version, nil
}

// ProxyInfo represents one proxy/group entry returned by GET /proxies.
type ProxyInfo struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Now     string   `json:"now,omitempty"`
	All     []string `json:"all,omitempty"`
	UDP     bool     `json:"udp,omitempty"`
	History []struct {
		Time  string `json:"time"`
		Delay int    `json:"delay"`
	} `json:"history,omitempty"`
}

func (c *Client) ListProxies(ctx context.Context) (map[string]ProxyInfo, error) {
	var resp struct {
		Proxies map[string]ProxyInfo `json:"proxies"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/proxies", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Proxies, nil
}

// SelectProxy switches the active node inside a Selector policy group at runtime.
func (c *Client) SelectProxy(ctx context.Context, groupName, nodeName string) error {
	path := "/proxies/" + url.PathEscape(groupName)
	return c.doJSON(ctx, http.MethodPut, path, map[string]string{"name": nodeName}, nil)
}

// TestNodeDelay measures real end-to-end proxy delay via Clash API GET /proxies/{name}/delay.
func (c *Client) TestNodeDelay(ctx context.Context, nodeName, testURL string, timeoutMS int) (int, error) {
	if strings.TrimSpace(testURL) == "" {
		testURL = DefaultDelayTestURL
	}
	if timeoutMS <= 0 {
		timeoutMS = 5000
	}
	q := url.Values{}
	q.Set("url", testURL)
	q.Set("timeout", strconv.Itoa(timeoutMS))
	path := "/proxies/" + url.PathEscape(nodeName) + "/delay?" + q.Encode()
	var resp struct {
		Delay int    `json:"delay"`
		Msg   string `json:"message,omitempty"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return 0, err
	}
	if resp.Delay <= 0 {
		return 0, fmt.Errorf("delay test returned 0ms (%s)", resp.Msg)
	}
	return resp.Delay, nil
}

// ConnectionsSnapshot represents GET /connections from Clash API.
type ConnectionsSnapshot struct {
	DownloadTotal int64            `json:"downloadTotal"`
	UploadTotal   int64            `json:"uploadTotal"`
	Connections   []map[string]any `json:"connections"`
}

func (c *Client) ListConnections(ctx context.Context) (ConnectionsSnapshot, error) {
	var snap ConnectionsSnapshot
	err := c.doJSON(ctx, http.MethodGet, "/connections", nil, &snap)
	return snap, err
}

func (c *Client) CloseConnection(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/connections/"+url.PathEscape(id), nil, nil)
}

// ProbeResult reports node latency probing outcome along with the exact method used (clash_api | tcp_connect).
type ProbeResult struct {
	NodeID    string `json:"node_id"`
	NodeName  string `json:"node_name"`
	OK        bool   `json:"ok"`
	LatencyMS int    `json:"latency_ms"`
	Method    string `json:"method"` // clash_api | tcp_connect
	Error     string `json:"error,omitempty"`
}

// ProbeNodeTCP measures direct TCP handshake latency to server:port when Clash API is not running.
func ProbeNodeTCP(ctx context.Context, server string, port int, timeout time.Duration) (int, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	d := net.Dialer{Timeout: timeout}
	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(server, strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	_ = conn.Close()
	ms := int(time.Since(start).Milliseconds())
	if ms < 1 {
		ms = 1
	}
	return ms, nil
}
