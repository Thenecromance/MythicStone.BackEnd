GOCMD = go
GOBUILD = $(GOCMD) build

DEVTAGS = -tags gin,fx,dev

BUILDTAGS = -tags gin,fx


all: dev
dev:server

init:
	$(GOCMD) run $(DEVTAGS) ./app/. init

server:
	 GODEBUG=httpdebug=1 $(GOCMD) run $(DEVTAGS) ./app/. server

build:
	$(GOBUILD)  $(BUILDTAGS)  -o ./bin/server ./app/.

service:
	$(GOCMD) run $(DEVTAGS) ./app/. create service --name="$(name)"

git:
	git add .
	git status
