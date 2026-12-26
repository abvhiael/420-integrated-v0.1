//go:build account420_integration

package social

import "testing"

func TestPT14ChromiumDisplay(t *testing.T) {
 ptBrowser(t, "qualify-pt14-online.mjs")
}
