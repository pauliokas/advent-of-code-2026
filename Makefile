.PHONY: test
test:
	go test ./...

.PHONY: bench
bench:
	go test -run='^$$' -bench=. -benchtime=2s -cpu=1 ./...
