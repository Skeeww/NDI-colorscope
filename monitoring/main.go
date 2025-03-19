package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var op *ebiten.DrawImageOptions = &ebiten.DrawImageOptions{}

type Button struct {
	DrawOptions *ebiten.DrawImageOptions
	Image       *ebiten.Image
}

type Game struct {
	// Assets
	cursorAsset *Asset
	buttonAsset *ebiten.Image

	// UI
	quitButton *Button
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf("%d FPS", uint(ebiten.ActualFPS())))

	// UI Button
	op.GeoM.Reset()
	op.GeoM.Translate(float64(screen.Bounds().Dx()-32), 0)
	screen.DrawImage(g.quitButton.Image, op)

	// UI Cursor
	cursorX, cursorY := ebiten.CursorPosition()
	g.cursorAsset.SetPosition(float64(cursorX), float64(cursorY))
	g.cursorAsset.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	game := &Game{}

	// Load cursorAsset
	cursorAsset, err := NewAssetFromPath("./assets/cursor-idle.png")
	if err != nil {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		fmt.Println("WARN: Cursor asset could not be loaded,", err)
	} else {
		game.cursorAsset = cursorAsset
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}

	// Load buttonAsset
	buttonAsset, err := LoadImageAsset("./assets/button-idle.png")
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

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("ENSSATV Monitoring")
	ebiten.SetVsyncEnabled(false)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
