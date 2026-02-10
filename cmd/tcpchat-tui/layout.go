package main

import (
    "fmt"
    "log"
    "strings"

    "github.com/jroimartin/gocui"
)

func (app *App) layout(g *gocui.Gui) error {
    maxX, maxY := g.Size()

    // Handle tiny terminals gracefully
    if maxX < 10 || maxY < 5 {
        return app.layoutTooSmall(g, maxX, maxY)
    }

    // Status bar (top line) - ensure it has height of at least 1
    statusX0, statusY0, statusX1, statusY1, err := validateCoords(0, 0, maxX-1, 0, maxX, maxY)
    if err != nil {
        return err
    }
    // Ensure status bar has minimum height of 1 (gocui may require y1 > y0)
    if statusY1 <= statusY0 {
        statusY1 = statusY0 + 1
        if statusY1 >= maxY {
            statusY1 = maxY - 1
        }
    }
    if v, err := g.SetView("status", statusX0, statusY0, statusX1, statusY1); err != nil {
        if err != gocui.ErrUnknownView {
            return err
        }
        v.Frame = false
    }
    if err := app.drawStatus(g); err != nil {
        return err
    }

    // Input area (bottom section)
    // Before join, keep it compact to maximize banner visibility.
    inputHeight := 4
    if !app.nameEntered {
        inputHeight = 2
    } else if maxY < 8 { // For very small terminals, use fewer lines
        inputHeight = 2
    }

    inputY0 := maxY - inputHeight - 1 // -1 for the frame
    inputY1 := maxY - 1

    // Ensure input area has minimum space
    if inputY0 < 2 {
        inputY0 = 2
    }
    if inputY1 <= inputY0 {
        inputY1 = inputY0 + 1
    }

    inputX0, inputY0, inputX1, inputY1, err := validateCoords(0, inputY0, maxX-1, inputY1, maxX, maxY)
    if err != nil {
        return err
    }
    inputView, err := g.SetView("input", inputX0, inputY0, inputX1, inputY1)
    if err != nil {
        if err != gocui.ErrUnknownView {
            return err
        }
        inputView.Editable = true
        inputView.Wrap = true // Enable wrapping for multi-line input
        inputView.Autoscroll = false
        if app.nameEntered {
            if _, err := g.SetCurrentView("input"); err != nil {
                return err
            }
        }
    }
    inputView.Title = inputTitleWithHint

    // Compute users panel width (if screen allows)
    usersEnabled := false
    usersWidth := 22
    if maxX >= 50 {
        usersEnabled = true
        if usersWidth > maxX/2 {
            usersWidth = maxX / 2
        }
        if usersWidth < 16 {
            usersWidth = 16
        }
    }

    // Chat area (middle section) - adjust to accommodate larger input area and optional users panel
    chatY1 := inputY0 - 1
    if chatY1 < 1 {
        chatY1 = 1
    }
    chatRight := maxX - 1
    if usersEnabled {
        chatRight = maxX - usersWidth - 2 // leave small gap
        if chatRight < 10 {
            chatRight = maxX - 1 // fallback if too small
            usersEnabled = false
        }
    }
    chatX0, chatY0, chatX1, chatY1, err := validateCoords(0, 1, chatRight, chatY1, maxX, maxY)
    if err != nil {
        return err
    }
    chatView, err := g.SetView("chat", chatX0, chatY0, chatX1, chatY1)
    if err != nil {
        if err != gocui.ErrUnknownView {
            return err
        }
        chatView.Title = "Chat"
        // Keep wrapping disabled to preserve ASCII banner (avoid reflow)
        chatView.Wrap = false
        chatView.Autoscroll = true
        // First time chat is created, mark UI as ready so reader can start emitting
        app.uiReadyOnce.Do(func() { close(app.uiReadyCh) })
    }
    app.setChatBounds(chatX0, chatY0, chatX1, chatY1)

    if chatView != nil {
        // Preserve ASCII: keep wrapping disabled always
        chatView.Wrap = false
        // If banner is active, paint it as an overlay view inside chat bounds
        app.bannerMu.Lock()
        bannerActive := app.bannerActive
        lines := append([]string(nil), app.bannerLines...)
        app.bannerMu.Unlock()
        if bannerActive && len(lines) > 0 {
            // Create a banner view sized to its content, just inside chat frame
            bx0 := chatX0 + 1
            by0 := chatY0 + 1
            // Limit height to available space
            _, chatH := chatView.Size()
            maxLines := chatH
            if maxLines < 0 {
                maxLines = 0
            }
            h := len(lines)
            if h > maxLines {
                h = maxLines
            }
            if h <= 0 {
                // no vertical space to draw banner this cycle
                goto afterBanner
            }
            by1 := by0 + h // gocui requires y1 > y0
            bx1 := chatX1 - 1
            vx0, vy0, vx1, vy1, _ := validateCoords(bx0, by0, bx1, by1, maxX, maxY)
            bv, berr := g.SetView("banner", vx0, vy0, vx1, vy1)
            if berr != nil && berr != gocui.ErrUnknownView {
                return berr
            }
            bv.Frame = false
            bv.Wrap = false
            bv.Autoscroll = false
            bv.Clear()
            // If banner is taller than available space, keep the bottom part
            // so the welcome and prompt are always visible.
            start := len(lines) - h
            if start < 0 {
                start = 0
            }
            toPrint := lines[start:]
            // Write exactly these lines without an extra trailing newline
            fmt.Fprint(bv, strings.Join(toPrint, "\n"))
            g.SetViewOnTop("banner")
        } else {
            // Remove banner view if present
            _ = app.deleteViewIfExists(g, "banner")
        }
    afterBanner:
        if app.flushPendingChatLines(chatView) {
            app.mu.Lock()
            auto := app.autoScroll
            app.mu.Unlock()
            if auto {
                if err := app.scrollViewToBottom(chatView); err != nil {
                    return err
                }
            } else {
                chatView.Autoscroll = false
            }
        }
        // Ensure gutter overlays match the current visible region
        if err := app.renderChatGutter(g); err != nil {
            return err
        }
    }

    // Users panel
    if usersEnabled {
        usersX0 := chatX1 + 2
        usersY0 := chatY0
        usersX1 := maxX - 1
        usersY1 := chatY1
        ux0, uy0, ux1, uy1, err := validateCoords(usersX0, usersY0, usersX1, usersY1, maxX, maxY)
        if err != nil {
            return err
        }
        v, err := g.SetView("users", ux0, uy0, ux1, uy1)
        if err != nil {
            if err != gocui.ErrUnknownView {
                return err
            }
            v.Title = "Users"
            v.Wrap = false
            v.Autoscroll = false
            // Use default colors; per-user color swatches are drawn as overlays
            v.FgColor = gocui.ColorDefault
            v.BgColor = gocui.ColorDefault
        }
        app.setUsersBounds(ux0, uy0, ux1, uy1)
        if err := app.drawUsers(g); err != nil {
            return err
        }
    } else {
        // Remove users view and any swatches if panel not enabled
        _ = app.deleteViewIfExists(g, "users")
        app.clearUserSwatches(g)
        app.clearUsersBounds()
    }

    if !app.nameEntered {
        if err := app.layoutNameModal(g); err != nil {
            return err
        }
    } else if app.nameModalOpen {
        if err := app.hideNameModal(g); err != nil {
            return err
        }
    }

    return nil
}

