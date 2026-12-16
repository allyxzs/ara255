.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara255-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara255 demo

grafico:
	./bin/ara255 grafico assets/grafico.svg

serve:
	./bin/ara255 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara255 grafico /tmp/ara255-grafico-check.svg
	diff assets/grafico.svg /tmp/ara255-grafico-check.svg
	./bin/ara255 demo > /dev/null
	./bin/ara255 planejar exemplo/presente.json > /dev/null

clean:
	rm -f bin/.ara255-bin
