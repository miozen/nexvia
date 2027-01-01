package controlplane

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PanelGroupItem mirrors sing-box daemon.StartedService / Clash API group option item.
type PanelGroupItem struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Delay *int   `json:"delay"`
}

// PanelGroup mirrors one selectable or urltest proxy group returned by sing-box API or Clash API.
type PanelGroup struct {
	Name         string           `json:"name"`
	Type         string           `json:"type"`
	Controllable bool             `json:"controllable"`
	Now          string           `json:"now"`
	All          []string         `json:"all"`
	Options      []PanelGroupItem `json:"options"`
}

// ModeStatus represents current Clash/sing-box routing mode and available modes.
type ModeStatus struct {
	Mode  string   `json:"mode"`
	Modes []string `json:"modes"`
}

// SingBoxAPIClient speaks sing-box's official gRPC-Web API (/daemon.StartedService/*) using pure stdlib.
type SingBoxAPIClient struct {
	BaseURL string
	Secret  string
	HTTP    *http.Client
}

func NewSingBoxAPIClient(listenAddr, secret string) *SingBoxAPIClient {
	base := strings.TrimSpace(listenAddr)
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	base = strings.TrimRight(base, "/")
	return &SingBoxAPIClient{
		BaseURL: base,
		Secret:  strings.TrimSpace(secret),
		HTTP:    &http.Client{Timeout: 5 * time.Second},
	}
}

func encodeVarint(v uint64) []byte {
	var out []byte
	for {
		b := byte(v & 0x7f)
		v >>= 7
		if v != 0 {
			out = append(out, b|0x80)
		} else {
			out = append(out, b)
			break
		}
	}
	return out
}

func protoFieldString(fieldNum uint64, val string) []byte {
	var buf bytes.Buffer
	buf.Write(encodeVarint((fieldNum << 3) | 2))
	buf.Write(encodeVarint(uint64(len(val))))
	buf.WriteString(val)
	return buf.Bytes()
}

func grpcWebFrame(payload []byte) []byte {
	frame := make([]byte, 5+len(payload))
	frame[0] = 0
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(payload)))
	copy(frame[5:], payload)
	return frame
}

type protoField struct {
	Number uint64
	Wire   uint64
	Varint uint64
	Bytes  []byte
}

func readVarint(buf []byte, pos *int) (uint64, error) {
	var res uint64
	for shift := uint(0); shift < 64; shift += 7 {
		if *pos >= len(buf) {
			return 0, fmt.Errorf("truncated protobuf varint")
		}
		b := buf[*pos]
		*pos++
		res |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return res, nil
		}
	}
	return 0, fmt.Errorf("invalid protobuf varint")
}

func decodeProtoFields(buf []byte) ([]protoField, error) {
	pos := 0
	var out []protoField
	for pos < len(buf) {
		key, err := readVarint(buf, &pos)
		if err != nil {
			return nil, err
		}
		num, wire := key>>3, key&7
		if num == 0 {
			return nil, fmt.Errorf("invalid protobuf field number 0")
		}
		switch wire {
		case 0:
			v, err := readVarint(buf, &pos)
			if err != nil {
				return nil, err
			}
			out = append(out, protoField{Number: num, Wire: 0, Varint: v})
		case 2:
			sz, err := readVarint(buf, &pos)
			if err != nil || int(sz) > len(buf)-pos {
				return nil, fmt.Errorf("truncated protobuf bytes field")
			}
			out = append(out, protoField{Number: num, Wire: 2, Bytes: buf[pos : pos+int(sz)]})
			pos += int(sz)
		case 1:
			if pos+8 > len(buf) {
				return nil, fmt.Errorf("truncated fixed64")
			}
			pos += 8
		case 5:
			if pos+4 > len(buf) {
				return nil, fmt.Errorf("truncated fixed32")
			}
			pos += 4
		default:
			return nil, fmt.Errorf("unsupported protobuf wire type %d", wire)
		}
	}
	return out, nil
}