func (app *App) layoutTooSmall(g *gocui.Gui, maxX, maxY int) error {
    // Delete existing views to prevent conflicts
    viewNames := []string{"status", "chat", "input", "name"}
    for _, name := range viewNames {
        if err := g.DeleteView(name); err != nil && err != gocui.ErrUnknownView {
            // Log but don't return error - we want to continue
            log.Printf("Warning: failed to delete view %s: %v", name, err)
        }
    }

    // Create a full-screen resize message view
    resizeX0, resizeY0, resizeX1, resizeY1, err := validateCoords(0, 0, maxX-1, maxY-1, maxX, maxY)
    if err != nil {
        return err
    }

    v, err := g.SetView("resize", resizeX0, resizeY0, resizeX1, resizeY1)
    if err != nil {
        if err != gocui.ErrUnknownView {
            return err
        }
        v.Frame = false
        v.Wrap = true
    }

    // Clear and write resize message
    v.Clear()
    message := fmt.Sprintf("Terminal too small (%dx%d)\n\nMinimum size: 10x5\nPlease resize your terminal\n\nPress Ctrl+C to quit", maxX, maxY)
    fmt.Fprint(v, message)

    // Set as current view
    if _, err := g.SetCurrentView("resize"); err != nil {
        // Don't return error if SetCurrentView fails
        log.Printf("Warning: failed to set current view to resize: %v", err)
    }

    return nil
}

