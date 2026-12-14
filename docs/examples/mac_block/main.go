// Package main demonstrates ingesting MACBlock entities using the Diode SDK.
// This example includes three patterns: Minimal, Extended, and Explicit.
package main

import (
	"context"
	"log"

	"github.com/netboxlabs/diode-sdk-go/diode"
)

const (
	target     = "grpc://localhost:8080/diode"
	appName    = "mac_block-example"
	appVersion = "1.0.0"
)

func main() {
	client, err := diode.NewClient(
		target,
		appName,
		appVersion,
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Choose one of the three patterns by uncommenting:
	macBlock := MACBlockMinimal()
	// macBlock := MACBlockExtended()
	// macBlock := MACBlockExplicit()

	resp, err := client.Ingest(context.Background(), []diode.Entity{macBlock})
	if err != nil {
		log.Fatalf("Ingestion failed: %v", err)
	}
	if resp.Errors != nil {
		log.Printf("Errors: %v", resp.Errors)
	} else {
		log.Println("MACBlock ingested successfully")
	}
}

// MACBlockMinimal Creates a MACBlock with only required fields.
func MACBlockMinimal() *diode.MACBlock {
	return &diode.MACBlock{
		Prefix:   diode.String("00:1A:2B:00:00:00"),
		Metadata: diode.Metadata{"source": "example"},
	}
}

// MACBlockExtended Creates a MACBlock with common optional fields.
func MACBlockExtended() *diode.MACBlock {
	return &diode.MACBlock{
		Prefix:        diode.String("00:1A:2B:00:00:00"),
		Metadata:      diode.Metadata{"source": "example", "custom_key": "custom_value"},
		Description:   diode.String("Example description"),
		PrefixLength:  diode.Int64(24),
		Name:          diode.String("Example Name"),
		EnforceUnique: diode.Bool(true),
		Comments:      diode.String("Example comments"),
	}
}

// MACBlockExplicit Creates a MACBlock with fully nested objects and all common fields.
func MACBlockExplicit() *diode.MACBlock {
	return &diode.MACBlock{
		Prefix:        diode.String("00:1A:2B:00:00:00"),
		Metadata:      diode.Metadata{"source": "example", "custom_key": "custom_value", "collected_at": "2024-01-15T10:30:00Z"},
		Description:   diode.String("Example description"),
		Comments:      diode.String("Example comments"),
		PrefixLength:  diode.Int64(24),
		Name:          diode.String("Example Name"),
		EnforceUnique: diode.Bool(true),
		Owner: &diode.Owner{
			Name: diode.String("Example Name"),
			Group: &diode.OwnerGroup{
				Name:     diode.String("Example Name"),
				Metadata: diode.Metadata{"source": "example"},
			},
			Metadata: diode.Metadata{"source": "example"},
		},
		Tags: []*diode.Tag{{Name: diode.String("production")}},
	}
}
