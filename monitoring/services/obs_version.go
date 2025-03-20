package services

import (
	"log"
	"sync"
	"time"

	"github.com/andreykaipov/goobs"
)

type ObsService struct {
	Client         *goobs.Client
	IsMonitoring   bool
	IsOnline       bool
	MuIsMonitoring *sync.Mutex
}

func NewObsService(client *goobs.Client) *ObsService {
	srv := &ObsService{
		Client:         client,
		IsMonitoring:   false,
		IsOnline:       false,
		MuIsMonitoring: &sync.Mutex{},
	}

	go srv.Monitor()

	return srv
}

func (s *ObsService) GetName() string {
	return "OBS"
}

func (s *ObsService) GetStatus() uint {
	if s.IsOnline {
		return StatusWorking
	}
	return StatusFailed
}

func (s *ObsService) Reset() {
	s.Client = nil
	s.IsOnline = false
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
		s.Reset()
		s.MuIsMonitoring.Lock()
		s.IsMonitoring = false
		s.MuIsMonitoring.Unlock()
		time.Sleep(5 * time.Second)
		go s.Monitor()
	}()

	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()

	for <-tick.C; true; {
		if s.Client == nil {
			log.Println("WARN: obs websocket is not connected")
			s.Client, _ = goobs.New("127.0.0.1:4455")
		}
		_, err := s.Client.General.GetVersion()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		s.IsOnline = true
	}
}
