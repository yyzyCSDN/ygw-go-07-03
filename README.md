# Audio frame window processor

`audiowindow` assembles timestamped PCM frames into immutable windows. It includes
frame validation, in-memory retention, subscription fan-out, binary framing,
resampling, cancellation-aware batch processing, statistics, and a bounded scratch
buffer pool. The demo command runs the same public pipeline used by applications.

Run the checks with:

```sh
go test ./...
go build ./...
go vet ./...
go run ./cmd/audio-demo
```
