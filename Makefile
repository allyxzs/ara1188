.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1188-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1188 demo
grafico:
	./bin/ara1188 grafico assets/grafico.svg
serve:
	./bin/ara1188 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1188 grafico /tmp/ara1188-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1188-grafico-check.svg
	./bin/ara1188 demo > /dev/null
	./bin/ara1188 support exemplo/checkin.json > /dev/null
clean:
	rm -f bin/.ara1188-bin
