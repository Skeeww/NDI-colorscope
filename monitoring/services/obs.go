package services

import (
	"time"

	"enssat.tv/monitoring/utils"
	"github.com/andreykaipov/goobs"
)

type ObsMultiService struct {
	Client           **goobs.Client
	ServicesName     []string
	ServicesStatus   []uint
	CurrentBandwidth float64

	outputBytes float64
	lastUpdate  time.Time
}

func NewObsMultiService(client **goobs.Client) *ObsMultiService {
	srv := &ObsMultiService{
		Client:         client,
		ServicesName:   []string{"OBS", "FPS", "RES", "BDW"},
		ServicesStatus: []uint{StatusUnknown, StatusUnknown, StatusUnknown, StatusUnknown},
		outputBytes:    0,
		lastUpdate:     time.Now(),
	}

	return srv
}

func (s *ObsMultiService) GetName() string {
	return "OBS"
}

func (s *ObsMultiService) GetStatus() ([]string, []uint) {
	return s.ServicesName, s.ServicesStatus
}

func (s *ObsMultiService) SetStatus(name string, status uint) {
	idx := utils.FindIndex[string](s.ServicesName, name)
	if idx == -1 || idx >= len(s.ServicesStatus) {
		return
	}
	s.ServicesStatus[idx] = status
}

func (s *ObsMultiService) SetAllStatus(status uint) {
	for idx := range s.ServicesStatus {
		s.ServicesStatus[idx] = status
	}
}

func (s *ObsMultiService) Monitor() {
	client := *(s.Client)
	if client == nil {
		s.SetAllStatus(StatusFailed)
		return
	}

	// OBS Status
	_, err := client.General.GetVersion()
	if err != nil {
		s.SetStatus("OBS", StatusFailed)
	} else {
		s.SetStatus("OBS", StatusWorking)
	}

	// FPS Status
	videoSettings, err := client.Config.GetVideoSettings()
	if err != nil {
		s.SetStatus("FPS", StatusFailed)
	} else {
		fps := videoSettings.FpsNumerator / videoSettings.FpsDenominator
		if fps == 30 {
			s.SetStatus("FPS", StatusWorking)
		} else if fps > 15 {
			s.SetStatus("FPS", StatusDegraded)
		} else {
			s.SetStatus("FPS", StatusFailed)
		}
	}

	// RES (Resolution) Status
	if err != nil {
		s.SetStatus("RES", StatusFailed)
	} else {
		if videoSettings.OutputWidth == 1920 && videoSettings.OutputHeight == 1080 {
			s.SetStatus("RES", StatusWorking)
		} else {
			s.SetStatus("RES", StatusFailed)
		}
	}

	// BDW (Bandwidth) Status
	streamStatus, err := client.Stream.GetStreamStatus()
	if err != nil {
		s.SetStatus("BDW", StatusFailed)
	} else {
		if streamStatus.OutputActive {
			// Compute bytes rate (bytes/s)
			deltaTime := time.Since(s.lastUpdate)
			deltaBandwidth := streamStatus.OutputBytes - s.outputBytes
			s.CurrentBandwidth = (deltaBandwidth / deltaTime.Seconds()) * 8 / 1000 // to kbps
			s.outputBytes = streamStatus.OutputBytes

			if s.CurrentBandwidth >= 8000 {
				s.SetStatus("BDW", StatusWorking)
			} else if s.CurrentBandwidth >= 5000 {
				s.SetStatus("BDW", StatusDegraded)
			} else {
				s.SetStatus("BDW", StatusFailed)
			}
		} else {
			s.CurrentBandwidth = 0
			s.SetStatus("BDW", StatusUnknown)
		}
	}

	s.lastUpdate = time.Now()
}
