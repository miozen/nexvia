// Command nexvia-rescue is Nexvia's standalone 120s rollback supervisor and
// offline local console rescue binary. It has ZERO dependency on nexvia-api,
// SQLite, Web UI, Docker, Omnia, or internet connectivity.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/store"
	"github.com/miozen/nexvia/internal/tx"
)

const version = "0.1.0-m1"

func main() {
	artDir := flag.String("artifact-dir", "/var/lib/nexvia/last-good", "Standalone verified last-good artifact directory")
	mode := flag.String("mode", "status", "Mode: status | watch-trial | boot-reconcile | emergency-restore")
	waitMs := flag.Int("wait-ms", 120000, "Monotonic wait duration in ms for watch-trial mode")
	showVersion := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-rescue %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	art := store.ArtifactStore{Dir: *artDir}

	switch *mode {
	case "status":
		env, err := art.LoadVerifiedLastGood()
		if err != nil {
			fmt.Fprintf(os.Stderr, "last-good unavailable: %v\n", err)
			os.Exit(1)
		}
		_, trialErr := os.Stat(art.TrialMarkerPath())
		out, _ := json.MarshalIndent(map[string]any{
			"service":        "nexvia-rescue",
			"version":        version,
			"last_good_ver":  env.Version,
			"last_good_sha":  env.SHA256,
			"trial_pending":  trialErr == nil,
		}, "", "  ")
		fmt.Println(string(out))

	case "watch-trial":
		time.Sleep(time.Duration(*waitMs) * time.Millisecond)
		restored, env, err := tx.ReconcileUnconfirmedOnBoot(art)
		if err != nil {
			fmt.Fprintf(os.Stderr, "watch-trial rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("watch-trial completed: restored=%v version=%d\n", restored, env.Version)

	case "boot-reconcile", "emergency-restore":
		if *mode == "emergency-restore" {
			env, err := art.LoadVerifiedLastGood()
			if err != nil {
				fmt.Fprintf(os.Stderr, "emergency-restore failed: %v\n", err)
				os.Exit(1)
			}
			b, _ := json.MarshalIndent(env, "", "  ")
			if err := store.AtomicWriteFile(art.ActivePath(), b, 0o600); err != nil {
				fmt.Fprintf(os.Stderr, "write active failed: %v\n", err)
				os.Exit(1)
			}
			_ = os.Remove(art.TrialMarkerPath())
			fmt.Printf("emergency-restore succeeded: version=%d sha256=%s\n", env.Version, env.SHA256)
			return
		}
		restored, env, err := tx.ReconcileUnconfirmedOnBoot(art)
		if err != nil {
			fmt.Fprintf(os.Stderr, "boot-reconcile failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("boot-reconcile completed: restored=%v version=%d\n", restored, env.Version)

	default:
		fmt.Fprintf(os.Stderr, "unknown mode %q\n", *mode)
		os.Exit(2)
	}
}
