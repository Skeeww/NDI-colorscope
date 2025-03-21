package services

import (
	"enssat.tv/monitoring/utils"
	"github.com/andreykaipov/goobs"
)

type ObsMultiService struct {
	Client         **goobs.Client
	ServicesName   []string
	ServicesStatus []uint
}

func NewObsMultiService(client **goobs.Client) *ObsMultiService {
	srv := &ObsMultiService{
		Client:         client,
		ServicesName:   []string{"OBS", "FPS", "RES", "BDW"},
		ServicesStatus: []uint{StatusUnknown, StatusUnknown, StatusUnknown, StatusUnknown},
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
			if streamStatus.OutputBytes >= 8000 {
				s.SetStatus("BDW", StatusWorking)
			} else if streamStatus.OutputBytes >= 5000 {
				s.SetStatus("BDW", StatusDegraded)
			} else {
				s.SetStatus("BDW", StatusFailed)
			}
		} else {
			s.SetStatus("BDW", StatusUnknown)
		}
	}
}
