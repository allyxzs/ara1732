.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1732-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1732 demo
grafico:
	./bin/ara1732 grafico assets/grafico.svg
serve:
	./bin/ara1732 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1732 grafico /tmp/ara1732-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1732-grafico-check.svg
	./bin/ara1732 demo > /dev/null
	./bin/ara1732 plan exemplo/handball.json > /dev/null
clean:
	rm -f bin/.ara1732-bin
