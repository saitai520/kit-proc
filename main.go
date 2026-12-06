// kit-proc Wails GUI 入口。
package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	err := wails.Run(&options.App{
		Title:            "kit-proc · 用户进程管理",
		Width:            1280,
		Height:           800,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 255},
		Bind:             []interface{}{NewApp()},
	})
	if err != nil {
		println("错误:", err.Error())
	}
}
