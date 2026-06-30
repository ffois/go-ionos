# go-ionos

A Go client library for the [IONOS DNS API](https://developer.hosting.ionos.com/).

The client surface in `pkg.gen.go` is generated from the upstream OpenAPI spec using [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) with custom templates that produce a cloudflare-go style client (operations grouped into services). Do not edit `pkg.gen.go` by hand; change the templates in `templates/` and regenerate.

## Install

```
go get github.com/ffois/go-ionos
```

Requires Go 1.26 or newer.

## Authentication

The client authenticates with an API key sent as the `X-API-Key` header on every request. Create one in the IONOS DNS console and pass it via `WithAPIKey`.

## Usage

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	ionos "github.com/ffois/go-ionos"
)

func main() {
	c := ionos.NewClient(
		ionos.WithAPIKey(os.Getenv("IONOS_API_KEY")),
		ionos.WithTimeout(10*time.Second),
	)

	ctx := context.Background()

	zones, err := c.Zones.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("found %d zones\n", len(zones))
}
```

A complete, runnable example (list and get zones, create/update/delete records, dynamic DNS) lives in `examples/main.go`. Run it with:

```
IONOS_API_KEY=xxx go run ./examples
```

## Client options

Pass these to `NewClient`:

| Option | Purpose |
| --- | --- |
| `WithAPIKey(key)` | Sets the `X-API-Key` used to authenticate every request. |
| `WithBaseURL(url)` | Overrides the default endpoint (useful for tests and mocks). |
| `WithProxy(url)` | Routes requests through the given proxy. |
| `WithTimeout(d)` | Sets a per-request timeout. |
| `WithRetries(n)` | Enables automatic retries on non-2xx responses. |

The default endpoint is the production IONOS DNS API at `https://dns.hosting.ionos.com`.

## Services

Operations are grouped into services on the `Client`, derived from the OpenAPI operation tags. Method names follow a REST convention based on the HTTP verb and whether the path targets a collection or a single item, for example:

- `c.Zones.List(ctx)` and `c.Zones.Get(ctx, id, params)`
- `c.Records.Create(ctx, zoneID, records)`, `c.Records.Update(ctx, zoneID, recordID, body)`, `c.Records.Delete(ctx, zoneID, recordID)`
- `c.DynamicDNS.Create(ctx, req)` and `c.DynamicDNS.DeleteAll(ctx)`

Most request and response struct fields are pointers, so null-check before dereferencing.

## Error handling

A non-2xx response is returned as a typed `*APIError` carrying the HTTP status code and any error details decoded from the response body:

```go
var apiErr *ionos.APIError
if errors.As(err, &apiErr) {
	fmt.Printf("API responded %d: %s\n", apiErr.StatusCode, apiErr.Error())
}
```

## Regenerating the client

`pkg.gen.go` is generated from the upstream spec:

```
oapi-codegen --config oapi-codegen.yaml https://developer.hosting.ionos.com/assets/kms-swagger-specs/dns.yaml
```

`oapi-codegen.yaml` wires in the custom templates from `templates/`:

- `client.tmpl` generates the `Client`, options, services, methods, the typed `APIError`, and the request helpers.
- `imports.tmpl` generates the file header and imports.
- `client-with-responses.tmpl` suppresses the default `...WithResponses` client.

After regenerating, verify with:

```
go build ./...
go vet ./...
```

## License

See [LICENSE](LICENSE).
