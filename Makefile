.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1040-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1040 demo

grafico:
	./bin/ara1040 grafico assets/grafico.svg

serve:
	./bin/ara1040 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1040 grafico /tmp/ara1040-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1040-grafico-check.svg
	./bin/ara1040 demo > /dev/null
	./bin/ara1040 monitor exemplo/parque-exemplo.json > /dev/null
	./bin/ara1040 --version

clean:
	rm -f bin/.ara1040-bin
