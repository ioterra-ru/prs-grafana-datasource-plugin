PLUGIN_ID := prs-peresvet-datasource
DIST := dist

.PHONY: build frontend backend test

build: frontend backend

frontend:
	npm run build

backend:
	CGO_ENABLED=0 go build -o $(DIST)/gpx_$(PLUGIN_ID) ./pkg

test:
	go test ./pkg/peresvet ./pkg/plugin
	npm test
