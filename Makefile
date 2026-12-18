.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2004-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara2004 demo
grafico:
	./bin/ara2004 grafico assets/grafico.svg
serve:
	./bin/ara2004 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2004 grafico /tmp/ara2004-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2004-grafico-check.svg
	./bin/ara2004 demo > /dev/null
	./bin/ara2004 board exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara2004-bin
