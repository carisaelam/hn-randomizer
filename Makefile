.PHONY: build run deploy

build:
	go build -o /home/exedev/srv ./cmd/srv/

run: build
	/home/exedev/srv

deploy: build
	sudo systemctl restart srv
