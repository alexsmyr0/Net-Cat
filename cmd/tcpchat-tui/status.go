package main

import (
    "fmt"
    "time"

    "github.com/jroimartin/gocui"
)

func (app *App) setBaseStatus(message string) {
    app.statusMu.Lock()
    app.baseStatus = message
    app.statusMessage = message
    app.statusMu.Unlock()
    app.renderStatus()
}

func (app *App) setStatusMessage(message string) {
    app.statusMu.Lock()
    app.statusMessage = message
    app.statusMu.Unlock()
    app.renderStatus()
}

func (app *App) resetStatus() {
    app.statusMu.Lock()
    app.statusMessage = app.baseStatus
    app.statusMu.Unlock()
    app.renderStatus()
}

func (app *App) setClockTime(ts time.Time) {
    app.statusMu.Lock()
    app.clockTime = ts.Format("15:04:05")
    app.statusMu.Unlock()
    app.renderStatus()
}

func (app *App) flashStatusError(message string) {
    app.setStatusMessage(message)
    go func() {
        timer := time.NewTimer(1500 * time.Millisecond)
        defer timer.Stop()
        select {
        case <-timer.C:
            app.resetStatus()
        case <-app.done:
        }
    }()
}

func (app *App) currentStatus() (string, string) {
    app.statusMu.Lock()
    defer app.statusMu.Unlock()
    message := app.statusMessage
    if message == "" {
        message = app.baseStatus
    }
    return message, app.clockTime
}

func (app *App) drawStatus(g *gocui.Gui) error {
    v, err := g.View("status")
    if err != nil {
        return nil
    }
    v.Clear()
    width, _ := v.Size()
    left, right := app.currentStatus()
    fmt.Fprint(v, formatStatusLine(left, right, width))
    return nil
}

func (app *App) renderStatus() {
    app.gui.Update(func(g *gocui.Gui) error {
        return app.drawStatus(g)
    })
}

