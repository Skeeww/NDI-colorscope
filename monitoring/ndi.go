package main

import (
	"time"

	"enssat.tv/monitoring/libs/ndi"
)

func (g *Monitor) FetchNDISources() {
	for {
		sources, err := ndi.ListSources(1000)
		if err != nil {
			continue
		}

		g.ndiSources = sources
		time.Sleep(5 * time.Second)
	}
}
