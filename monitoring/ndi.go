package main

import (
	"time"

	"enssat.tv/monitoring/libs/ndi"
)

func (g *Monitor) FetchNDISources() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-g.ndiCtx.Done():
			return
		case <-ticker.C:
			sources, err := ndi.ListSources(1000)
			if err != nil {
				continue
			}

			g.ndiSources = sources
		}
	}
}
