.PHONY: build test demo avaliar grafico serve assets check clean

build:
	go build -o bin/.ara768-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara768 demo

avaliar:
	./bin/ara768 avaliar exemplo/canario.json || test $$? -eq 2

grafico:
	./bin/ara768 grafico assets/grafico.svg

serve:
	./bin/ara768 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara768 grafico /tmp/ara768-grafico-check.svg
	diff assets/grafico.svg /tmp/ara768-grafico-check.svg
	./bin/ara768 demo > /dev/null

clean:
	rm -f bin/.ara768-bin
