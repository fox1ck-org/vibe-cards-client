# vibe-cards-client

Go client for [vibe-cards](https://github.com/fox1ck-org/vibe-cards), using the
cards.v2 API. The supported module lives in [`v3/`](v3/README.md) and depends
only on the Go standard library.

```go
import vibecards "github.com/fox1ck-org/vibe-cards-client/v3"

cards := vibecards.New(os.Getenv("VIBE_CARDS_URL"), os.Getenv("VIBE_CARDS_API_KEY"))
```

See the [client guide](v3/README.md) for claiming cards (usages), places, notes,
sharing, PAN tickets, 3DS, and typed errors. The repository root contains no Go
module; run Go commands from `v3/` or `v3/conformance/`.

## Checks

```sh
cd v3
go vet ./...
go test ./...
cd conformance
go test ./...
```

Conformance tests run against generated cards.v2 Connect handlers in a separate
module, so protobuf and Connect dependencies never enter consumers' module graphs.

## Releases

Keep the `v3/` major-version directory and publish root tags `v3.X.Y` (not
`v3/v3.X.Y`). Existing published tags are immutable. Earlier majors (the root
client, `/v2` with card holding) are available only through their historical
tags; current consumers import `/v3`.

## Why this repository is public

Services can download this contract in CI without access to a private sibling
repository. It contains protocol types and HTTP paths, never credentials.
The service still requires authentication.

## Deployment configuration

`DefaultBaseURL` now names a local endpoint (`http://localhost:8080`), removing
private deployment topology from the public client. Configure the service URL
explicitly. `New` still returns nil for an empty URL. Existing release tags and
history are unchanged.
