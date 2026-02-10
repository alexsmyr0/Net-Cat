package main

import (
    "bufio"
    "fmt"
    "net"
    "sync"
    "time"

    "github.com/jroimartin/gocui"
)

type viewRect struct {
    x0 int
    y0 int
    x1 int
    y1 int
}

type App struct {
    gui    *gocui.Gui
    conn   net.Conn
    reader *bufio.Reader
    host   string

    mu         sync.Mutex
    autoScroll bool

    pendingChatMu    sync.Mutex
    pendingChatLines []string

    chatBoundsMu  sync.RWMutex
    chatBounds    viewRect
    chatBoundsSet bool

    nameEntered      bool
    nameModalOpen    bool
    currentName      string
    commandHintShown bool
    regPending       bool
    pendingName      string

    // users panel state
    usersMu    sync.RWMutex
    users      map[string]int // name -> color index
    usersDirty bool

    usersBounds    viewRect
    usersBoundsSet bool

    done         chan struct{}
    ticker       *time.Ticker
    wg           sync.WaitGroup
    shutdownOnce sync.Once

    statusMu      sync.Mutex
    baseStatus    string
    statusMessage string
    clockTime     string

    // ui readiness gate to ensure ordered initial rendering (banner, etc.)
    uiReadyOnce sync.Once
    uiReadyCh   chan struct{}

    // banner handling (pre-join)
    bannerMu     sync.Mutex
    bannerActive bool
    bannerLines  []string
}

func NewApp(gui *gocui.Gui, host string) *App {
    return &App{
        gui:          gui,
        host:         host,
        autoScroll:   true,
        users:        make(map[string]int),
        done:         make(chan struct{}),
        uiReadyCh:    make(chan struct{}),
        bannerActive: true,
    }
}

func (app *App) setChatBounds(x0, y0, x1, y1 int) {
    app.chatBoundsMu.Lock()
    app.chatBounds = viewRect{x0: x0, y0: y0, x1: x1, y1: y1}
    app.chatBoundsSet = true
    app.chatBoundsMu.Unlock()
}

func (app *App) getChatBounds() (viewRect, bool) {
    app.chatBoundsMu.RLock()
    rect := app.chatBounds
    set := app.chatBoundsSet
    app.chatBoundsMu.RUnlock()
    return rect, set
}

func (app *App) queuePendingChatLine(line string) {
    app.pendingChatMu.Lock()
    app.pendingChatLines = append(app.pendingChatLines, line)
    app.pendingChatMu.Unlock()
}

func (app *App) flushPendingChatLines(v *gocui.View) bool {
    app.pendingChatMu.Lock()
    pending := app.pendingChatLines
    app.pendingChatLines = nil
    app.pendingChatMu.Unlock()

    if len(pending) == 0 {
        return false
    }
    for _, line := range pending {
        if _, _, ok := findNameColumn(line); ok {
            fmt.Fprintln(v, "  "+line)
        } else {
            fmt.Fprintln(v, line)
        }
    }
    return true
}

func (app *App) setAutoScroll(enabled bool) {
    app.mu.Lock()
    app.autoScroll = enabled
    app.mu.Unlock()
}
