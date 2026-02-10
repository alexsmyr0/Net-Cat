package main

import (
    "github.com/jroimartin/gocui"
)

func (app *App) scrollUp(g *gocui.Gui, v *gocui.View) error {
    chatView, err := g.View("chat")
    if err != nil {
        return err
    }
    app.setAutoScroll(false)
    return app.moveChatOrigin(chatView, -1)
}

func (app *App) scrollDown(g *gocui.Gui, v *gocui.View) error {
    chatView, err := g.View("chat")
    if err != nil {
        return err
    }
    app.setAutoScroll(false)
    return app.moveChatOrigin(chatView, 1)
}

func (app *App) pageUp(g *gocui.Gui, v *gocui.View) error {
    chatView, err := g.View("chat")
    if err != nil {
        return err
    }
    _, height := chatView.Size()
    if height <= 0 {
        height = 1
    }
    app.setAutoScroll(false)
    return app.moveChatOrigin(chatView, -(height - 1))
}

func (app *App) pageDown(g *gocui.Gui, v *gocui.View) error {
    chatView, err := g.View("chat")
    if err != nil {
        return err
    }
    _, height := chatView.Size()
    if height <= 0 {
        height = 1
    }
    app.setAutoScroll(false)
    return app.moveChatOrigin(chatView, height-1)
}

func (app *App) scrollToBottom(g *gocui.Gui, v *gocui.View) error {
    chatView, err := g.View("chat")
    if err != nil {
        return err
    }
    app.setAutoScroll(true)
    return app.scrollViewToBottom(chatView)
}

func (app *App) moveChatOrigin(v *gocui.View, delta int) error {
    ox, oy := v.Origin()
    newY := oy + delta

    lines := v.ViewBufferLines()
    _, height := v.Size()
    maxY := len(lines) - height
    if maxY < 0 {
        maxY = 0
    }
    if newY < 0 {
        newY = 0
    }
    if newY > maxY {
        newY = maxY
    }

    v.Autoscroll = false
    if err := v.SetOrigin(ox, newY); err != nil {
        return err
    }
    // Schedule gutter update
    app.gui.Update(func(g *gocui.Gui) error { return app.renderChatGutter(g) })
    return nil
}

func (app *App) scrollViewToBottom(v *gocui.View) error {
    ox, _ := v.Origin()
    lines := v.ViewBufferLines()
    _, height := v.Size()
    originY := len(lines) - height
    if originY < 0 {
        originY = 0
    }

    v.Autoscroll = true
    if err := v.SetOrigin(ox, originY); err != nil {
        return err
    }
    app.gui.Update(func(g *gocui.Gui) error { return app.renderChatGutter(g) })
    return nil
}

