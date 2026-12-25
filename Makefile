# CelikPanel build. Uses the vendored toolchains in .bin/ when present,
# otherwise falls back to whatever go/node are on PATH.
# CelikPanel derlemesi. Varsa .bin/ altındaki gömülü araç zincirlerini,
# yoksa PATH'teki go/node'u kullanır.

GO      ?= $(shell [ -x .bin/go/bin/go ] && echo $(PWD)/.bin/go/bin/go || echo go)
NPM     ?= $(shell [ -x .bin/node/bin/npm ] && echo $(PWD)/.bin/node/bin/npm || echo npm)
NODEDIR := $(PWD)/.bin/node/bin
override REQUIRED_GO_VERSION := go1.26.5
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse HEAD 2>/dev/null || echo unknown)
TREE    ?= $(shell git rev-parse 'HEAD^{tree}' 2>/dev/null || echo unknown)
SOURCE_DATE_EPOCH ?= $(shell git log -1 --format=%ct 2>/dev/null || echo 0)
# One version, in both binaries. The UI reads it back over the API instead of
# carrying a hand-typed literal.
# Tek sürüm, iki binary'de de. Arayüz onu elle yazılmış bir metin taşımak
# yerine API üzerinden geri okur.
LDFLAGS := -s -w -X main.buildVersion=$(VERSION) -X main.buildCommit=$(COMMIT)
DIST    := celikpanel-$(VERSION)
# The database tool a release carries (docs/DBMANAGER-JOIN-DESIGN.md E.3,
# E.4): the pin and the tool's public key are committed; the release files
# are read from DBM_FILES, or from the cache keyed by the pinned archive
# checksum that make dbmanager-fetch-gh fills from CelikPanel's own copy with
# your own gh sign-in (gh auth login). make dbmanager-fetch does the same from
# the plain address, which answers only while the repository is public.
# Nothing is trusted because of where it came from: deploy/dbmanager/carry
# places only what internal/dbmanagerrelease verified.
DBM_CACHE      ?= $(HOME)/.cache/celikpanel-dbmanager
DBM_FILES      ?=
DBM_FETCH_BASE ?= https://github.com/alicelik77/celikpanel/releases/download
# Set only by make dist, after the carry step placed the verified files.
DBM_BUILD_TAGS :=

.PHONY: all build check-go test vet operator-pin-check dbmanager-fetch dbmanager-fetch-gh dbmanager-carry dbmanager-check-built dbmanager-clean dns-owner-tools panel agent agent-native-contract schema17-bridge firewall-restore firewall-runtime mail-renewal mail-renewal-runtime recovery recovery-agent-checker recovery-panel-checker recovery-runtime distro-matrix freebsd-cross web release-recovery-contract clean dist dist-assemble dist-sign

all: build

build: panel agent-native-contract schema17-bridge recovery-runtime firewall-runtime mail-renewal-runtime dns-owner-tools web ## Build binaries and frontend

check-go: ## Require the exact reviewed Go compiler without auto-download
	@actual="$$(env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" env GOVERSION 2>/dev/null)" || { \
		echo "Go $(REQUIRED_GO_VERSION) is required; unable to inspect $(GO)" >&2; \
		exit 1; \
	}; \
	test "$$actual" = "$(REQUIRED_GO_VERSION)" || { \
		echo "Go $(REQUIRED_GO_VERSION) is required; found $$actual at $(GO)" >&2; \
		exit 1; \
	}

test: check-go ## Run the Go test suite with the exact reviewed compiler
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" test ./...

vet: check-go ## Run Go static analysis with the exact reviewed compiler
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" vet ./...

panel: check-go ## Build the panel binary
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build $(DBM_BUILD_TAGS) -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/panel ./cmd/panel

agent: check-go ## Build the agent binary
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build $(DBM_BUILD_TAGS) -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/agent ./cmd/agent

agent-native-contract: agent mail-renewal-runtime ## Bind this reviewed Agent to its native mail compatibility declaration
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/agent-native-contract --agent bin/agent --commit "$(COMMIT)" --output bin/agent-native-contract.json --mail-runtime bin/mail-renewal-runtime

schema17-bridge: check-go ## Build the audited legacy schema transition helper
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -o bin/schema17-bridge ./deploy/schema17bridge

firewall-restore: check-go ## Build the independent native firewall consumer
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -ldflags "-s -w" -o bin/firewall-restore ./cmd/firewall-restore

firewall-runtime: firewall-restore ## Assemble the versioned independent firewall artifact
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/firewall/bundle --binary bin/firewall-restore --output bin/firewall-runtime

