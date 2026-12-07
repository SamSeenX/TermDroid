package bridge

import (
	"strings"
	"testing"
)

func TestKeypadShortcutsUniqueAndNoGlobalConflicts(t *testing.T) {
	globalReserved := map[string]bool{
		"ctrl+c": true, "q": true, "tab": true, "shift+tab": true,
		"1": true, "2": true, "3": true, "4": true, "5": true, "6": true,
		"d": true, "x": true, "delete": true, "a": true, "r": true,
		"w": true, "t": true, "l": true, "L": true, "y": true, "Y": true,
		"left": true, "right": true, "up": true, "down": true,
		"enter": true, "backspace": true, "esc": true,
	}

	seen := make(map[string]string)
	for _, col := range GetKeypadColumns() {
		for _, item := range col {
			if item.Shortcut == "" {
				continue
			}
			if globalReserved[item.Shortcut] {
				t.Errorf("keypad item %q shortcut %q conflicts with global keybind", item.Name, item.Shortcut)
			}
			if prev, exists := seen[item.Shortcut]; exists {
				t.Errorf("duplicate keypad shortcut %q on %q and %q", item.Shortcut, prev, item.Name)
			}
			seen[item.Shortcut] = item.Name
		}
	}
}

func TestKeypadVolumePanelAndKeycombination(t *testing.T) {
	var foundPanel, foundSelectAll, foundCopy bool
	for _, col := range GetKeypadColumns() {
		for _, item := range col {
			joined := strings.Join(item.CmdArgs, " ")
			switch item.Name {
			case "Volume Panel":
				foundPanel = true
				if item.Shortcut != "f" || !item.IsShell || !strings.Contains(joined, "android.settings.panel.action.VOLUME") {
					t.Errorf("unexpected Volume Panel config: %+v", item)
				}
			case "Select All":
				foundSelectAll = true
				if joined != "input keycombination 113 29" {
					t.Errorf("expected input keycombination 113 29, got %q", joined)
				}
			case "Copy":
				foundCopy = true
				if joined != "input keycombination 113 31" {
					t.Errorf("expected input keycombination 113 31, got %q", joined)
				}
			}
		}
	}
	if !foundPanel || !foundSelectAll || !foundCopy {
		t.Fatalf("missing expected keypad items: panel=%v selectAll=%v copy=%v", foundPanel, foundSelectAll, foundCopy)
	}
}
