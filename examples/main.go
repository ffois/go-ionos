// Command examples shows how to use the generated IONOS ionos client.
//
// Run with an API key in the environment:
//
//	IONOS_API_KEY=xxx go run ./examples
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
	apiKey := os.Getenv("IONOS_API_KEY")
	if apiKey == "" {
		log.Fatal("set IONOS_API_KEY")
	}

	// Client with the production endpoint. Extra options are optional:
	//   ionos.WithBaseURL(...)  override endpoint (tests/mocks)
	//   ionos.WithProxy(...)    route through a proxy
	//   ionos.WithTimeout(...)  per-request timeout
	//   ionos.WithRetries(...)  retry non-2xx responses
	c := ionos.NewClient(
		ionos.WithAPIKey(apiKey),
		ionos.WithTimeout(10*time.Second),
	)

	ctx := context.Background()

	// List every zone.
	zones, err := c.Zones.List(ctx)
	if err != nil {
		log.Fatalf("list zones: %v", handle(err))
	}
	fmt.Printf("found %d zones\n", len(zones))
	if len(zones) == 0 {
		return
	}

	zoneID := *zones[0].Id
	fmt.Printf("using zone %s (%s)\n", zoneID, *zones[0].Name)

	// Get one zone, filtered by record name suffix.
	zone, err := c.Zones.Get(ctx, zoneID, &ionos.GetZoneParams{
		RecordType: new("A"),
	})
	if err != nil {
		log.Fatalf("get zone: %v", handle(err))
	}
	if zone.Records != nil {
		fmt.Printf("zone has %d A records\n", len(*zone.Records))
	}

	// Create records in the zone.
	created, err := c.Records.Create(ctx, zoneID, []ionos.Record{
		{
			Name:    new("www." + *zones[0].Name),
			Type:    new(ionos.A),
			Content: new("203.0.113.10"),
			Ttl:     new(3600),
		},
	})
	if err != nil {
		log.Fatalf("create records: %v", handle(err))
	}
	fmt.Printf("created %d records\n", len(created))
	if len(created) == 0 {
		return
	}

	recordID := *created[0].Id

	// Update a single record.
	updated, err := c.Records.Update(ctx, zoneID, recordID, ionos.RecordUpdate{
		Content: new("203.0.113.20"),
		Ttl:     new(7200),
	})
	if err != nil {
		log.Fatalf("update record: %v", handle(err))
	}
	fmt.Printf("record now points to %s\n", *updated.Content)

	// Delete the record.
	if err := c.Records.Delete(ctx, zoneID, recordID); err != nil {
		log.Fatalf("delete record: %v", handle(err))
	}
	fmt.Println("record deleted")

	// Dynamic ionos: activate, then disable.
	dyn, err := c.DynamicDNS.Create(ctx, ionos.DynDnsRequest{
		Description: new("home network"),
		Domains:     []string{*zones[0].Name},
	})
	if err != nil {
		log.Fatalf("activate dynamicDNS: %v", handle(err))
	}
	fmt.Printf("dynamicDNS update url: %s\n", *dyn.UpdateUrl)

	if err := c.DynamicDNS.DeleteAll(ctx); err != nil {
		log.Fatalf("disable dynamicDNS: %v", handle(err))
	}
	fmt.Println("DynamicDNS disabled")
}

// handle turns a typed *APIError into a readable message and passes other
// errors through unchanged.
func handle(err error) error {
	if apiErr, ok := errors.AsType[*ionos.APIError](err); ok {
		return fmt.Errorf("API responded %d: %s", apiErr.StatusCode, apiErr.Error())
	}
	return err
}
