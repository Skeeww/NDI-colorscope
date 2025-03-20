package services

import (
	"log"
	"sync"
	"time"

	"github.com/andreykaipov/goobs"
)

type ResolutionService struct {
	Client            *goobs.Client
	IsMonitoring      bool
	CurrentResolution []int
	TargetResolution  []int
	MuIsMonitoring    *sync.Mutex
}

func NewResolutionService(client *goobs.Client) *ResolutionService {
	srv := &ResolutionService{
		Client:            client,
		IsMonitoring:      false,
		CurrentResolution: []int{0, 0},
		TargetResolution:  []int{1920, 1080},
		MuIsMonitoring:    &sync.Mutex{},
	}

	go srv.Monitor()

	return srv
}

func (s *ResolutionService) GetName() string {
	return "RES"
}

func (s *ResolutionService) GetStatus() uint {
	if s.CurrentResolution[0] == s.TargetResolution[0] && s.CurrentResolution[1] == s.TargetResolution[1] {
		return StatusWorking
	}
	return StatusFailed
}

func (s *ResolutionService) Reset() {
	s.Client = nil
	s.CurrentResolution = []int{0, 0}
}

func (s *ResolutionService) Monitor() {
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
		s.CurrentResolution = []int{int(videoSettings.OutputWidth), int(videoSettings.OutputHeight)}
	}
}
