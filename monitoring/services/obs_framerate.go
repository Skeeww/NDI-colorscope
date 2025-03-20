package services

import (
	"log"
	"sync"
	"time"

	"github.com/andreykaipov/goobs"
)

type FramerateService struct {
	Client           *goobs.Client
	IsMonitoring     bool
	CurrentFramerate int
	TargetFramerate  int
	MuIsMonitoring   *sync.Mutex
}

func NewFramerateService(client *goobs.Client) *FramerateService {
	srv := &FramerateService{
		Client:           client,
		IsMonitoring:     false,
		CurrentFramerate: 0,
		TargetFramerate:  30,
		MuIsMonitoring:   &sync.Mutex{},
	}

	go srv.Monitor()

	return srv
}

func (s *FramerateService) GetName() string {
	return "FPS"
}

func (s *FramerateService) GetStatus() uint {
	if s.CurrentFramerate == s.TargetFramerate {
		return StatusWorking
	} else if s.CurrentFramerate > s.TargetFramerate/2 {
		return StatusDegraded
	}
	return StatusFailed
}

func (s *FramerateService) Reset() {
	s.Client = nil
	s.CurrentFramerate = 0
}

func (s *FramerateService) Monitor() {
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
			s.Client, _ = goobs.New("127.0.0.1:4455")
		}
		videoSettings, err := s.Client.Config.GetVideoSettings()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		s.CurrentFramerate = int(videoSettings.FpsNumerator / videoSettings.FpsDenominator)
	}
}
