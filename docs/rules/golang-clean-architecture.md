# Go Backend: clean architecture

The folder layout follows https://github.com/khannedy/golang-clean-architecture. Take only the layout from it: the Backend uses the Go standard library only (no Fiber, GORM, Viper, Logrus or validator).

## Layers

| Folder | Holds |
|---|---|
| `cmd/web` | `main`: reads env vars and starts the server |
| `internal/config` | `Bootstrap`: builds and wires every layer |
| `internal/delivery/http` | Controllers: read the request, call a use case, write the response |
| `internal/delivery/http/route` | Route registration |
| `internal/delivery/http/middleware` | Wrappers around all requests, such as logging |
| `internal/usecase` | The Backend's rules, including pre- and post-processing |
| `internal/gateway/<system>` | Calls to an external system, such as `ocr` |
| `internal/model` | Data passed between layers, and the API errors |
| `test` | Tests, through `config.Bootstrap` and a fake external system |

## Dependency direction

`delivery -> usecase -> gateway`. Every layer may import `model`, which imports no other internal package. Only `config` and `cmd` wire layers together.

- Controllers do not call gateways.
- Use cases and gateways do not take `http.ResponseWriter` or `*http.Request`.
- API errors are `*model.Error` values in `internal/model`. A use case returns only those.

## Adding code

- A new Document Type gets its own `<type>_controller.go`, `<type>_usecase.go`, `<type>_gateway.go` and `<type>_model.go`, plus its route and wiring.
- Add `entity`, `repository`, `db/migrations`, `model/converter` or `cmd/worker` only when there is a database or messaging to put in them.
- Use concrete types. Add an interface when there is a second implementation.
- Parsing stays in the OCR Service (`docs/adr/0001-parsing-in-ocr-service.md`).
- Never log or write to disk: images, file names, OCR text or field values.

## Checks

In `backend/`: `gofmt -l .`, `go vet ./...`, `go test ./...`.

If Windows Application Control blocks the test binary, run the tests in a container and report that the Windows run did not pass:

```powershell
podman run --rm -v "${PWD}:/src:ro" -w /src docker.io/library/golang:1.27 go test ./...
```
