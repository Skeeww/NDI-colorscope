.PHONY: all build clean

all: build

build:
	@mkdir -p build
	go build -o build/Monitoring main.go obs.go ndi.go settings.go

clean:
	rm -rf build
