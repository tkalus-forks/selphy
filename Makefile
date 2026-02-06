.PHONY: fmt vet test lint cover coverfile

fmt:
	gofmt -w $(shell go list -f '{{.Dir}}' ./...)

vet:
	go vet ./...

test: lint
	go test ./...

lint:
	golangci-lint run

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

coverfile:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out | awk ' \
		$$1 == "total:" { next } \
		{ \
			file = $$1; sub(/:.*/, "", file); \
			pct = $$NF; sub(/%/, "", pct); \
			sum[file] += pct; count[file]++; \
		} \
		END { for (f in sum) printf "%s %.1f%%\n", f, sum[f]/count[f] }' | sort
