package services

import (
	"log"
	"sync"
	"time"

	"github.com/andreykaipov/goobs"
)

type BandwidthService struct {
	Client           *goobs.Client
	IsMonitoring     bool
	CurrentBandwidth float32
	TargetBandwidth  float32
	MuIsMonitoring   *sync.Mutex
}

func NewBandwidthService(client *goobs.Client) *BandwidthService {
	srv := &BandwidthService{
		Client:           client,
		IsMonitoring:     false,
		CurrentBandwidth: 0.0,
		TargetBandwidth:  0.0,
		MuIsMonitoring:   &sync.Mutex{},
	}

	go srv.Monitor()

	return srv
}

func (s *BandwidthService) GetName() string {
	return "BDW"
}

func (s *BandwidthService) GetStatus() uint {
	if s.CurrentBandwidth > 0 && s.CurrentBandwidth >= s.TargetBandwidth {
		return StatusWorking
	} else if s.CurrentBandwidth < s.TargetBandwidth {
		return StatusDegraded
	}
	return StatusFailed
}

func (s *BandwidthService) Reset() {
	s.Client = nil
	s.CurrentBandwidth = 0.0
	s.TargetBandwidth = 0.0
}

func (s *BandwidthService) Monitor() {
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
		streamStatus, err := s.Client.Stream.GetStreamStatus()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		s.CurrentBandwidth = float32(streamStatus.OutputBytes)
	}
}
