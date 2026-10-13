VERSION     ?= 1.1.0
IMAGE       ?= free5gc-mcp
NS          ?= free5gc-mcp
FREE5GC_DIR ?= ../free5gc

.PHONY: build test lint image minikube-load auth-secret deploy-minikube undeploy-minikube e2e-images e2e

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/free5gc-mcp ./cmd/free5gc-mcp

test:
	go test -race ./...

lint:
	golangci-lint run ./...

image:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

minikube-load: image
	minikube image load --overwrite=true $(IMAGE):latest

## Client token required by every server (created once per namespace)
auth-secret:
	kubectl get namespace $(NS) >/dev/null 2>&1 || kubectl create namespace $(NS)
	kubectl -n $(NS) get secret free5gc-mcp-auth >/dev/null 2>&1 || \
		kubectl -n $(NS) create secret generic free5gc-mcp-auth --from-literal=token=$$(openssl rand -hex 32)

deploy-minikube: minikube-load auth-secret
	kubectl apply -k deploy/k8s/overlays/minikube
	kubectl -n $(NS) rollout restart deployment/free5gc-mcp
	kubectl -n $(NS) rollout status deployment/free5gc-mcp --timeout=120s

undeploy-minikube:
	kubectl delete -k deploy/k8s/overlays/minikube --ignore-not-found

## End-to-end test against free5gc built from FREE5GC_DIR (a free5gc checkout with NF submodules)
e2e-images: image
	test/e2e/build-core.sh $(FREE5GC_DIR) free5gc-core:e2e
	docker tag $(IMAGE):$(VERSION) free5gc-mcp:e2e
	minikube image load --overwrite=true free5gc-core:e2e
	minikube image load --overwrite=true free5gc-mcp:e2e

e2e:
	test/e2e/run.sh
