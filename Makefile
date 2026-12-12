# govips development tasks.
# libvips must be discoverable via pkg-config. See Dockerfile and
# scripts/install-libvips.sh for a pinned 8.19 build that does not replace
# the distro library.

GO ?= go
export GOTOOLCHAIN ?= local
CGO_CFLAGS_ALLOW ?= -I.*

.PHONY: all deps build test test-race test-integration test-coverage benchmark lint generate verify clean

all: deps build test

deps:
	$(GO) mod download
	$(GO) mod verify

build:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) build ./...

test:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) test -count=1 ./...

test-race:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) test -race -count=1 ./...

# The suite needs libvips, so the ordinary tests are the integration tests.
# This target only raises the timeout for a full serial run.
test-integration:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) test -count=1 -timeout 30m ./...

test-coverage:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) test -count=1 -coverprofile=coverage.out -covermode=atomic ./...
	$(GO) tool cover -func=coverage.out | tail -n 1
	@python3 scripts/cover_split.py coverage.out

benchmark:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) test -run='^$$' -bench='BenchmarkModern' -benchmem -count=5 -benchtime=200ms ./vips

lint:
	$(GO) vet ./...
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

# Regenerates vips/generated.{go,c,h} from the libvips that pkg-config finds.
# Do this only with the libvips version documented in docs/modernization.
# An older libvips drops operations the checked-in bindings still contain.
generate:
	CGO_CFLAGS_ALLOW='$(CGO_CFLAGS_ALLOW)' $(GO) generate ./vips

verify: deps lint build test

clean:
	$(GO) clean
	rm -f coverage.out profile.cov
