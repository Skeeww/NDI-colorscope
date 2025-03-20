package widgets

import (
	"log"
	"sync"
	"time"

	"enssat.tv/monitoring/utils"
	"github.com/gorilla/websocket"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type StatusWidget struct {
	Widget
	textFont          *text.GoTextFace
	onlineAsset       *utils.Asset
	offlineAsset      *utils.Asset
	obsStatus         bool
	muObsStatus       *sync.Mutex
	monitoringStart   bool
	muMonitoringStart *sync.Mutex
}

func (w *StatusWidget) monitor() {
	w.muMonitoringStart.Lock()
	if w.monitoringStart {
		w.muMonitoringStart.Unlock()
		return
	}
	w.monitoringStart = true
	w.muMonitoringStart.Unlock()
	defer func() {
		w.muMonitoringStart.Lock()
		w.monitoringStart = false
		w.muMonitoringStart.Unlock()
	}()

	log.Println("Connecting to WS")
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.Dial("ws://127.0.0.1:4455", nil)
	if err != nil {
		w.muObsStatus.Lock()
		w.obsStatus = false
		w.muObsStatus.Unlock()
		log.Println("WARN:", err)
		time.Sleep(5 * time.Second)
		return
	}
	log.Println("Connected to WS")
	defer conn.Close()
	for {
		_, buf, err := conn.ReadMessage()
		if err != nil {
			w.muObsStatus.Lock()
			w.obsStatus = false
			w.muObsStatus.Unlock()
			log.Println("WARN:", err)
			time.Sleep(5 * time.Second)
			return
		}
		log.Println(string(buf))
		w.muObsStatus.Lock()
		w.obsStatus = true
		w.muObsStatus.Unlock()
	}
}

func NewStatusWidget() (*StatusWidget, error) {
	font, err := utils.LoadFontAsset("./assets/fonts/JetBrainsMono-ExtraBold.ttf")
	if err != nil {
		return nil, err
	}

	online, err := utils.NewAssetFromPath("./assets/status-online.png")
	if err != nil {
		return nil, err
	}
	online.SetScale(32, 32)

	offline, err := utils.NewAssetFromPath("./assets/status-offline.png")
	if err != nil {
		return nil, err
	}
	offline.SetScale(32, 32)

	return &StatusWidget{
		Widget: Widget{
			Name:      "Status",
			Height:    200,
			Width:     400,
			OffScreen: ebiten.NewImage(200, 400),
			Font:      font,
		},
		textFont: &text.GoTextFace{
			Source: font,
			Size:   24,
		},
		onlineAsset:       online,
		offlineAsset:      offline,
		obsStatus:         false,
		muObsStatus:       &sync.Mutex{},
		monitoringStart:   false,
		muMonitoringStart: &sync.Mutex{},
	}, nil
}

func (w *StatusWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *StatusWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.Widget.RenderAt(screen, x, y)

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	w.muMonitoringStart.Lock()
	if !w.monitoringStart {
		go w.monitor()
	}
	w.muMonitoringStart.Unlock()

	w.muObsStatus.Lock()
	if w.obsStatus {
		w.onlineAsset.SetPosition(16, 16)
		w.onlineAsset.Draw(w.OffScreen)
	} else {
		w.offlineAsset.SetPosition(16, 16)
		w.offlineAsset.Draw(w.OffScreen)
	}
	w.muObsStatus.Unlock()

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}
