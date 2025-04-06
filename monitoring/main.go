package main

import (
	"context"
	"fmt"
	"image"
	"log"
	"math"
	"runtime"
	"strconv"
	"time"

	"enssat.tv/monitoring/assets"
	"enssat.tv/monitoring/libs/ndi"
	"enssat.tv/monitoring/scopes"
	"enssat.tv/monitoring/services"
	"enssat.tv/monitoring/utils"
	"enssat.tv/monitoring/widgets"
	"github.com/andreykaipov/goobs"
	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type MonitorSettings struct {
	Vsync                 bool
	Fullscreen            bool
	ObsEndpoint           string
	NetEndpoint           string
	ScopeRefreshRate      int
	VectorscopeDownsample int
	WaveformRefreshRate   int
	WaveformDownsample    int
}

type Monitor struct {
	// CONTEXT
	ctx       context.Context
	obsCtx    context.Context
	ndiCtx    context.Context
	obsCancel context.CancelFunc
	ndiCancel context.CancelFunc

	// SETTINGS
	settings MonitorSettings

	// UI
	ui debugui.DebugUI

	// ASSETS
	cursorAsset *utils.Asset

	// WIDGETS
	clock          widgets.Widgeter
	status         widgets.Widgeter
	bandwidthStats widgets.Widgeter
	vectoreScope   widgets.Widgeter
	waveformAll    widgets.Widgeter
	waveformR      widgets.Widgeter
	waveformG      widgets.Widgeter
	waveformB      widgets.Widgeter

	// SERVICES
	obsService services.Servicer
	netService services.Servicer

	// OBS CLIENT
	obsClientP **goobs.Client

	// NDI
	ndiSources            []*ndi.NDISource
	ndiSelectedSource     *ndi.NDISource
	videoBufferChannel    chan *ndi.VideoFrame
	ndiCurrentVideoFrame  *ndi.VideoFrame
	ndiOutput             *ebiten.Image
	ndiOutputLastTimecode *string

	// Scopes
	vectorScopeImageBank *utils.TwoBankRGBAImage
	waveformAllImageBank *utils.TwoBankRGBAImage
	waveformRImageBank   *utils.TwoBankRGBAImage
	waveformGImageBank   *utils.TwoBankRGBAImage
	waveformBImageBank   *utils.TwoBankRGBAImage
}

var memStats runtime.MemStats
var it = 0
var maxIt = 50

func (g *Monitor) Update() error {
	select {
	case frame := <-g.videoBufferChannel:
		g.ndiCurrentVideoFrame = frame
		*g.ndiOutputLastTimecode = strconv.Itoa(int(frame.Timecode))
	default:
		break
	}

	// Settings UI
	if _, err := g.ui.Update(func(ctx *debugui.Context) error {
		ctx.Window("Settings", image.Rect(0, 0, 250, 350), func(layout debugui.ContainerLayout) {
			ctx.Header("Rendering", true, func() {
				vSyncCheckbox := ctx.Checkbox(&g.settings.Vsync, "VSync")
				vSyncCheckbox.On(func() {
					log.Println("VSync=", g.settings.Vsync)
					ebiten.SetVsyncEnabled(g.settings.Vsync)
				})
				fullScreenCheckbox := ctx.Checkbox(&g.settings.Fullscreen, "Fullscreen")
				fullScreenCheckbox.On(func() {
					log.Println("Fullscreen=", g.settings.Fullscreen)
					ebiten.SetFullscreen(g.settings.Fullscreen)
				})
			})
			ctx.Header("OBS", true, func() {
				ctx.Text("WS address")
				ctx.TextField(&g.settings.ObsEndpoint)
			})
			ctx.Header("NDI", true, func() {
				if g.ndiSelectedSource != nil {
					return
				}
				ctx.Text("Available sources")
				var selectedSourceName string
				if g.ndiSelectedSource != nil {
					selectedSourceName = g.ndiSelectedSource.GetName()
				}
				for _, source := range g.ndiSources {
					sourceName := source.GetName()
					isSelected := false
					if selectedSourceName == sourceName {
						isSelected = true
					}
					sourceCheckbox := ctx.Checkbox(&isSelected, source.GetName())
					sourceCheckbox.On(func() {
						g.ndiSelectedSource = source
						g.videoBufferChannel, _ = ndi.RecvSource(*g.ndiSelectedSource)
						go func() {
							firstFrame := <-g.videoBufferChannel
							g.ndiCurrentVideoFrame = firstFrame
							g.ndiOutput = ebiten.NewImageWithOptions(image.Rect(0, 0, int(firstFrame.XRes), int(firstFrame.YRes)), &ebiten.NewImageOptions{
								Unmanaged: true,
							})
						}()
					})
				}
			})
			ctx.Header("Scopes", true, func() {
				ctx.Text("Refreshrate")
				ctx.Slider(&g.settings.ScopeRefreshRate, 10, 60, 1)
				ctx.Text("Vectorscope Downsample")
				ctx.Slider(&g.settings.VectorscopeDownsample, 1, 64, 3)
				ctx.Text("Waveforme Downsample")
				ctx.Slider(&g.settings.WaveformDownsample, 1, 64, 3)
			})
			ctx.Header("Actions", true, func() {
				quitButton := ctx.Button("Quitter")
				quitButton.On(func() {
					g.ndiCancel()
					g.obsCancel()
					log.Fatal(ebiten.Termination)
				})
			})
		})
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if it > maxIt {
		it = 0
		runtime.ReadMemStats(&memStats)
	}
	it++

	return nil
}

func (g *Monitor) Draw(screen *ebiten.Image) {
	// NDI
	if g.ndiOutput != nil && g.ndiCurrentVideoFrame != nil {
		g.ndiOutput.Clear()
		g.ndiOutput.WritePixels(*g.ndiCurrentVideoFrame.Frame)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Reset()
		op.GeoM.Scale(float64(screen.Bounds().Dx())/float64(g.ndiCurrentVideoFrame.XRes), float64(screen.Bounds().Dy())/float64(g.ndiCurrentVideoFrame.YRes))
		screen.DrawImage(g.ndiOutput, op)
		// Vectorscope
		g.vectoreScope.RenderAt(screen, 0, 1080-325)

		// Waveform
		g.waveformAll.RenderAt(screen, 225, 1080-125)
		g.waveformR.RenderAt(screen, 225+450, 1080-125)
		g.waveformG.RenderAt(screen, 225+(450*2), 1080-125)
		g.waveformB.RenderAt(screen, 225+(450*3), 1080-125)
	}

	// Widgets
	g.clock.Render(screen)
	g.status.RenderAt(screen, 600, 0)
	g.bandwidthStats.RenderAt(screen, 750, 0)

	// Settings UI
	g.ui.Draw(screen)

	// UI Cursor
	cursorX, cursorY := ebiten.CursorPosition()
	g.cursorAsset.SetPosition(float64(cursorX), float64(cursorY))
	g.cursorAsset.Draw(screen)

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d FPS", uint(ebiten.ActualFPS())), screen.Bounds().Dx()-58, 8)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HEAP: %d Mb", memStats.HeapAlloc/1000000), screen.Bounds().Dx()-128, 8*3)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HEAP OBJ: %d", memStats.HeapObjects), screen.Bounds().Dx()-128, 8*5)
}

func (g *Monitor) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 1920, 1080
}

