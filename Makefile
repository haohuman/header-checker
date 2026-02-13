BINARY=header-checker
DOCKER_USER?=haohuman
IMAGE_NAME?=$(BINARY)
IMAGE_TAG?=latest
IMAGE_FULL_NAME=$(DOCKER_USER)/$(IMAGE_NAME):$(IMAGE_TAG)

build:
	go build -o $(BINARY) ./...

run:
	go run main.go

docker-build:
	docker build -t $(BINARY):$(IMAGE_TAG) .

docker-run:
	docker run --rm -p 8080:8080 $(BINARY):$(IMAGE_TAG)

docker-buildx-push:
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		-t $(IMAGE_FULL_NAME) \
		--push \
		.
