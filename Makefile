VERSION     ?= $(shell git describe --tags --dirty --always)
MODULE_PATH := $(shell grep '^module ' go.mod | cut -d' ' -f2)
LDFLAGS     = -ldflags "-X $(MODULE_PATH)/pkg/vars.Version=$(VERSION)"
TAGS		= ""

linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags $(TAGS) $(LDFLAGS) -o build/easykube-linux-amd64

windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags $(TAGS) $(LDFLAGS) -o build/easykube-windows-amd64.exe

clean:
	rm -rf build dist
	go clean

dist: linux windows osx_amd64 osx_arm64
	mkdir -p dist
	@command -v upx >/dev/null && upx -9 build/easykube-linux-amd64 || echo "UPX not installed, skipping compression"
	@command -v upx >/dev/null && upx -9 build/easykube-windows-amd64.exe || echo "UPX not installed, skipping compression"
	zip -jv dist/easykube-linux-amd64.zip build/easykube-linux-amd64
	zip -jv dist/easykube-windows-amd64.zip build/easykube-windows-amd64.exe

.PHONY:mock
mock:
	# core interfaces
	mockgen -typed --source pkg/core/interfaces.go --destination mock/m_interfaces.go

.PHONY:lint
lint:
	go vet ./...
	golangci-lint run

gomod2nix:
	nix run github:nix-community/gomod2nix -- generate

.PHONY:docs hugo
hugo:
	go run . schema -n documentation/markdown/content/js_reference/easykube.md --format md
	hugo -s documentation/markdown --cleanDestinationDir
	touch documentation/site/.nojekyll

docs: hugo
