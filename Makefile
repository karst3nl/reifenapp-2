# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 karst3nl and contributors

GO ?= go
BINARY ?= bin/reifenapp
NODE ?= node

.DEFAULT_GOAL := help
.PHONY: help test race vet check build screenshots

help:
	@printf '%s\n' \
		'make test         Go-Tests' \
		'make race         Go-Tests mit Race-Detector' \
		'make vet          go vet' \
		'make check        Vet, Dokumentationslinks und JavaScript-Syntax' \
		'make build        AMD64-Binary nach bin/reifenapp' \
		'make screenshots  Hinweise zu Screenshots mit fiktiven Daten'

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

check: vet
	bash scripts/check-docs.sh
	for file in web/js/*.js; do \
		$(NODE) --check "$$file"; \
	done

build:
	mkdir -p "$(dir $(BINARY))"
	CGO_ENABLED=1 $(GO) build -trimpath -o "$(BINARY)" .

screenshots:
	@if [ -f scripts/screenshots/README.md ]; then \
		printf 'Screenshot-Anleitung: %s\n' 'scripts/screenshots/README.md'; \
	else \
		printf '%s\n' \
			'Keine automatisierte Screenshot-Erzeugung vorhanden.' \
			'Screenshots unter docs/images/ mit fiktiven Daten manuell erstellen.' \
			'Regeln: AGENTS.md und CONTRIBUTING.md beachten.'; \
	fi
