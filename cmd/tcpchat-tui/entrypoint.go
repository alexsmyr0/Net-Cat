package main

import (
    "errors"
    "log"
    "os"

    "github.com/jroimartin/gocui"
)

func main() {
    host := "localhost:8989"
    if len(os.Args) > 1 {
        host = os.Args[1]
    }

    g, err := gocui.NewGui(gocui.OutputNormal)
    if err != nil {
        log.Panicln(err)
    }
    defer g.Close()

    app := NewApp(g, host)
    if err := app.connect(); err != nil {
        log.Fatalf("Failed to connect to %s: %v", host, err)
    }
    defer app.shutdown()

    g.SetManagerFunc(func(gui *gocui.Gui) error { return app.layout(gui) })
    if err := app.setKeybindings(); err != nil {
        log.Panicln(err)
    }

    app.startBackground()

    if err := g.MainLoop(); err != nil && !errors.Is(err, gocui.ErrQuit) {
        log.Panicln(err)
    }
}

