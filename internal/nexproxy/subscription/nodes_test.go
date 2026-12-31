package subscription

import (
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestManualNodeCRUDAndImport(t *testing.T) {
	mgr := NewManager(storage.NewDomainStore(t.TempDir()))

	n, err := mgr.SaveManualNode(convert.NodeIR{
		Name:   "My-VLESS-HK",
		Type:   "vless",
		Server: "hk.example.com",
		Port:   443,
		Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "reality", "pbk": "PUBKEY"},
	})
	if err != nil || n.ID == "" || n.Source != "manual" {
		t.Fatalf("SaveManualNode failed: n=%+v err=%v", n, err)
	}

	imported, err := mgr.ImportManualURIs("trojan://pw@jp.example.com:443?sni=jp.example.com#JP-Manual\n")
	if err != nil || len(imported) != 1 || imported[0].Name != "JP-Manual" {
		t.Fatalf("ImportManualURIs failed: %+v err=%v", imported, err)
	}

	all := mgr.ListAllMergedNodes()
	if len(all) != 2 {
		t.Fatalf("expected 2 merged nodes, got %d", len(all))
	}

	if err := mgr.DeleteManualNode(n.ID); err != nil {
		t.Fatalf("DeleteManualNode failed: %v", err)
	}
	if len(mgr.ListAllMergedNodes()) != 1 {
		t.Fatalf("expected 1 node after delete")
	}
}
