package main

import (
	"image"
	"log"

	"enssat.tv/monitoring/libs/ndi"
	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Monitor) SettingsUpdate() {
	_, err := g.ui.Update(func(ctx *debugui.Context) error {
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
	})
	if err != nil {
		log.Println("WARN:", err)
	}
}