mail-renewal: check-go ## Build the independent one-shot mail renewal consumer
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -tags celikpanel_mail_renewal -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/mail-renewal ./cmd/agent

mail-renewal-runtime: mail-renewal ## Assemble offline native renewal files; no enrollment
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/mail-renewal/bundle --binary bin/mail-renewal --output bin/mail-renewal-runtime

dns-owner-tools: check-go ## Build optional owner tools; no installation or enrollment
	mkdir -p bin/dns-owner-tools
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -ldflags "-s -w" -o bin/dns-owner-tools/dns-peer-enroll ./cmd/dns-peer-enroll
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -ldflags "-s -w" -o bin/dns-owner-tools/bind-peer-inspect ./cmd/bind-peer-inspect
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -ldflags "-s -w" -o bin/dns-owner-tools/pdns-peer-inspect ./cmd/pdns-peer-inspect
	cp cmd/dns-peer-enroll/README.md bin/dns-owner-tools/README.md

recovery: check-go ## Build the independent owner recovery CLI
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/recovery ./cmd/recovery

recovery-agent-checker: check-go ## Build only the shared Agent ledger/lock checker sources
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -o bin/agent-checker $$(cat deploy/recovery/agent-checker.sources)

recovery-panel-checker: check-go ## Build only the shared panel database checker sources
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" build -trimpath -buildvcs=false -o bin/panel-checker $$(cat deploy/recovery/panel-checker.sources)

recovery-runtime: recovery recovery-agent-checker recovery-panel-checker schema17-bridge ## Assemble the offline versioned recovery kit
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/recovery/bundle --source-root . --binary-root bin --output bin/recovery-runtime

distro-matrix: check-go ## Regenerate the distro support matrix with the exact reviewed compiler
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./tools/gen-distro-matrix

freebsd-cross: check-go ## Prove the documented FreeBSD targets with the exact reviewed compiler
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 "$(GO)" build ./cmd/panel ./cmd/agent
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 GOOS=freebsd GOARCH=arm64 "$(GO)" build ./cmd/panel

web: ## Build the frontend (web/dist)
	cd web && PATH="$(NODEDIR):$$PATH" $(NPM) ci --no-audit --no-fund
	cd web && PATH="$(NODEDIR):$$PATH" $(NPM) run build

operator-pin-check: check-go ## Refuse a release whose panel would carry no usable operator licence key
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/operator-pin-check

dbmanager-fetch: check-go ## Download the pinned database tool release into DBM_CACHE and verify it
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/dbmanager/carry fetch -cache "$(DBM_CACHE)" -base "$(DBM_FETCH_BASE)"

# The download is moved into the cache whole; dbmanager-fetch then finds it
# there and verifies it against the pin and the key.
dbmanager-fetch-gh: check-go ## The same with your own gh sign-in: works also while the repository is private
	@set -eu; \
	sum="$$(sed -n 's/^archive_sha256=//p' deploy/dbmanager/PIN)"; \
	test -n "$$sum"; \
	if [ ! -e "$(DBM_CACHE)/$$sum" ]; then \
		mkdir -p "$(DBM_CACHE)"; \
		work="$$(mktemp -d "$(DBM_CACHE)/.gh-XXXXXX")"; \
		trap 'rm -rf "$$work"' EXIT; \
		bash deploy/dbmanager/download.sh "$$work/files"; \
		mv "$$work/files" "$(DBM_CACHE)/$$sum"; \
	fi
	$(MAKE) dbmanager-fetch

dbmanager-carry: check-go ## Verify the pinned database tool release and place it for a carrying build
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/dbmanager/carry place -files "$(DBM_FILES)" -cache "$(DBM_CACHE)"

dbmanager-check-built: check-go ## Prove bin/panel and bin/agent carry the placed release
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/dbmanager/carry check-built

dbmanager-clean: check-go ## Remove what the carry step generated in the source tree
	env -i HOME="$$HOME" PATH="$$PATH" LC_ALL=C GOTOOLCHAIN=local GOENV=off GOWORK=off CGO_ENABLED=0 "$(GO)" run ./deploy/dbmanager/carry clean

release-recovery-contract: ## Exercise persistent release recovery and crash boundaries
	sudo bash deploy/test-release-transaction-guard.sh
	sudo bash deploy/test-release-unit-transition.sh
	sudo bash deploy/test-release-recovery-contract.sh

