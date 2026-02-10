package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/jroimartin/gocui"
)

func (app *App) connect() error {
	conn, err := net.Dial("tcp", app.host)
	if err != nil {
		return err
	}
	app.conn = conn
	app.reader = bufio.NewReader(conn)
	app.setBaseStatus(fmt.Sprintf("Connected to %s", app.host))
	return nil
}

func (app *App) startBackground() {
	app.setClockTime(time.Now())
	app.ticker = time.NewTicker(time.Second)

	app.wg.Add(1)
	go app.runClock()

	app.wg.Add(1)
	go app.readMessages()
}

func (app *App) runClock() {
	defer app.wg.Done()
	for {
		select {
		case <-app.done:
			return
		case ts, ok := <-app.ticker.C:
			if !ok {
				return
			}
			app.setClockTime(ts)
		}
	}
}

func (app *App) readMessages() {
	defer app.wg.Done()
	// Ensure UI (chat view) is ready to avoid reordering of initial banner lines
	<-app.uiReadyCh
	for {
		line, err := app.reader.ReadString('\n')
		if err != nil {
			if app.isShuttingDown() {
				return
			}
			app.setStatusMessage("Connection lost: " + err.Error())
			return
		}

		line = strings.TrimRight(line, "\r\n")

		// When server confirms join, finalize local name and state (robust: match within line)
		if app.regPending && strings.Contains(line, "You have joined the chat") {
			app.regPending = false
			// We are now in the chat UI
			app.nameEntered = true
			if strings.TrimSpace(app.pendingName) != "" {
				app.currentName = app.pendingName
				app.addOrEnsureUser(app.currentName)
				app.renderUsers()
			}
			app.showCommandHint()
			app.resetStatus()
			// Hide banner overlay after successful join
			app.bannerMu.Lock()
			app.bannerActive = false
			app.bannerMu.Unlock()
			app.gui.Update(func(g *gocui.Gui) error {
				// Hide name modal and focus input for chat
				if err := app.hideNameModal(g); err != nil {
					return err
				}
				if err := app.deleteViewIfExists(g, "banner"); err != nil {
					return err
				}
				// Ensure input view gets focus after successful join
				if _, err := g.SetCurrentView("input"); err != nil {
					return err
				}
				return nil
			})
			// Add the join confirmation to chat
			app.appendChatLine(line)
			continue
		}

		// While awaiting registration, surface validation errors and reopen name modal
		if app.regPending {
			ll := strings.ToLower(line)
			if strings.Contains(ll, "already taken") ||
				strings.Contains(ll, "cannot be empty") ||
				strings.Contains(ll, "longer than") ||
				strings.Contains(ll, "invalid name") {
				// Show the server's error line in chat as well as status, then reopen name modal
				app.appendChatLine(line)
				app.flashStatusError(line)
				// Also mirror the error into the banner overlay so it's visible pre-join
				app.bannerMu.Lock()
				if app.bannerActive {
					app.bannerLines = append(app.bannerLines, line)
				}
				app.bannerMu.Unlock()
				// Keep chat UI available but focus name modal for resubmission
				app.gui.Update(func(g *gocui.Gui) error {
					return app.layoutNameModal(g)
				})
				continue
			}
		}
		if line == "" {
			// Keep blank lines for banner if still active
			app.bannerMu.Lock()
			if app.bannerActive {
				app.bannerLines = append(app.bannerLines, "")
				app.bannerMu.Unlock()
				app.gui.Update(func(g *gocui.Gui) error { return nil })
				continue
			}
			app.bannerMu.Unlock()
			continue
		}

		if strings.Contains(line, "[ENTER YOUR NAME]") {
			// If this same line also includes join confirmation, let the join handler take precedence.
			if strings.Contains(line, "You have joined the chat") {
				// do nothing; join handler above will process it
			} else if app.regPending || !app.nameEntered {
				// Don't add the prompt to banner lines to avoid duplication
				// Just ensure the name modal is open
				app.gui.Update(func(g *gocui.Gui) error {
					return app.layoutNameModal(g)
				})
				// Skip adding this line to chat to prevent duplication
				continue
			}
			// If prompt present but not actionable, skip it entirely
			continue
		}
		// If banner still active (pre-join), collect lines for banner and skip adding to chat
		app.bannerMu.Lock()
		if app.bannerActive && !app.nameEntered {
			app.bannerLines = append(app.bannerLines, line)
			app.bannerMu.Unlock()
			app.gui.Update(func(g *gocui.Gui) error { return nil })
			continue
		}
		app.bannerMu.Unlock()

		// Update users panel state from this line
		if app.maybeUpdateUsersFromLine(line) {
			app.renderUsers()
		}
		app.appendChatLine(line)
	}
}

func (app *App) sendLine(line string) error {
	if app.conn == nil {
		return fmt.Errorf("no active connection")
	}
	_, err := app.conn.Write([]byte(line + "\n"))
	return err
}

func (app *App) isShuttingDown() bool {
	select {
	case <-app.done:
		return true
	default:
		return false
	}
}

func (app *App) shutdown() {
	app.shutdownOnce.Do(func() {
		close(app.done)
		if app.ticker != nil {
			app.ticker.Stop()
		}
		if app.conn != nil {
			app.conn.Close()
		}
		app.wg.Wait()
	})
}
