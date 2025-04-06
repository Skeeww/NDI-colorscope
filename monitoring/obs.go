package main

import (
	"log"
	"time"

	"github.com/andreykaipov/goobs"
)

func (g *Monitor) CreateObsClient() {
	defer func() {
		*g.obsClientP = nil
		g.obsService.Monitor()
		time.Sleep(5 * time.Second)
		go g.CreateObsClient()
	}()

	client, err := goobs.New(g.settings.ObsEndpoint)
	if err != nil {
		log.Println("WARN:", err)
		return
	}
	*g.obsClientP = client
	defer func() {
		if err := client.Disconnect(); err != nil {
			log.Println("WARN:", err)
		}
	}()

	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-g.obsCtx.Done():
			return
		case <-tick.C:
			_, err := client.General.GetVersion()
			if err != nil {
				log.Println("WARN:", err)
				return
			}
			g.obsService.Monitor()
		}
	}
}