func (c *SingBoxAPIClient) call(ctx context.Context, method string, payload []byte, firstFrameOnly bool) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/daemon.StartedService/"+method, bytes.NewReader(grpcWebFrame(payload)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/grpc-web+proto")
	req.Header.Set("X-Grpc-Web", "1")
	if c.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.Secret)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sing-box API HTTP %d", resp.StatusCode)
	}
	if firstFrameOnly {
		hdr := make([]byte, 5)
		if _, err := io.ReadFull(resp.Body, hdr); err != nil {
			return nil, fmt.Errorf("read gRPC frame header: %w", err)
		}
		if hdr[0] != 0 {
			return nil, fmt.Errorf("unexpected gRPC frame flag %d", hdr[0])
		}
		sz := binary.BigEndian.Uint32(hdr[1:5])
		if sz > 4<<20 {
			return nil, fmt.Errorf("gRPC frame too large: %d", sz)
		}
		msg := make([]byte, sz)
		if _, err := io.ReadFull(resp.Body, msg); err != nil {
			return nil, fmt.Errorf("read gRPC frame body: %w", err)
		}
		return msg, nil
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var msg []byte
	var trailer string
	pos := 0
	for pos < len(raw) {
		if pos+5 > len(raw) {
			return nil, fmt.Errorf("truncated gRPC frame")
		}
		flag := raw[pos]
		sz := int(binary.BigEndian.Uint32(raw[pos+1 : pos+5]))
		if pos+5+sz > len(raw) {
			return nil, fmt.Errorf("truncated gRPC payload")
		}
		chunk := raw[pos+5 : pos+5+sz]
		pos += 5 + sz
		if flag == 0 && msg == nil {
			msg = chunk
		} else if flag == 0x80 {
			trailer = string(chunk)
		}
	}
	status := ""
	for _, line := range strings.Split(trailer, "\r\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(key, "grpc-status") {
			if status != "" {
				return nil, fmt.Errorf("duplicate gRPC status")
			}
			status = strings.TrimSpace(value)
		}
	}
	if status != "0" {
		return nil, fmt.Errorf("sing-box API gRPC response missing successful status: %q", status)
	}
	return msg, nil
}

func (c *SingBoxAPIClient) ListGroups(ctx context.Context) ([]PanelGroup, error) {
	msg, err := c.call(ctx, "SubscribeGroups", nil, true)
	if err != nil {
		return nil, err
	}
	top, err := decodeProtoFields(msg)
	if err != nil {
		return nil, err
	}
	var groups []PanelGroup
	for _, f := range top {
		if f.Number != 1 || f.Wire != 2 {
			continue
		}
		gf, err := decodeProtoFields(f.Bytes)
		if err != nil {
			continue
		}
		g := PanelGroup{All: []string{}, Options: []PanelGroupItem{}}
		for _, item := range gf {
			switch {
			case item.Number == 1 && item.Wire == 2:
				g.Name = string(item.Bytes)
			case item.Number == 2 && item.Wire == 2:
				g.Type = string(item.Bytes)
			case item.Number == 3 && item.Wire == 0:
				g.Controllable = item.Varint != 0
			case item.Number == 4 && item.Wire == 2:
				g.Now = string(item.Bytes)
			case item.Number == 6 && item.Wire == 2:
				if optFields, err := decodeProtoFields(item.Bytes); err == nil {
					opt := PanelGroupItem{}
					for _, of := range optFields {
						if of.Number == 1 && of.Wire == 2 {
							opt.Name = string(of.Bytes)
						} else if of.Number == 2 && of.Wire == 2 {
							opt.Type = string(of.Bytes)
						} else if of.Number == 4 && of.Wire == 0 && of.Varint > 0 {
							d := int(of.Varint)
							opt.Delay = &d
						}
					}
					if opt.Name != "" {
						g.All = append(g.All, opt.Name)
						g.Options = append(g.Options, opt)
					}
				}
			}
		}
		if g.Name != "" {
			groups = append(groups, g)
		}
	}
	return groups, nil
}

func (c *SingBoxAPIClient) GetMode(ctx context.Context) (ModeStatus, error) {
	msg, err := c.call(ctx, "GetClashModeStatus", nil, false)
	if err != nil {
		return ModeStatus{}, err
	}
	fields, err := decodeProtoFields(msg)
	if err != nil {
		return ModeStatus{}, err
	}
	st := ModeStatus{Modes: []string{}}
	for _, f := range fields {
		if f.Number == 1 && f.Wire == 2 {
			st.Modes = append(st.Modes, string(f.Bytes))
		} else if f.Number == 2 && f.Wire == 2 {
			st.Mode = string(f.Bytes)
		}
	}
	return st, nil
}

func (c *SingBoxAPIClient) SetMode(ctx context.Context, mode string) error {
	_, err := c.call(ctx, "SetClashMode", protoFieldString(3, mode), false)
	return err
}

func (c *SingBoxAPIClient) SelectOutbound(ctx context.Context, group, target string) error {
	payload := append(protoFieldString(1, group), protoFieldString(2, target)...)
	_, err := c.call(ctx, "SelectOutbound", payload, false)
	return err
}

func (c *SingBoxAPIClient) URLTest(ctx context.Context, node string) error {
	_, err := c.call(ctx, "URLTest", protoFieldString(1, node), false)
	return err
}
