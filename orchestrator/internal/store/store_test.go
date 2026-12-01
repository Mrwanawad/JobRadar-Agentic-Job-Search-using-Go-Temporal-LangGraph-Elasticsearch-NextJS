package store

import (
	"context"
	"os"
	"sync"
	"testing"
)

// openTest needs a throwaway database: the test empties demo_quota. CI provides one.
func openTest(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	s, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pool.Exec(ctx, `TRUNCATE demo_quota`); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestClaimDemoOncePerOwnerAndDailyCap(t *testing.T) {
	s, ctx := openTest(t), context.Background()
	claim := func(owner string, dailyCap int, want DemoClaim) {
		t.Helper()
		got, err := s.ClaimDemo(ctx, owner, dailyCap)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("ClaimDemo(%q, %d) = %d, want %d", owner, dailyCap, got, want)
		}
	}
	claim("a", 2, DemoClaimed)
	claim("a", 2, DemoUsed)
	claim("b", 2, DemoClaimed)
	claim("c", 2, DemoFull)
	claim("a", 2, DemoUsed) // a returning visitor is told the truth, not "come back tomorrow"
	claim("c", 0, DemoClaimed)

	// Claims older than the window stop counting.
	if _, err := s.Pool.Exec(ctx, `UPDATE demo_quota SET used_at = now() - interval '25 hours'`); err != nil {
		t.Fatal(err)
	}
	claim("d", 1, DemoClaimed)
	claim("e", 1, DemoFull)
}

func TestClaimDemoCapHoldsUnderConcurrency(t *testing.T) {
	s, ctx := openTest(t), context.Background()
	var wg sync.WaitGroup
	var mu sync.Mutex
	claimed := 0
	for _, owner := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.ClaimDemo(ctx, owner, 3)
			if err != nil {
				t.Error(err)
				return
			}
			if got == DemoClaimed {
				mu.Lock()
				claimed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if claimed != 3 {
		t.Fatalf("claimed %d demos with a cap of 3", claimed)
	}
}
