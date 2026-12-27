# Build, test and format commands for the Go code. Run them from the repository root.
#
#   make build             build ./signalbox with cgo off and the version set at link time
#   make test              go vet, then both test tiers: run this before a commit
#   make test-unit         the unit tests under the race detector
#   make test-integration  the integration tests as well, under the race detector
#   make test-nocgo        both tiers with cgo off, which is how the product is built
#   make vet               go vet, for the files of both tiers
#   make fmt-check         fail if gofmt would change a Go file
#   make gen               write web/src/types/api.ts from the Go types: run this after a change of one
#   make gen-check         fail if web/src/types/api.ts is not what make gen would write
#   make mod-check         fail if a module was altered, or go.mod or go.sum is not tidy
#   make adr-check         run the checks that docs/adr/README.md lists for the decision records
#   make ci                the steps of .github/workflows/ci.yml, except the job fresh-clone
#   make recorder          build bin/hookrecorder, a development aid that is not part of the product
#
# Only Go is needed, and a C compiler for the race detector. docs/testing.md describes the tiers.

.DEFAULT_GOAL := build

# The version that `make build` links into the binary. Set it on the command line, as in
# `make build VERSION=1.2.3`. A variable of this name in the environment is not read, so that
# an unrelated one cannot label a build.
VERSION := dev

# An empty VERSION would link a binary whose `version` command prints no version, and a space
# would split the value into separate arguments for the linker.
ifneq ($(words $(VERSION)),1)
$(error VERSION must be one word such as 1.2.3, not "$(VERSION)")
endif

# The build recipe reads the version from its environment and never from its own text, so that
# no character of the value reaches the shell as code. The recipe refuses a value with any
# character outside letters, digits, ".", "_", "+" and "-".
export SIGNALBOX_BUILD_VERSION := $(VERSION)

# The Go variable that the linker sets. The linker ignores a name that matches no variable, so
# a renamed module or package has to be renamed here as well.
VERSION_SYMBOL := github.com/vscarpenter/Signalbox/internal/buildinfo.Version

# What gofmt checks: the places that hold this module's Go code, by name. Never ".", because
# gofmt walks into every directory, including web/node_modules and the linked worktrees under
# .claude/worktrees, which the go command skips. tools/ and the Go files directly in web/
# join the list once they exist.
GOFMT_PATHS := cmd internal $(wildcard tools web/*.go)

.PHONY: build test test-unit test-integration test-nocgo vet fmt-check gen gen-check mod-check adr-check ci recorder

# cgo is off for every build, so that a build on any machine is the pure Go binary that
# cross-compiles. With cgo on, a native build can link against the system C library.
build:
	@case "$$SIGNALBOX_BUILD_VERSION" in \
		*[!A-Za-z0-9._+-]*) \
			echo 'build: VERSION may hold only letters, digits and the characters . _ + -' >&2; \
			exit 1 ;; \
	esac
	CGO_ENABLED=0 go build -ldflags "-X $(VERSION_SYMBOL)=$$SIGNALBOX_BUILD_VERSION" ./cmd/signalbox

test: vet test-unit test-integration

# The race detector needs cgo and a C compiler such as gcc. The product itself does not.
test-unit:
	go test -race ./...

# The tag adds the integration tests to the unit tests. It does not leave the unit tests out.
# -count=1 turns the test cache off. The cache does not notice that the git program changed, so
# after an update of git it would repeat a result that the old one gave.
test-integration:
	go test -race -count=1 -tags=integration ./...

# `make test` runs with cgo on, so it never tests the configuration that `make build` ships.
# This target does. It has the tag because the tests of the built binary are integration tests,
# and -count=1 for the same reason as test-integration.
test-nocgo:
	CGO_ENABLED=0 go test -count=1 -tags=integration ./...

# go vet skips the files that a build tag leaves out, so it runs once without the tag and once
# with it.
vet:
	go vet ./...
	go vet -tags=integration ./...

# gofmt -l exits 0 when it lists a file, so the list decides. Its exit status counts as well:
# it is 2 for a file that does not parse, and gofmt does not list such a file.
fmt-check:
	@unformatted=$$(gofmt -l $(GOFMT_PATHS)); gofmt_status=$$?; \
	if [ -n "$$unformatted" ]; then \
		printf '%s\n' "$$unformatted"; \
		echo 'fmt-check: gofmt would change the files listed above; run "gofmt -w" on them' >&2; \
		exit 1; \
	fi; \
	exit $$gofmt_status

# The TypeScript types of the wire contract come from the registry of internal/domain. Nobody
# edits the file by hand.
gen:
	go run ./internal/tools/gents -out web/src/types/api.ts

gen-check:
	go run ./internal/tools/gents -check web/src/types/api.ts

# Neither command may change go.mod or go.sum: -mod=readonly, and -diff instead of a rewrite.
mod-check:
	GOFLAGS=-mod=readonly go mod verify
	GOFLAGS=-mod=readonly go mod tidy -diff

# The checks are the sh blocks under the heading "Checks" of that file. They report a problem by
# printing a line, not by their exit status. Finding no check at all is a failure as well.
adr-check:
	@script=$$(awk '/^## /{checks = ($$0 == "## Checks")} /^```/{code = (checks && $$0 == "```sh"); next} code' \
		docs/adr/README.md); \
	if [ -z "$$script" ]; then echo 'adr-check: no checks found in docs/adr/README.md' >&2; exit 1; fi; \
	problems=$$(printf '%s\n' "$$script" | sh 2>&1); \
	if [ -n "$$problems" ]; then printf '%s\n' "$$problems" >&2; exit 1; fi

# Each step is a make of its own, so that the steps keep this order under make -j as well. The
# job fresh-clone is not here, because it needs a clean checkout.
ci:
	$(MAKE) fmt-check
	$(MAKE) mod-check
	$(MAKE) adr-check
	$(MAKE) vet
	$(MAKE) test
	$(MAKE) build
	$(MAKE) test-nocgo

# The comment at the top of tools/hookrecorder/main.go says how to use it.
recorder:
	CGO_ENABLED=0 go build -o bin/hookrecorder ./tools/hookrecorder
