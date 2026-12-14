package agentctl

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSeedCodexLoginKeepsRotatedCredentials(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "login")
	target := filepath.Join(directory, "auth.json")
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			if err := seedCodexLogin(directory, "seed"); err != nil {
				t.Error(err)
			}
		})
	}
	workers.Wait()
	if err := os.WriteFile(target, []byte("rotated"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := seedCodexLogin(directory, "seed"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "rotated" {
		t.Fatal("seeding replaced a rotated login")
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := seedCodexLogin(directory, "seed"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("seeding recreated a removed login")
	}
}
