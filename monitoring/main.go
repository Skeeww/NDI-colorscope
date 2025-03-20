package main

import (
	"fmt"
	"log"

	"enssat.tv/monitoring/services"
	"enssat.tv/monitoring/utils"
	"enssat.tv/monitoring/widgets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct {
	// ASSETS
	cursorAsset *utils.Asset

	// WIDGETS
	clock  widgets.Widgeter
	status widgets.Widgeter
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
	game := &Game{}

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

	clock, err := widgets.NewClockWidget()
	if err != nil {
		log.Fatal(err)
	}

	srvs := []services.Servicer{
		services.NewObsService(nil),
		services.NewInternetService("google.fr"),
		services.NewBandwidthService(nil),
		services.NewResolutionService(nil),
		services.NewFramerateService(nil),
	}
	status, err := widgets.NewStatusWidget(srvs)
	if err != nil {
		log.Fatal(err)
	}

	game.clock = clock
	game.status = status

	ebiten.SetWindowSize(640*16/9, 640)
	ebiten.SetWindowTitle("ENSSATV Monitoring")
	ebiten.SetVsyncEnabled(true)
	ebiten.SetFullscreen(false)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
