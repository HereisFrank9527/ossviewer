package main

import (
    "log"

    "github.com/wailsapp/wails/v2"
    "github.com/wailsapp/wails/v2/pkg/options"
    "ossviewer/internal/app"
)

func main() {
    // Create an instance of the app structure
    appInstance := app.NewApp()

    // Create application with options
    err := wails.Run(&options.App{
        Title:  "OSSViewer",
        Width:  1200,
        Height: 800,
        BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
        OnStartup:       appInstance.Startup,
        OnShutdown:      appInstance.Shutdown,
        Bind: []interface{}{
            appInstance,
        },
    })

    if err != nil {
        log.Fatal(err)
    }
}