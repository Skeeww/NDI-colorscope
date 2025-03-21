package services

const (
	StatusWorking = iota
	StatusDegraded
	StatusFailed
	StatusUnknown
)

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
