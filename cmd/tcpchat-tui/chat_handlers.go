package main

import (
	"strings"

	"github.com/jroimartin/gocui"
)

func (app *App) quit(g *gocui.Gui, v *gocui.View) error {
	app.shutdown()
	return gocui.ErrQuit
}

func (app *App) submitName(g *gocui.Gui, v *gocui.View) error {
	name := trimSendInput(v.Buffer())
	// Be forgiving: if a user types "/nick <name>" at the name prompt, treat it as the name
	trimmed := strings.TrimSpace(name)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "/nick") {
		candidate := strings.TrimSpace(trimmed[len("/nick"):])
		if candidate != "" {
			name = candidate
		}
	}
	if strings.TrimSpace(name) == "" {
		app.flashStatusError("Name cannot be empty")
		v.Clear()
		v.SetCursor(0, 0)
		return nil
	}

	if err := app.sendLine(name); err != nil {
		app.setStatusMessage("Connection error: " + err.Error())
		return nil
	}

	// Registration is pending until server confirms with "You have joined the chat"
	app.regPending = true
	app.pendingName = name

	// Keep the name modal open until the server accepts the name or rejects it.
	// Clear the input for convenience so the user can retry quickly if needed.
	v.Clear()
	v.SetCursor(0, 0)
	return nil
}

func (app *App) sendMessage(g *gocui.Gui, v *gocui.View) error {
	// If name not entered yet or registration pending, don't process regular messages
	if !app.nameEntered || app.regPending {
		return nil
	}

	input := trimSendInput(v.Buffer())
	if input == "" {
		v.Clear()
		v.SetCursor(0, 0)
		return nil
	}

	commandCandidate := strings.TrimSpace(input)

	if strings.HasPrefix(commandCandidate, "/") {
		v.Clear()
		v.SetCursor(0, 0)
		return app.handleCommand(g, v, input, commandCandidate)
	}

	if err := app.sendLine(input); err != nil {
		app.setStatusMessage("Connection error: " + err.Error())
		return nil
	}

	v.Clear()
	v.SetCursor(0, 0)
	return nil
}

func (app *App) handleCommand(g *gocui.Gui, v *gocui.View, rawInput, command string) error {
	lower := strings.ToLower(command)
	switch {
	case lower == "/quit" || lower == "/exit" || lower == "/q":
		return app.quit(g, v)
	case strings.HasPrefix(lower, "/nick"):
		newName := strings.TrimSpace(command[len("/nick"):])
		if newName == "" {
			app.appendChatLine("*** /nick requires a name ***")
			return nil
		}
		if err := app.sendLine(rawInput); err != nil {
			app.setStatusMessage("Connection error: " + err.Error())
			return nil
		}
		// Wait for server confirmation ("old is now known as new") before updating local state
		return nil
	case lower == "/clear":
		app.clearChat()
		return nil
	default:
		app.appendChatLine("*** unknown command ***")
	}
	return nil
}

func (app *App) switchView(g *gocui.Gui, v *gocui.View) error {
	if !app.nameEntered {
		return nil
	}

	current := g.CurrentView()
	if current == nil {
		_, err := g.SetCurrentView("input")
		return err
	}

	switch current.Name() {
	case "input":
		_, err := g.SetCurrentView("chat")
		return err
	case "chat":
		_, err := g.SetCurrentView("input")
		return err
	default:
		_, err := g.SetCurrentView("input")
		return err
	}
}
