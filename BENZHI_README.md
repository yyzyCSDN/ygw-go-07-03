# Docker validation

The image keeps the complete Go toolchain and downloads module dependencies while
building. From the repository root:

```sh
sh build_benzhi_docker.sh benzhi-audiowindow:local
docker run --rm benzhi-audiowindow:local go test ./...
docker run --rm benzhi-audiowindow:local go build ./...
docker run --rm benzhi-audiowindow:local go vet ./...
docker run --rm benzhi-audiowindow:local go run ./cmd/audio-demo
```

For a registry-backed multi-platform check, use BuildKit with
`--platform linux/amd64,linux/arm64` and `--push`.
