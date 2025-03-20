package services

import (
	"log"
	"sync"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

type InternetService struct {
	Endpoint       string
	IsMonitoring   bool
	IsOnline       bool
	Ping           int64
	MuIsMonitoring *sync.Mutex
	MuIsOnline     *sync.Mutex
	MuPing         *sync.Mutex
}

func NewInternetService(endpoint string) *InternetService {
	service := &InternetService{
		Endpoint:       endpoint,
		IsMonitoring:   false,
		IsOnline:       false,
		Ping:           0.0,
		MuIsMonitoring: &sync.Mutex{},
		MuIsOnline:     &sync.Mutex{},
		MuPing:         &sync.Mutex{},
	}

	go service.Monitor()

	return service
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

func (s *InternetService) Reset() {
	s.MuPing.Lock()
	s.Ping = 0.0
	s.MuPing.Unlock()

	s.MuIsOnline.Lock()
	s.IsOnline = false
	s.MuIsOnline.Unlock()
}

func (s *InternetService) Monitor() {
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

	conn, err := probing.NewPinger(s.Endpoint)
	conn.Count = 3
	if err != nil {
		log.Println("WARN:", err)
		return
	}

	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()

	for {
		err := conn.Run()
		if err != nil {
			log.Println("WARN:", err)
			return
		}
		stats := conn.Statistics()
		s.MuPing.Lock()
		s.Ping = stats.AvgRtt.Milliseconds()
		s.MuPing.Unlock()

		s.MuIsOnline.Lock()
		s.IsOnline = true
		s.MuIsOnline.Unlock()

		log.Println("ping for", s.Endpoint, "avg", s.Ping, "ms")
		<-tick.C
	}
}
