MODULE=github.com/sean9999/pembag
SEMVER := $$(git tag --sort=-version:refname | head -n 1)
BRANCH := $$(git branch --show-current)
REF := $$(git describe --dirty --tags --always)

info:
	@printf "REPO:\t%s\nSEMVER:\t%s\nBRANCH:\t%s\nREF:\t%s\n" $(MODULE) $(SEMVER) $(BRANCH) $(REF)

bin:
	mkdir -p bin

binaries: folders bin/pembag bin/hello

folders: bin
	mkdir bin/darwin-arm64
	mkdir bin/darwin-amd64
	mkdir bin/linux-arm64
	mkdir bin/linux-amd64

bin/pembag:
	GOOS=darwin GOARCH=arm64 go build -o bin/darwin-arm64/pembag -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/pembag;
	GOOS=darwin GOARCH=amd64 go build -o bin/darwin-amd64/pembag -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/pembag;
	GOOS=linux GOARCH=arm64 go build -o bin/linux-arm64/pembag -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/pembag;
	GOOS=linux GOARCH=amd64 go build -o bin/linux-amd64/pembag -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/pembag;

bin/hello:
	GOOS=darwin GOARCH=arm64 go build -o bin/darwin-arm64/hello -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/hello;
	GOOS=darwin GOARCH=amd64 go build -o bin/darwin-amd64/hello -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/hello;
	GOOS=linux GOARCH=arm64 go build -o bin/linux-arm64/hello -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/hello;
	GOOS=linux GOARCH=amd64 go build -o bin/linux-amd64/hello -ldflags="-X 'main.Version=$(REF)' -X 'main.Branch=$(BRANCH)'" ./cmd/hello;

tidy:
	go mod tidy

install:
	go install ./cmd/pembag
	go install ./cmd/hello

clean:
	go clean
	rm -rf bin/*

upgrade:
	go get -u
	go mod tidy

pkgsite:
	@if [ -z "$$(go tool -n golang.org/x/pkgsite/cmd/pkgsite)" ]; then go get -tool golang.org/x/pkgsite/cmd/pkgsite@latest; fi

docs: pkgsite
	go tool golang.org/x/pkgsite/cmd/pkgsite -open .

publish:
	GOPROXY=https://proxy.golang.org,direct go list -m ${MODULE}@${SEMVER}

test:
	go test -coverprofile=coverage.out ./...

coverage:
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated:"
	@echo "  - Text summary: go tool cover -func=coverage.out"
	@echo "  - HTML report: open coverage.html"
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	echo "Total coverage: $$COVERAGE%"; \
	if [ "$$(echo "$$COVERAGE < 90" | bc -l)" -eq 1 ]; then \
		echo "❌ Coverage below 90% threshold"; \
		exit 1; \
	else \
		echo "✅ Coverage meets 90% threshold"; \
	fi
