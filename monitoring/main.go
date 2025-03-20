package main

import (
	"fmt"
	"log"
	"sync"

	"enssat.tv/monitoring/utils"
	"enssat.tv/monitoring/widgets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Button struct {
	DrawOptions *ebiten.DrawImageOptions
	Image       *ebiten.Image
}

type Game struct {
	// ASSETS
	cursorAsset *utils.Asset
	buttonAsset *ebiten.Image

	// WIDGETS
	clock  widgets.Widgeter
	status widgets.Widgeter

	// UI
	quitButton *Button

	// DATA
	obsWebsocketStatus bool
	muObsWebSocket     *sync.Mutex
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d FPS", uint(ebiten.ActualFPS())), screen.Bounds().Dx()-58, 8)

	// Widgets
	g.clock.Render(screen)
	g.status.RenderAt(screen, 600, 0)

	// UI Cursor
	cursorX, cursorY := ebiten.CursorPosition()
	g.cursorAsset.SetPosition(float64(cursorX), float64(cursorY))
	g.cursorAsset.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 1920, 1080
}

func main() {
	game := &Game{
		obsWebsocketStatus: false,
		muObsWebSocket:     &sync.Mutex{},
	}

	// Load cursorAsset
	cursorAsset, err := utils.NewAssetFromPath("./assets/cursor-idle.png")
	if err != nil {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		fmt.Println("WARN: Cursor asset could not be loaded,", err)
	} else {
		cursorAsset.SetScaleFactor(4)
		game.cursorAsset = cursorAsset
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}

	// Load buttonAsset
	buttonAsset, err := utils.LoadImageAsset("./assets/button-idle.png")
	if err != nil {
		fmt.Println("WARN: Cursor asset could not be loaded,", err)
	} else {
		game.buttonAsset = buttonAsset
	}

	// Add quitButton
	game.quitButton = &Button{
		DrawOptions: &ebiten.DrawImageOptions{},
		Image:       game.buttonAsset,
	}

	clock, err := widgets.NewClockWidget()
	if err != nil {
		log.Fatal(err)
	}
	game.clock = clock

	status, err := widgets.NewStatusWidget()
	if err != nil {
		log.Fatal(err)
	}
	game.status = status

	ebiten.SetWindowSize(640*16/9, 640)
	ebiten.SetWindowTitle("ENSSATV Monitoring")
	ebiten.SetVsyncEnabled(false)
	ebiten.SetFullscreen(true)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
