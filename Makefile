.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1344-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1344 demo
grafico:
	./bin/ara1344 grafico assets/grafico.svg
serve:
	./bin/ara1344 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1344 grafico /tmp/ara1344-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1344-grafico-check.svg
	./bin/ara1344 demo > /dev/null
	./bin/ara1344 project exemplo/projeto.json > /dev/null
clean:
	rm -f bin/.ara1344-bin
