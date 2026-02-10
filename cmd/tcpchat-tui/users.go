package main

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/jroimartin/gocui"
)

// ------------------------- Users panel -------------------------

var userColorPalette = []gocui.Attribute{
	gocui.ColorGreen,
	gocui.ColorCyan,
	gocui.ColorMagenta,
	gocui.ColorYellow,
	gocui.ColorBlue,
	gocui.ColorRed,
}

func (app *App) setUsersBounds(x0, y0, x1, y1 int) {
	app.usersBounds = viewRect{x0: x0, y0: y0, x1: x1, y1: y1}
	app.usersBoundsSet = true
}

func (app *App) clearUsersBounds() {
	app.usersBoundsSet = false
	app.usersBounds = viewRect{}
}

func (app *App) addOrEnsureUser(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	app.usersMu.Lock()
	if _, ok := app.users[name]; !ok {
		app.users[name] = app.colorIndexForName(name)
		app.usersDirty = true
	}
	app.usersMu.Unlock()
}

func (app *App) removeUser(name string) {
	app.usersMu.Lock()
	if _, ok := app.users[name]; ok {
		delete(app.users, name)
		app.usersDirty = true
	}
	app.usersMu.Unlock()
}

func (app *App) renameUser(oldName, newName string) {
	if oldName == newName || oldName == "" || newName == "" {
		return
	}
	app.usersMu.Lock()
	if idx, ok := app.users[oldName]; ok {
		delete(app.users, oldName)
		// Prefer stable color for the new name based on its hash
		app.users[newName] = app.colorIndexForName(newName)
		// If you prefer to retain old color across rename:
		// app.users[newName] = idx
		_ = idx
		app.usersDirty = true
	} else {
		// If old not known, just ensure new exists
		if _, ok := app.users[newName]; !ok {
			app.users[newName] = app.colorIndexForName(newName)
			app.usersDirty = true
		}
	}
	app.usersMu.Unlock()
}

func (app *App) currentUsersSorted() []string {
	app.usersMu.RLock()
	names := make([]string, 0, len(app.users))
	for n := range app.users {
		names = append(names, n)
	}
	app.usersMu.RUnlock()
	// sort for stable display
	if len(names) > 1 {
		// simple insertion sort to avoid extra imports
		for i := 1; i < len(names); i++ {
			j := i
			for j > 0 && strings.ToLower(names[j-1]) > strings.ToLower(names[j]) {
				names[j-1], names[j] = names[j], names[j-1]
				j--
			}
		}
	}
	return names
}

func (app *App) drawUsers(g *gocui.Gui) error {
	v, err := g.View("users")
	if err != nil {
		return nil
	}
	names := app.currentUsersSorted()
	v.Title = fmt.Sprintf("Users (%d)", len(names))
	v.Clear()

	// Compute how many rows fit
	_, height := v.Size()
	maxRows := height
	if maxRows < 0 {
		maxRows = 0
	}

	// Print names with left padding (room for swatch overlays)
	for i := 0; i < len(names) && i < maxRows; i++ {
		fmt.Fprintf(v, "  %s\n", names[i])
	}

	// Add colored swatches next to each name via small overlay views
	if app.usersBoundsSet {
		if err := app.layoutUserSwatches(g, names, maxRows); err != nil {
			return err
		}
	}
	return nil
}

func (app *App) renderUsers() {
	app.gui.Update(func(g *gocui.Gui) error {
		if app.usersBoundsSet {
			return app.drawUsers(g)
		}
		return nil
	})
}

func (app *App) clearUserSwatches(g *gocui.Gui) {
	for _, v := range g.Views() {
		if strings.HasPrefix(v.Name(), "swatch_") {
			_ = g.DeleteView(v.Name())
		}
	}
}

func (app *App) layoutUserSwatches(g *gocui.Gui, _ []string, _ int) error {
	// Colors disabled: ensure any previous swatches are removed, then no-op.
	app.clearUserSwatches(g)
	return nil
}

func (app *App) colorIndexForName(name string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(name))))
	return int(h.Sum32()) % len(userColorPalette)
}

// maybeUpdateUsersFromLine parses server lines to update users list.
// Returns true if state changed and the panel should re-render.
func (app *App) maybeUpdateUsersFromLine(line string) bool {
	changed := false
	// Rename: "old is now known as new"
	if strings.Contains(line, " is now known as ") {
		parts := strings.SplitN(line, " is now known as ", 2)
		if len(parts) == 2 {
			oldName := strings.TrimSpace(parts[0])
			newName := strings.TrimSpace(parts[1])
			if oldName != "" && newName != "" {
				app.renameUser(oldName, newName)
				// If this rename refers to our own current name, update it
				if strings.EqualFold(strings.TrimSpace(oldName), strings.TrimSpace(app.currentName)) {
					app.currentName = newName
				}
				changed = true
			}
		}
		return changed
	}

	// Join: "Name has joined the chat"
	if strings.HasSuffix(line, "has joined the chat") {
		name := strings.TrimSpace(strings.TrimSuffix(line, "has joined the chat"))
		if name != "" && !strings.EqualFold(name, "You") {
			app.addOrEnsureUser(strings.TrimSpace(name))
			changed = true
		}
		return changed
	}

	// Leave: "Name has left the chat"
	if strings.HasSuffix(line, "has left the chat") {
		name := strings.TrimSpace(strings.TrimSuffix(line, "has left the chat"))
		if name != "" && !strings.EqualFold(name, "You") {
			app.removeUser(strings.TrimSpace(name))
			changed = true
		}
		return changed
	}

	// Chat line: "[timestamp][Name]: ..."
	if strings.HasPrefix(line, "[") {
		// find close of first bracket
		if r1 := strings.Index(line, "]"); r1 > 0 && r1+1 < len(line) && line[r1+1] == '[' {
			rest := line[r1+2:]
			if r2 := strings.Index(rest, "]"); r2 > 0 {
				name := rest[:r2]
				name = strings.TrimSpace(name)
				if name != "" {
					app.addOrEnsureUser(name)
					changed = true
				}
			}
		}
	}

	return changed
}
