package main

import (
    "fmt"
    "log"
    "runtime/debug"
    "strings"
    "unicode/utf8"

    "github.com/jroimartin/gocui"
)

// wrap annotates errors with labels for debugging
func wrap(label string, fn func(*gocui.Gui, *gocui.View) error) func(*gocui.Gui, *gocui.View) error {
    return func(g *gocui.Gui, v *gocui.View) error {
        if err := fn(g, v); err != nil {
            return fmt.Errorf("%s: %w", label, err)
        }
        return nil
    }
}

// safe catches panics with stack traces for debugging
func safe(label string, fn func(*gocui.Gui, *gocui.View) error) func(*gocui.Gui, *gocui.View) error {
    return func(g *gocui.Gui, v *gocui.View) (err error) {
        defer func() {
            if r := recover(); r != nil {
                log.Printf("panic in %s: %v\n%s", label, r, debug.Stack())
                err = fmt.Errorf("%s panicked: %v", label, r)
            }
        }()
        return fn(g, v)
    }
}

// validateCoords ensures coordinates are valid for gocui SetView
func validateCoords(x0, y0, x1, y1, maxX, maxY int) (int, int, int, int, error) {
    // Only bail if terminal dimensions are impossible
    if maxX <= 0 || maxY <= 0 {
        return 0, 0, 0, 0, fmt.Errorf("impossible terminal dimensions: %dx%d", maxX, maxY)
    }

    // Ensure non-negative coordinates
    if x0 < 0 {
        x0 = 0
    }
    if y0 < 0 {
        y0 = 0
    }
    if x1 < 0 {
        x1 = 0
    }
    if y1 < 0 {
        y1 = 0
    }

    // Ensure coordinates are within terminal bounds
    if x0 >= maxX {
        x0 = maxX - 1
    }
    if y0 >= maxY {
        y0 = maxY - 1
    }
    if x1 >= maxX {
        x1 = maxX - 1
    }
    if y1 >= maxY {
        y1 = maxY - 1
    }

    // Ensure x1 >= x0 and y1 >= y0
    if x1 < x0 {
        x1 = x0
    }
    if y1 < y0 {
        y1 = y0
    }

    // After clamping, coordinates are always valid - return success
    return x0, y0, x1, y1, nil
}

func trimSendInput(raw string) string {
    trimmed := strings.TrimRight(raw, "\r\n")
    for len(trimmed) > 0 && trimmed[len(trimmed)-1] == ' ' {
        trimmed = trimmed[:len(trimmed)-1]
    }
    return trimmed
}

func formatStatusLine(left, right string, width int) string {
    if width <= 0 {
        return left
    }
    total := len(left) + len(right)
    if total >= width {
        if len(left) >= width {
            return left[:width]
        }
        return left + right
    }
    spaces := width - total
    if spaces <= 0 {
        spaces = 1
    }
    return left + strings.Repeat(" ", spaces) + right
}

// deleteViewIfExists deletes a view by name if present, ignoring if unknown.
func (app *App) deleteViewIfExists(g *gocui.Gui, name string) error {
    if err := g.DeleteView(name); err != nil && err != gocui.ErrUnknownView {
        return err
    }
    return nil
}

// findNameColumn returns the column index and name for a timestamped chat line "  [ts][Name]: msg".
func findNameColumn(line string) (int, string, bool) {
    // count leading spaces (indent)
    i := 0
    for i < len(line) && line[i] == ' ' {
        i++
    }
    if i >= len(line) || line[i] != '[' {
        return 0, "", false
    }
    // find end of first bracket
    j := strings.Index(line[i:], "]")
    if j < 0 {
        return 0, "", false
    }
    j = i + j + 1
    if j >= len(line) || line[j] != '[' {
        return 0, "", false
    }
    // name starts after this '['
    nameStart := j + 1
    k := strings.Index(line[nameStart:], "]")
    if k < 0 {
        return 0, "", false
    }
    nameEnd := nameStart + k
    name := line[nameStart:nameEnd]
    if strings.TrimSpace(name) == "" {
        return 0, "", false
    }
    // compute display column up to nameStart (approximate: 1 col per rune)
    col := utf8.RuneCountInString(line[:nameStart])
    return col, name, true
}

