package utils

import (
	"image"
	"sync"
)

type TwoBankRGBAImage struct {
	BankA          *image.RGBA
	BankB          *image.RGBA
	BankAMutex     *sync.Mutex
	BankAGenerated bool
	BankBGenerated bool
}

func NewTwoBankRGBAImage(width int, height int) *TwoBankRGBAImage {
	return &TwoBankRGBAImage{
		BankA:          image.NewRGBA(image.Rect(0, 0, height, width)),
		BankB:          image.NewRGBA(image.Rect(0, 0, height, width)),
		BankAMutex:     &sync.Mutex{},
		BankAGenerated: false,
		BankBGenerated: false,
	}
}

func (bank *TwoBankRGBAImage) SetImage(buf *image.RGBA) {
	if bank.BankAMutex.TryLock() {
		defer bank.BankAMutex.Unlock()
		bank.BankA = buf
		if !bank.BankAGenerated {
			bank.BankAGenerated = true
		}
	} else {
		bank.BankB = buf
		if !bank.BankBGenerated {
			bank.BankBGenerated = true
		}
	}
}

func (bank *TwoBankRGBAImage) GetImage() *image.RGBA {
	if bank.BankAMutex.TryLock() {
		defer bank.BankAMutex.Unlock()
		if bank.BankAGenerated {
			return bank.BankA
		}
	}
	if bank.BankBGenerated {
		return bank.BankB
	}
	return nil
}
