//go:build account420_integration

package social

import (
 "context"
 "testing"
)

// Only the shared migration boundary is new relative to retained PT-13 and CA-05 qualification.
func TestPT13CombinedMigration(t *testing.T) {
 store, _, _, _ := pt11Fixture(t)
 ctx := context.Background()
 for i := 0; i < 2; i++ {
  if err := Migrate(ctx, store.DB); err != nil { t.Fatal(err) }
 }
 for _, name := range []string{"canasta_matches","canasta_seats","canasta_events","canasta_hands","canasta_results","canasta_ready","potopoly_rooms","potopoly_events","potopoly_checkpoints","potopoly_social_facts"} {
  var ok bool
  if err := store.DB.QueryRowContext(ctx, "SELECT to_regclass('bg_account_social.' || $1) IS NOT NULL", name).Scan(&ok); err != nil || !ok { t.Fatalf("missing table %s: %v", name, err) }
 }
 t.Log("PT13 COMBINED MIGRATIONS 028/029 PASS")
}
