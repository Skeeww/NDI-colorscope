package main

import (
	"fmt"
	"log"
	"time"

	"enssat.tv/monitoring/services"
	"enssat.tv/monitoring/utils"
	"enssat.tv/monitoring/widgets"
	"github.com/andreykaipov/goobs"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct {
	// ASSETS
	cursorAsset *utils.Asset

	// WIDGETS
	clock  widgets.Widgeter
	status widgets.Widgeter

	// SERVICES
	obsService services.Servicer
	netService services.Servicer

	// OBS CLIENT
	obsClientP **goobs.Client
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

func (g *Game) CreateObsClient() {
	defer func() {
		*g.obsClientP = nil
		g.obsService.Monitor()
		time.Sleep(5 * time.Second)
		go g.CreateObsClient()
	}()

	client, err := goobs.New("127.0.0.1:4455")
	if err != nil {
		log.Println("WARN:", err)
		return
	}
	*g.obsClientP = client
	defer client.Disconnect()

	g.obsService.Monitor()
	go client.Listen(func(a any) {
		g.obsService.Monitor()
	})

	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()

	for {
		<-tick.C
		_, err := client.General.GetVersion()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		g.obsService.Monitor()
	}
}

func main() {
	game := &Game{
		obsClientP: new(*goobs.Client),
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

	clock, err := widgets.NewClockWidget()
	if err != nil {
		log.Fatal(err)
	}

	game.obsService = services.NewObsMultiService(game.obsClientP)
	game.netService = services.NewInternetService("google.fr")

	// Reconnecting OBS Websocket
	go game.CreateObsClient()

	status, err := widgets.NewStatusWidget([]services.Servicer{game.netService, game.obsService})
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
