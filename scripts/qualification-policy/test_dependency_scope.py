import unittest
from dependency_scope import classify, SCOPES

class DependencyTests(unittest.TestCase):
    def test_wallpaper(self):
        for path in ("bong-goggles/web/assets/games/labyrinth-cribbage/labyrinth-wallpaper.png",
                     "bong-goggles/web/assets/games/labyrinth-cribbage/labyrinth-wallpaper.webp"):
            self.assertEqual(classify([path])[0], set())
    def test_labyrinth_css(self):
        self.assertEqual(classify(["bong-goggles/web/labyrinth.css"])[0],
                         {"labyrinth-social","labyrinth-final"})
    def test_chess_art(self):
        self.assertEqual(classify(["bong-goggles/web/assets/games/chess/piece.png"])[0], {"chess"})
    def test_word_salad_backend(self):
        self.assertEqual(classify(["services/bong-goggles-account-social/classic_word_salad_bots.go"])[0],
                         {"salad-backend","salad-web","memory"})
    def test_shared_and_security_fail_closed(self):
        for path in ("bong-goggles/web/scripts/build.mjs", "bong-goggles/web/scripts/qualify-web.mjs",
                     "go.mod", "bong-goggles/web/core/labyrinth-session.js",
                     "services/bong-goggles-account-social/classic_sessions_actions.go",
                     ".github/workflows/qualification-dependency-scope.yml", "unknown/file"):
            self.assertEqual(classify([path])[0], SCOPES)
    def test_combined(self):
        self.assertEqual(classify(["bong-goggles/web/assets/games/chess/a.png",
                                   "bong-goggles/web/assets/games/word-salad/b.png"])[0], {"chess","salad-web"})
    def test_checkers_art(self):
        self.assertEqual(classify(["bong-goggles/web/assets/games/checkers/boards/board.png"])[0],
                         {"checkers-art","checkers-web"})
    def test_checkers_web(self):
        self.assertEqual(classify(["bong-goggles/web/core/checkers-players.js"])[0],
                         {"checkers-art","checkers-web"})
    def test_checkers_backend(self):
        self.assertEqual(classify(["services/bong-goggles-account-social/classic_checkers_rules.go"])[0],
                         {"checkers-backend","checkers-web","memory"})
    def test_checkers_session_security(self):
        self.assertEqual(classify(["bong-goggles/web/core/checkers-session.js"])[0], SCOPES)
    def test_backgammon_ownership(self):
        for path, expected in [("bong-goggles/web/core/backgammon-ui.js", {"backgammon-web","backgammon-integration"}), ("bong-goggles/web/assets/games/backgammon/board.png", {"backgammon-art","backgammon-integration"}), ("services/bong-goggles-account-social/classic_backgammon_rules.go", {"backgammon-rules","backgammon-ai","backgammon-backend","backgammon-web","backgammon-integration"})]:
            self.assertEqual(classify([path])[0], expected)
    def test_backgammon_ai_and_evidence(self):
        self.assertEqual(classify(["services/bong-goggles-account-social/classic_backgammon_bots.go"])[0], {"backgammon-ai","backgammon-backend","backgammon-integration"})
        self.assertEqual(classify(["evidence/backgammon/qualification.json"])[0], set())
        self.assertEqual(classify(["evidence/backgammon/qualification.json","bong-goggles/web/core/backgammon-ui.js"])[0], {"backgammon-web","backgammon-integration"})
        self.assertEqual(classify(["services/bong-goggles-account-social/classic_backgammon_session.go"])[0], SCOPES)
    def test_bg7_integration(self):
        for path in ("services/bong-goggles-account-social/bg75_security_integration_test.go",
                     "services/bong-goggles-account-social/bg7_process_restart_integration_test.go",
                     "cmd/bong-goggles-social/backgammon_activation_test.go"):
            self.assertEqual(classify([path])[0], {"backgammon-integration"})
        self.assertEqual(classify(["cmd/bong-goggles-social/backgammon_activation.go"])[0], SCOPES)
        self.assertIn("backgammon-integration", classify(["bong-goggles/web/test/backgammon-live-browser.mjs"])[0])
    def test_retention_scope(self):
        for path in ("qualification/bg-10.1/logs/authentication.log",
                     "qualification/bg-10.2/receipts.json",
                     "qualification/bg-7.7/RETENTION-CERTIFICATE.md"):
            self.assertEqual(classify([path])[0], set())
            self.assertEqual(classify([path, "bong-goggles/web/core/backgammon-ui.js"])[0],
                             {"backgammon-web", "backgammon-integration"})
        self.assertEqual(classify(["qualification/bg-10.2-other/unknown.py"])[0], SCOPES)
    def test_empty(self):
        self.assertEqual(classify([])[0], SCOPES)

if __name__ == "__main__":
    unittest.main()
