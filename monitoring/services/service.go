package services

import "time"

const (
	StatusWorking = iota
	StatusDegraded
	StatusFailed
	StatusUnknown
)

type ServiceOptions struct {
	// If true, the service self monitor itself by calling Monitor()
	SelfLaunch bool
	// Used only if SelfLaunch enabled, tell the rate at which Monitor() should be called
	RefreshRate time.Duration
}

type Servicer interface {
	GetName() string
	Monitor()
}

type SingleServicer interface {
	Servicer
	GetStatus() uint
}

type MultiServicer interface {
	Servicer
	GetStatus() ([]string, []uint)
}
