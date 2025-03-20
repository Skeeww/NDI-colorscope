package services

import (
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type ObsService struct {
	Endpoint           string
	IsMonitoring       bool
	IsOnline           bool
	CurrentBandwidth   float32
	TargetBandwidth    float32
	MuIsMonitoring     *sync.Mutex
	MuIsOnline         *sync.Mutex
	MuCurrentBandwidth *sync.Mutex
	MuTargetBandwidth  *sync.Mutex
}

func NewObsService(endpoint string) *ObsService {
	service := &ObsService{
		Endpoint:           endpoint,
		IsMonitoring:       false,
		IsOnline:           false,
		CurrentBandwidth:   0.0,
		TargetBandwidth:    0.0,
		MuIsMonitoring:     &sync.Mutex{},
		MuIsOnline:         &sync.Mutex{},
		MuCurrentBandwidth: &sync.Mutex{},
		MuTargetBandwidth:  &sync.Mutex{},
	}

	go service.Monitor()

	return service
}

func (s *ObsService) Reset() {
	s.MuCurrentBandwidth.Lock()
	s.CurrentBandwidth = 0.0
	s.MuCurrentBandwidth.Unlock()

	s.MuTargetBandwidth.Lock()
	s.TargetBandwidth = 0.0
	s.MuTargetBandwidth.Unlock()

	s.MuIsOnline.Lock()
	s.IsOnline = false
	s.MuIsOnline.Unlock()
}

func (s *ObsService) Monitor() {
	s.MuIsMonitoring.Lock()
	if s.IsMonitoring {
		s.MuIsMonitoring.Unlock()
		return
	}
	s.IsMonitoring = true
	s.MuIsMonitoring.Unlock()

	defer func() {
		s.MuIsMonitoring.Lock()
		s.IsMonitoring = false
		s.MuIsMonitoring.Unlock()
		s.Reset()
		time.Sleep(5 * time.Second)
		go s.Monitor()
	}()

	dialer := websocket.DefaultDialer
	conn, _, err := dialer.Dial("ws://"+s.Endpoint, nil)
	if err != nil {
		log.Println("WARN:", err)
		return
	}

	for {
		_, buf, err := conn.ReadMessage()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		s.MuIsOnline.Lock()
		s.IsOnline = true
		s.MuIsOnline.Unlock()
		log.Println(string(buf))
	}
}