dist: ## Assemble an offline initial-install tarball with verified provenance
	@printf '%s\n' "$(COMMIT)" | grep -Eq '^[0-9a-f]{40,64}$$'
	@printf '%s\n' "$(TREE)" | grep -Eq '^[0-9a-f]{40,64}$$'
	# A release's panel must carry the pinned operator licence key; refuse
	# before anything is built while it is empty or not usable (D-047,
	# amendment of 15 December 2026).
	# Sürümün paneli sabitlenmiş operatör lisansı anahtarını taşımalı; boşken
	# hiçbir şey derlenmeden reddedilir.
	$(MAKE) operator-pin-check
	# The release carries the pinned database tool: verify and place it first
	# (this stops with one sentence when its files are not there), then build
	# with the carrying tag and prove the panel and the Agent took it.
	# Sürüm sabitlenmiş veritabanı aracını taşır: önce doğrulanır ve yerleşir.
	$(MAKE) dbmanager-carry
	$(MAKE) build DBM_BUILD_TAGS=-tags=celikpanel_dbmanager_carried
	$(MAKE) dbmanager-check-built
	$(MAKE) dist-assemble DIST_ASSEMBLE_CALLER=dist

# The packaging half of dist: the staged tree, its manifest and the archive,
# from what bin/ and web/dist hold. It refuses to run unless its caller is
# named, so it never quietly packages an unverified program: make dist names
# itself after the carry step verified and placed the database tool and the
# build proved it took it; deploy/test-dns-owner-tools-package.sh names itself
# (inert-test) and gets a test fixture that is said not to be verified.
# dist'in paketleme yarısı: bin/ ve web/dist içeriğinden hazırlanan ağaç,
# bildirim ve arşiv. Çağıranı adlandırılmadan çalışmaz; doğrulanmamış bir
# programı sessizce paketlemez: make dist, veritabanı aracı doğrulanıp
# yerleştikten sonra kendini adlandırır; deploy/test-dns-owner-tools-package.sh
# kendini (inert-test) adlandırır ve doğrulanmamış bir deneme arşivi alır.
dist-assemble: ## Package bin/ and web/dist; only make dist (or the inert archive test) calls it
	@case "$$DIST_ASSEMBLE_CALLER" in \
		dist) ;; \
		inert-test) echo 'Test fixture: this archive was not verified and is not a release.' ;; \
		*) echo 'Run make dist: it verifies the database tool before it packages the release.' >&2; exit 1 ;; \
	esac
	@printf '%s\n' "$(COMMIT)" | grep -Eq '^[0-9a-f]{40,64}$$'
	@printf '%s\n' "$(TREE)" | grep -Eq '^[0-9a-f]{40,64}$$'
	# Mirror the operational release layout so initial installation has all
	# reviewed helpers. Privileged updates still enter through bootstrap-update.sh,
	# which publishes and verifies an immutable release before changing /opt.
	# İlk kurulum için incelenmiş yardımcıların tamamını taşı. Yetkili güncellemeler
	# yine değişmez sürümü yayımlayıp doğrulayan bootstrap-update.sh yolunu kullanır.
	rm -rf dist/$(DIST)
	mkdir -p dist/$(DIST)/bin dist/$(DIST)/web/dist dist/$(DIST)/deploy dist/$(DIST)/libexec
	cp bin/panel bin/agent bin/agent-native-contract.json bin/schema17-bridge dist/$(DIST)/bin/
	cp bin/celikdbmanager dist/$(DIST)/bin/celikdbmanager
	mkdir -p dist/$(DIST)/third-party/celikdbmanager
	cp bin/dbmanager-third-party/LICENSE bin/dbmanager-third-party/RELEASE bin/dbmanager-third-party/SOURCE bin/dbmanager-third-party/THIRD-PARTY-NOTICES dist/$(DIST)/third-party/celikdbmanager/
	cp -r web/dist/. dist/$(DIST)/web/dist/
	cp -r deploy/. dist/$(DIST)/deploy/
	cp -r bin/recovery-runtime dist/$(DIST)/recovery-runtime
	cp -r bin/firewall-runtime dist/$(DIST)/firewall-runtime
	cp -r bin/mail-renewal-runtime dist/$(DIST)/mail-renewal-runtime
	cp -r bin/dns-owner-tools dist/$(DIST)/dns-owner-tools
	cp bin/firewall-runtime/celikpanel-firewall-restore.service dist/$(DIST)/deploy/systemd/celikpanel-firewall-restore.service
	cp install.sh bootstrap-update.sh bootstrap-prebuilt-update.sh update.sh rollback.sh Makefile README.md SECURITY.md NOTICE dist/$(DIST)/
	cp download-portal/get.sh dist/$(DIST)/libexec/get.sh
	echo 1 > dist/$(DIST)/release.version
	echo $(COMMIT) > dist/$(DIST)/release.commit
	echo $(TREE) > dist/$(DIST)/release.tree
	# The customer archive carries only run-time material. Development and test
	# material (deploy/e2e, deploy/test-*, *_test.go, *_test.sh, test_*.py,
	# *.test.mjs, __pycache__, evidence directories) is never read by an
	# installed server; prune it from the complete staged tree before the
	# manifest (whose content guard refuses it) and the archive.
	bash deploy/prune-release-harness.sh dist/$(DIST)
	find dist/$(DIST) -type d -exec chmod 0755 {} +
	find dist/$(DIST) -type f -exec chmod 0644 {} +
	chmod 0755 dist/$(DIST)/bin/panel dist/$(DIST)/bin/agent dist/$(DIST)/bin/schema17-bridge
	chmod 0755 dist/$(DIST)/bin/celikdbmanager
	chmod 0755 dist/$(DIST)/install.sh dist/$(DIST)/bootstrap-update.sh dist/$(DIST)/bootstrap-prebuilt-update.sh
	chmod 0755 dist/$(DIST)/update.sh dist/$(DIST)/rollback.sh
	chmod 0755 dist/$(DIST)/libexec/get.sh
	chmod 0755 dist/$(DIST)/firewall-runtime/restore
	chmod 0755 dist/$(DIST)/dns-owner-tools/dns-peer-enroll dist/$(DIST)/dns-owner-tools/bind-peer-inspect dist/$(DIST)/dns-owner-tools/pdns-peer-inspect
	chmod 0755 dist/$(DIST)/mail-renewal-runtime/renew dist/$(DIST)/mail-renewal-runtime/celikpanel-mail-host-cert
	chmod 0755 dist/$(DIST)/deploy/write-release-manifest.sh
	chmod 0755 dist/$(DIST)/recovery-runtime/bin/recovery dist/$(DIST)/recovery-runtime/bin/agent-checker dist/$(DIST)/recovery-runtime/bin/panel-checker dist/$(DIST)/recovery-runtime/bin/schema17-bridge
	chmod 0755 dist/$(DIST)/recovery-runtime/update.sh dist/$(DIST)/recovery-runtime/rollback.sh dist/$(DIST)/recovery-runtime/deploy/recovery/runtime-entry.sh
	chmod 0755 dist/$(DIST)/deploy/release-recovery-runner.sh
	chmod 0644 dist/$(DIST)/deploy/release-recovery-foundation.sh
	chmod 0644 dist/$(DIST)/deploy/release-recovery.protocol
	chmod 0644 dist/$(DIST)/deploy/systemd/celikpanel-release-recovery.service
	chmod 0644 dist/$(DIST)/deploy/systemd/celikpanel-release-recovery.timer
	bash dist/$(DIST)/deploy/write-release-manifest.sh dist/$(DIST)
	# Normalize archive modes as well as time/order/ownership. Plain cp applies
	# the caller's umask, so the same source must not package differently on
	# hosts using 022 and 077.
	tar --sort=name --mtime="@$(SOURCE_DATE_EPOCH)" --owner=0 --group=0 --numeric-owner --mode='u=rwX,go=rX' --format=gnu -cf dist/$(DIST).tar -C dist $(DIST)
	gzip -n -f dist/$(DIST).tar
	rm -rf dist/$(DIST)
	cd dist && sha256sum "$(DIST).tar.gz" > "$(DIST).tar.gz.sha256"
	@echo "→ dist/$(DIST).tar.gz"
	@echo "→ dist/$(DIST).tar.gz.sha256"

dist-sign: dist ## Create an optional detached signature with an operator-owned key
	@test -n "$(SIGNING_KEY)" || { echo "SIGNING_KEY is required (GPG key ID or fingerprint)" >&2; exit 1; }
	@command -v gpg >/dev/null || { echo "gpg is required for dist-sign" >&2; exit 1; }
	gpg --batch --yes --armor --local-user "$(SIGNING_KEY)" --detach-sign \
		--output "dist/$(DIST).tar.gz.asc" "dist/$(DIST).tar.gz"
	@echo "→ dist/$(DIST).tar.gz.asc"

clean: ## Remove build outputs
	rm -rf bin web/dist dist cmd/panel/dbmanagerscreens internal/dbmanagerpin/carried_values.go
