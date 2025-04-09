package utils

import (
	_ "embed"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed shaders/yuvtorgb.kage
	yuvToRgbByte   []byte
	YuvToRgbShader *ebiten.Shader
)

func CompileShaders() {
	log.Println("Compiling shader \"yuvtorgb.kage\"...")
	start := time.Now()
	shader, err := ebiten.NewShader(yuvToRgbByte)
	if err != nil {
		log.Println("Error while rendering \"yuvtorgb.kage\":", err)
		return
	}
	YuvToRgbShader = shader
	log.Printf("Compiled shader \"%s\" (in %d ms)\n", "yuvtorgb.kage", time.Since(start).Milliseconds())
}
