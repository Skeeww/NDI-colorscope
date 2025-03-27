package services

import (
	"log"
	"runtime"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type InternetService struct {
	Pinger       *probing.Pinger
	IsMonitoring bool
	IsOnline     bool
	Ping         int64
}

func NewInternetService(endpoint string, opts *ServiceOptions) *InternetService {
	conn, err := probing.NewPinger(endpoint)
	if runtime.GOOS == "windows" {
		conn.SetPrivileged(true)
	}
	conn.Count = 3
	if err != nil {
		log.Println("WARN:", err)
		return nil
	}

	srv := &InternetService{
		Pinger:       conn,
		IsMonitoring: false,
		IsOnline:     false,
		Ping:         0,
	}

	if opts != nil && opts.SelfLaunch {
		ticker := time.NewTicker(opts.RefreshRate)

		go func() {
			defer ticker.Stop()

			for {
				srv.Monitor()
				<-ticker.C
			}
		}()
	}

	return srv
}

func (s *InternetService) GetName() string {
	return "NET"
}

func (s *InternetService) GetStatus() uint {
	if s.IsOnline && s.Ping <= 20 {
		return StatusWorking
	} else if s.IsOnline {
		return StatusDegraded
	}
	return StatusFailed
}

func (s *InternetService) Monitor() {
	if err := s.Pinger.Run(); err != nil {
		log.Println("WARN:", err)
		s.IsOnline = false
		s.Ping = 0
		return
	}
	stats := s.Pinger.Statistics()
	s.Ping = stats.AvgRtt.Milliseconds()
	s.IsOnline = true

	log.Println("ping avg", s.Ping, "ms")
}
