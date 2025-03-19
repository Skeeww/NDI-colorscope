package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Button struct {
	DrawOptions *ebiten.DrawImageOptions
	Image       *ebiten.Image
}

type Game struct {
	// ASSETS
	cursorAsset *utils.Asset
	buttonAsset *ebiten.Image

	// WINDOWS
	winClock *ebiten.Image

	// UI
	quitButton *Button

	// FONTS
	Font *text.GoTextFaceSource
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d FPS", uint(ebiten.ActualFPS())), screen.Bounds().Dx()-58, 8)

	// UI Clock
	radius := 195.0
	alpha := (math.Pi * 2.0) / 60.0
	offset := -math.Pi / 2
	currentTime := time.Now()
	for i := 1; i < 60; i++ {
		x := float64(g.winClock.Bounds().Dx()/2) + math.Cos(alpha*float64(i)+offset)*float64(radius)
		y := float64(g.winClock.Bounds().Dy()/2) + math.Sin(alpha*float64(i)+offset)*float64(radius)
		if currentTime.Second() > i {
			vector.DrawFilledCircle(g.winClock, float32(x), float32(y), 5, color.White, true)
		}
	}
	textFace := &text.GoTextFace{
		Source: g.Font,
		Size:   60,
	}
	textW, textH := text.Measure(fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), textFace, 0.0)
	clockX := float64(g.winClock.Bounds().Dx()/2) - (textW / 2)
	clockY := float64(g.winClock.Bounds().Dy()/2) - (textH / 2)
	op := ebiten.DrawImageOptions{}
	op.GeoM.Translate(clockX, clockY)
	if currentTime.Second()%2 == 0 {
		text.Draw(g.winClock, fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), textFace, &text.DrawOptions{
			DrawImageOptions: op,
		})
	} else {
		text.Draw(g.winClock, fmt.Sprintf("%d %02d", currentTime.Hour(), currentTime.Minute()), textFace, &text.DrawOptions{
			DrawImageOptions: op,
		})
	}
	screen.DrawImage(g.winClock, nil)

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

	// Load fonts
	font, err := utils.LoadFontAsset("./assets/fonts/JetBrainsMono-ExtraBold.ttf")
	if err != nil {
		fmt.Println("WARN: Font could not be loaded,", err)
	} else {
		game.Font = font
	}

	// Create windows
	game.winClock = ebiten.NewImage(400, 400)

	ebiten.SetWindowSize(640*16/9, 640)
	ebiten.SetWindowTitle("ENSSATV Monitoring")
	ebiten.SetVsyncEnabled(false)
	ebiten.SetFullscreen(true)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