func (app *App) layoutNameModal(g *gocui.Gui) error {
    maxX, maxY := g.Size()
    width := nameModalDefaultWidth
    if width > maxX-2 {
        width = maxX - 2
    }
    if width < 10 {
        width = maxX - 2
    }
    if width < 1 {
        width = 1
    }
    height := nameModalDefaultHeight
    if height > maxY-2 {
        height = maxY - 2
    }
    if height < 1 {
        height = 1
    }

    x0 := (maxX - width) / 2
    y0 := (maxY - height) / 2
    x1 := x0 + width - 1
    y1 := y0 + height - 1

    if rect, ok := app.getChatBounds(); ok {
        rectWidth := rect.x1 - rect.x0 + 1
        rectHeight := rect.y1 - rect.y0 + 1
        if rectWidth > 0 && rectHeight > 0 {
            if width > rectWidth {
                width = rectWidth
                if width < 1 {
                    width = 1
                }
            }
            if height > rectHeight {
                height = rectHeight
                if height < 1 {
                    height = 1
                }
            }

            desiredX0 := rect.x0 + nameModalLeftPadding
            minX0 := rect.x0
            maxX0 := rect.x1 - width + 1
            if maxX0 < minX0 {
                maxX0 = minX0
            }
            if desiredX0 < minX0 {
                x0 = minX0
            } else if desiredX0 > maxX0 {
                x0 = maxX0
            } else {
                x0 = desiredX0
            }
            x1 = x0 + width - 1

            // Place the name modal just below the banner if active, otherwise use default offset
            desiredY0 := rect.y0 + nameModalBannerOffset
            app.bannerMu.Lock()
            if app.bannerActive && len(app.bannerLines) > 0 {
                desiredY0 = rect.y0 + 1 + len(app.bannerLines) + 1
            }
            app.bannerMu.Unlock()
            minY0 := rect.y0
            maxY0 := rect.y1 - height + 1
            if maxY0 < minY0 {
                maxY0 = minY0
            }
            if desiredY0 < minY0 {
                y0 = minY0
            } else if desiredY0 > maxY0 {
                y0 = maxY0
            } else {
                y0 = desiredY0
            }
            y1 = y0 + height - 1
        }
    }

    nameX0, nameY0, nameX1, nameY1, err := validateCoords(x0, y0, x1, y1, maxX, maxY)
    if err != nil {
        return err
    }
    v, err := g.SetView("name", nameX0, nameY0, nameX1, nameY1)
    if err != nil {
        if err != gocui.ErrUnknownView {
            return err
        }
        v.Title = "Enter your name"
        v.Frame = true
        v.Editable = true
        v.Wrap = false
        v.Autoscroll = false
        v.Clear()
        v.SetCursor(0, 0)
    }

    app.nameModalOpen = true
    g.SetViewOnTop("name")
    if _, err := g.SetCurrentView("name"); err != nil {
        return err
    }

    return nil
}

func (app *App) hideNameModal(g *gocui.Gui) error {
    app.nameModalOpen = false
    if err := g.DeleteView("name"); err != nil && err != gocui.ErrUnknownView {
        return err
    }
    return nil
}

