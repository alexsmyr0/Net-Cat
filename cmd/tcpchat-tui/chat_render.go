package main

import (
    "fmt"
    "strings"

    "github.com/jroimartin/gocui"
)

func (app *App) appendChatLine(line string) {
    app.gui.Update(func(g *gocui.Gui) error {
        v, err := g.View("chat")
        if err != nil {
            app.queuePendingChatLine(line)
            return nil
        }
        app.flushPendingChatLines(v)
        // Only indent timestamped chat lines to preserve banners/ASCII art
        toPrint := line
        if _, _, ok := findNameColumn(line); ok {
            toPrint = "  " + line
        }
        fmt.Fprintln(v, toPrint)

        app.mu.Lock()
        auto := app.autoScroll
        app.mu.Unlock()

        if auto {
            if err := app.scrollViewToBottom(v); err != nil {
                return err
            }
        } else {
            v.Autoscroll = false
        }
        // Update gutter after appending
        if err := app.renderChatGutter(g); err != nil {
            return err
        }
        return nil
    })
}

func (app *App) clearChat() {
    app.gui.Update(func(g *gocui.Gui) error {
        if v, err := g.View("chat"); err == nil {
            v.Clear()
            v.SetOrigin(0, 0)
            v.Autoscroll = true
        }
        // Clear any existing gutter overlays
        app.clearChatGutter(g)
        return nil
    })
    app.setAutoScroll(true)
}

func (app *App) showCommandHint() {
    app.mu.Lock()
    if app.commandHintShown {
        app.mu.Unlock()
        return
    }
    app.commandHintShown = true
    app.mu.Unlock()

    app.appendChatLine(commandHintChatLine)
    if app.host != "" {
        app.setBaseStatus(fmt.Sprintf("Connected to %s | Commands: /nick <name>, /clear, /quit", app.host))
        return
    }
    app.setBaseStatus("Commands: /nick <name>, /clear, /quit")
}

// renderChatGutter paints a small colored block for each visible chat line.
func (app *App) renderChatGutter(g *gocui.Gui) error {
    // Colors disabled: just clear any existing gutter overlays
    app.clearChatGutter(g)
    return nil
}

func (app *App) clearChatGutter(g *gocui.Gui) {
    for _, v := range g.Views() {
        if strings.HasPrefix(v.Name(), "cg_") {
            _ = g.DeleteView(v.Name())
        }
    }
}

