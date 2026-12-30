# Use a project-local Node.js when there is one.
ifneq ($(wildcard .tools/node/bin/node),)
export PATH := $(CURDIR)/.tools/node/bin:$(PATH)
endif

.PHONY: build web test e2e dev run mock

build: web
	go build -o diffgrip .

web:
	cd web && npm ci && npm run check && npm run build

test:
	go vet ./...
	go test ./...

# Tests in a browser, with a binary of its own. On Linux, the browser can need
# more libraries: cd web && npx playwright install-deps chromium-headless-shell
e2e:
	cd web && npm install --no-audit --no-fund && npm run check && npm run build
	go build -o out/e2e/diffgrip .
	cd web && npx playwright install chromium-headless-shell && npm run e2e

dev:
	./scripts/dev.sh

# Like dev, and opens the page. When dev already runs, it only opens the page.
run:
	./scripts/dev.sh --open

mock:
	cd web && npm run mock
