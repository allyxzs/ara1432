.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1432-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1432 demo
grafico:
	./bin/ara1432 grafico assets/grafico.svg
serve:
	./bin/ara1432 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1432 grafico /tmp/ara1432-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1432-grafico-check.svg
	./bin/ara1432 demo > /dev/null
	./bin/ara1432 plan exemplo/missao.json > /dev/null
clean:
	rm -f bin/.ara1432-bin
