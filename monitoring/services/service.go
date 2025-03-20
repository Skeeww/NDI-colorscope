package services

const (
	StatusWorking = iota
	StatusDegraded
	StatusFailed
	StatusUnknown
)

type Servicer interface {
	GetStatus() uint
	GetName() string
}
