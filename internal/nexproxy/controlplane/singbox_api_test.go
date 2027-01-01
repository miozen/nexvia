package controlplane

import (
	"context"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"testing"
)

func grpcTrailerFrame(status string) []byte {
	msg := []byte("grpc-status: " + status + "\r\n")
	f := make([]byte, 5+len(msg))
	f[0] = 0x80
	binary.BigEndian.PutUint32(f[1:5], uint32(len(msg)))
	copy(f[5:], msg)
	return f
}

func TestSingBoxAPIClientListGroupsAndMode(t *testing.T) {
	// Build a valid protobuf GroupItem{name:"HK-01", type:"vless", delay:42}
	item := append(protoFieldString(1, "HK-01"), protoFieldString(2, "vless")...)
	item = append(item, append(encodeVarint((4<<3)|0), encodeVarint(42)...)...)

	// Group{name:"Proxy", type:"selector", controllable:true, now:"HK-01", options:[item]}
	grp := append(protoFieldString(1, "Proxy"), protoFieldString(2, "selector")...)
	grp = append(grp, append(encodeVarint((3<<3)|0), encodeVarint(1)...)...)
	grp = append(grp, protoFieldString(4, "HK-01")...)
	grp = append(grp, protoFieldString(6, string(item))...)
	groupsResp := protoFieldString(1, string(grp))

	// ModeStatus{modes:["rule","direct","global"], mode:"rule"}
	modeResp := append(protoFieldString(1, "rule"), protoFieldString(1, "direct")...)
	modeResp = append(modeResp, protoFieldString(1, "global")...)
	modeResp = append(modeResp, protoFieldString(2, "rule")...)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/daemon.StartedService/SubscribeGroups":
			_, _ = w.Write(grpcWebFrame(groupsResp))
		case "/daemon.StartedService/GetClashModeStatus":
			_, _ = w.Write(grpcWebFrame(modeResp))
			_, _ = w.Write(grpcTrailerFrame("0"))
		case "/daemon.StartedService/SelectOutbound", "/daemon.StartedService/SetClashMode", "/daemon.StartedService/URLTest":
			_, _ = w.Write(grpcTrailerFrame("0"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewSingBoxAPIClient(srv.URL, "")
	groups, err := client.ListGroups(context.Background())
	if err != nil || len(groups) != 1 || groups[0].Name != "Proxy" || !groups[0].Controllable || len(groups[0].Options) != 1 || *groups[0].Options[0].Delay != 42 {
		t.Fatalf("ListGroups unexpected: %+v err=%v", groups, err)
	}
	ms, err := client.GetMode(context.Background())
	if err != nil || ms.Mode != "rule" || len(ms.Modes) != 3 {
		t.Fatalf("GetMode unexpected: %+v err=%v", ms, err)
	}
	if err := client.SelectOutbound(context.Background(), "Proxy", "HK-01"); err != nil {
		t.Fatalf("SelectOutbound failed: %v", err)
	}
	if err := client.SetMode(context.Background(), "global"); err != nil {
		t.Fatalf("SetMode failed: %v", err)
	}
	if err := client.URLTest(context.Background(), "HK-01"); err != nil {
		t.Fatalf("URLTest failed: %v", err)
	}
}

func TestUnaryGRPCRequiresExactSuccessTrailer(t *testing.T) {
	for _, status := range []string{"", "00", "01", "7"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if status != "" {
				w.Write(grpcTrailerFrame(status))
			}
		}))
		err := NewSingBoxAPIClient(srv.URL, "").SetMode(context.Background(), "rule")
		srv.Close()
		if err == nil {
			t.Fatalf("accepted malformed grpc-status %q", status)
		}
	}
}
