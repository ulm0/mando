// Command mando listens to the car's CAN bus. This first version only reads: it reports,
// every interval, which ids it saw and how often. Sending goes through can.Guard, whose
// allow list ships empty.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/oldage-engineering/mando/internal/can"
)

func main() {
	iface := flag.String("iface", "can0", "CAN interface")
	rules := flag.String("tx-rules", "/etc/mando/tx.json", "allow list for sending (missing file = send nothing)")
	every := flag.Duration("report", 10*time.Second, "how often to report the ids seen")
	dump := flag.Bool("dump", false, "print every frame (candump format)")
	flag.Parse()
	log.SetFlags(0)

	guard, err := can.LoadGuard(*rules)
	if err != nil {
		log.Fatalf("mando: %v", err)
	}
	log.Printf("mando: %d send rules loaded", guard.Len())

	var s *can.Socket
	for {
		if s, err = can.Open(*iface); err == nil {
			break
		}
		log.Printf("mando: %v; retrying in 2s", err)
		time.Sleep(2 * time.Second)
	}
	defer s.Close()

	var mu sync.Mutex
	counts := map[string]int{}
	go func() {
		enc := json.NewEncoder(os.Stdout)
		for range time.Tick(*every) {
			mu.Lock()
			snap := counts
			counts = map[string]int{}
			mu.Unlock()
			ids := make([]string, 0, len(snap))
			total := 0
			for id, n := range snap {
				ids = append(ids, id)
				total += n
			}
			sort.Strings(ids)
			enc.Encode(map[string]any{"t": time.Now().UTC().Format(time.RFC3339), "frames": total, "ids": len(ids), "per_id": snap})
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-sig; s.Close(); os.Exit(0) }()

	for {
		f, err := s.Read()
		if err != nil {
			log.Fatalf("mando: read %s: %v", *iface, err)
		}
		if f.Error {
			log.Printf("mando: bus error frame %08X", f.ID)
			continue
		}
		if *dump {
			fmt.Printf("%s %s\n", *iface, f)
		}
		id := fmt.Sprintf("%03X", f.ID)
		if f.Extended {
			id = fmt.Sprintf("%08X", f.ID)
		}
		mu.Lock()
		counts[id]++
		mu.Unlock()
	}
}
