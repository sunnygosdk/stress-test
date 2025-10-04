.PHONY: stress

# URL Valor Default
URL ?= http://google.com

# REQUESTS Valor Default
REQUESTS ?= 1000

# CONCURRENCY Valor Default
CONCURRENCY ?= 10


stress:
	go run cmd/main.go --url=$(URL) --requests=$(REQUESTS) --concurrency=$(CONCURRENCY)