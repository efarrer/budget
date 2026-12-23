.PHONY: vet test check deploy logs

GO ?= /usr/local/go/bin/go
SERVICE ?= budget.service
SYSTEMCTL_USER := XDG_RUNTIME_DIR="/run/user/$$(id -u)" systemctl --user
JOURNALCTL_USER := XDG_RUNTIME_DIR="/run/user/$$(id -u)" journalctl --user

vet:
	$(GO) vet ./...

test:
	$(GO) test -count=1 ./...

check: vet test

deploy: check
	$(SYSTEMCTL_USER) restart $(SERVICE)
	$(SYSTEMCTL_USER) is-active $(SERVICE)
	$(JOURNALCTL_USER) -u $(SERVICE) -n 10 --no-pager

logs:
	$(JOURNALCTL_USER) -u $(SERVICE) -n $${LINES:-50} --no-pager
