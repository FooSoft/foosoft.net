.PHONY: serve clean build rebuild

all: build

serve:
	go run . -watch .

clean:
	rm -rf cache
	rm -rf build

build:
	go run . .

rebuild: clean build
