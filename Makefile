# Use a project-local Node.js when there is one.
ifneq ($(wildcard .tools/node/bin/node),)
export PATH := $(CURDIR)/.tools/node/bin:$(PATH)
endif

.PHONY: build web test dev run mock

build: web
	go build -o diffgrip .

web:
	cd web && npm ci && npm run check && npm run build

test:
	go vet ./...
	go test ./...

dev:
	./scripts/dev.sh

# Like dev, and opens the page. When dev already runs, it only opens the page.
run:
	./scripts/dev.sh --open

mock:
	cd web && npm run mock
