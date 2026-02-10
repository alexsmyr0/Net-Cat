package main

import (
    "github.com/jroimartin/gocui"
)

func (app *App) setKeybindings() error {
    if err := app.gui.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, wrap("KEY_CTRL_C", safe("KEY_CTRL_C", app.quit))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("", gocui.KeyEsc, gocui.ModNone, wrap("KEY_ESC", safe("KEY_ESC", app.quit))); err != nil {
        return err
    }

    if err := app.gui.SetKeybinding("name", gocui.KeyEnter, gocui.ModNone, wrap("KEY_NAME_ENTER", safe("KEY_NAME_ENTER", app.submitName))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, wrap("KEY_INPUT_ENTER", safe("KEY_INPUT_ENTER", app.sendMessage))); err != nil {
        return err
    }

    if err := app.gui.SetKeybinding("chat", gocui.KeyArrowUp, gocui.ModNone, wrap("KEY_CHAT_UP", safe("KEY_CHAT_UP", app.scrollUp))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("chat", gocui.KeyArrowDown, gocui.ModNone, wrap("KEY_CHAT_DOWN", safe("KEY_CHAT_DOWN", app.scrollDown))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("chat", gocui.KeyPgup, gocui.ModNone, wrap("KEY_CHAT_PGUP", safe("KEY_CHAT_PGUP", app.pageUp))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("chat", gocui.KeyPgdn, gocui.ModNone, wrap("KEY_CHAT_PGDN", safe("KEY_CHAT_PGDN", app.pageDown))); err != nil {
        return err
    }
    if err := app.gui.SetKeybinding("chat", gocui.KeyEnd, gocui.ModNone, wrap("KEY_CHAT_END", safe("KEY_CHAT_END", app.scrollToBottom))); err != nil {
        return err
    }

    if err := app.gui.SetKeybinding("", gocui.KeyTab, gocui.ModNone, wrap("KEY_TAB", safe("KEY_TAB", app.switchView))); err != nil {
        return err
    }

    return nil
}

