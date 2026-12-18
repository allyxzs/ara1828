.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1828-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1828 demo
grafico:
	./bin/ara1828 grafico assets/grafico.svg
serve:
	./bin/ara1828 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1828 grafico /tmp/ara1828-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1828-grafico-check.svg
	./bin/ara1828 demo > /dev/null
	./bin/ara1828 plan exemplo/beach.json > /dev/null
clean:
	rm -f bin/.ara1828-bin