func main() {
	game := &Monitor{
		ctx: context.Background(),
		settings: MonitorSettings{
			Vsync:                 false,
			Fullscreen:            false,
			ObsEndpoint:           "127.0.0.1:4455",
			NetEndpoint:           "google.fr",
			ScopeRefreshRate:      30,
			VectorscopeDownsample: 27,
			WaveformRefreshRate:   30,
			WaveformDownsample:    27,
		},
		obsClientP:            new(*goobs.Client),
		ndiOutputLastTimecode: new(string),
		vectorScopeImageBank:  utils.NewTwoBankRGBAImage(250, 250),
		waveformAllImageBank:  utils.NewTwoBankRGBAImage(450, 250),
		waveformRImageBank:    utils.NewTwoBankRGBAImage(450, 250),
		waveformGImageBank:    utils.NewTwoBankRGBAImage(450, 250),
		waveformBImageBank:    utils.NewTwoBankRGBAImage(450, 250),
	}
	game.obsService = services.NewObsMultiService(game.obsClientP)
	game.netService = services.NewInternetService(game.settings.NetEndpoint, &services.ServiceOptions{
		SelfLaunch:  true,
		RefreshRate: 5 * time.Second,
	})
	game.obsCtx, game.obsCancel = context.WithCancel(game.ctx)
	game.ndiCtx, game.ndiCancel = context.WithCancel(game.ctx)

	// Handle OBS Websocket
	go game.CreateObsClient()

	// Load cursorAsset
	cursorAsset, err := utils.NewAsset(assets.CursorImage)
	if err != nil {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		fmt.Println("WARN: Cursor asset could not be loaded,", err)
	} else {
		cursorAsset.SetScaleFactor(4)
		game.cursorAsset = cursorAsset
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}

	game.clock, err = widgets.NewClockWidget()
	if err != nil {
		log.Fatal(err)
	}
	game.status, err = widgets.NewStatusWidget([]services.Servicer{game.netService, game.obsService})
	if err != nil {
		log.Fatal(err)
	}

	// if obsService, ok := game.obsService.(*services.ObsMultiService); ok {
	// 	game.bandwidthStats, err = widgets.NewStatisticWidget("Bandwidth", &obsService.CurrentBandwidth)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// }
	game.bandwidthStats, _ = widgets.NewStatisticWidget("Bandwidth", game.ndiOutputLastTimecode)

	ndiHandler, err := ndi.LoadNDI()
	if err == nil {
		defer func() {
			if err := ndi.UnloadNDI(ndiHandler); err != nil {
				panic(err)
			}
		}()

		game.vectoreScope, err = widgets.NewVectorscopeWidget(game.vectorScopeImageBank)
		if err != nil {
			log.Fatal(err)
		}
		game.waveformAll, err = widgets.NewWaveformWidget(game.waveformAllImageBank)
		if err != nil {
			log.Fatal(err)
		}
		game.waveformR, err = widgets.NewWaveformWidget(game.waveformRImageBank)
		if err != nil {
			log.Fatal(err)
		}
		game.waveformG, err = widgets.NewWaveformWidget(game.waveformGImageBank)
		if err != nil {
			log.Fatal(err)
		}
		game.waveformB, err = widgets.NewWaveformWidget(game.waveformBImageBank)
		if err != nil {
			log.Fatal(err)
		}

		// Handle NDI Sources
		go game.FetchNDISources()

		go func() {
			for {
				if game.ndiCurrentVideoFrame == nil {
					continue
				}

				game.vectorScopeImageBank.SetImage(scopes.GenerateVectorscope(game.ndiCurrentVideoFrame, &scopes.VectorscopeOptions{
					Downsampling: game.settings.VectorscopeDownsample,
				}))
				game.waveformAllImageBank.SetImage(scopes.GenerateWaveform(game.ndiCurrentVideoFrame, &scopes.WaveformOptions{
					Downsampling: game.settings.WaveformDownsample,
					Color:        scopes.ColorAll,
				}))
				game.waveformRImageBank.SetImage(scopes.GenerateWaveform(game.ndiCurrentVideoFrame, &scopes.WaveformOptions{
					Downsampling: game.settings.WaveformDownsample,
					Color:        scopes.ColorRed,
				}))
				game.waveformGImageBank.SetImage(scopes.GenerateWaveform(game.ndiCurrentVideoFrame, &scopes.WaveformOptions{
					Downsampling: game.settings.WaveformDownsample,
					Color:        scopes.ColorBlue,
				}))
				game.waveformBImageBank.SetImage(scopes.GenerateWaveform(game.ndiCurrentVideoFrame, &scopes.WaveformOptions{
					Downsampling: game.settings.WaveformDownsample,
					Color:        scopes.ColorGreen,
				}))

				time.Sleep(time.Duration(math.Round(1000.0/float64(game.settings.ScopeRefreshRate))) * time.Millisecond)
			}
		}()
	} else {
		log.Println("Could not load libndi.so:", err)
	}

	ebiten.SetWindowSize(640*16/9, 640)
	ebiten.SetWindowTitle("ENSSATV Monitoring")
	ebiten.SetVsyncEnabled(game.settings.Vsync)
	ebiten.SetFullscreen(game.settings.Fullscreen)

	if err := ebiten.RunGameWithOptions(game, &ebiten.RunGameOptions{
		DisableHiDPI:    false,
		SingleThread:    false,
		GraphicsLibrary: ebiten.GraphicsLibraryAuto,
	}); err != nil {
		log.Fatal(err)
	}
}
