# autoAstat Digest Parser

A Go script that fetches and parses vehicle highlights from autoAstat weekly salvage statistics digests.

## Usage
go run parse_digest.go [volume_number]

Examples:
- Latest: go run parse_digest.go
- Specific: go run parse_digest.go 165

Dependencies: golang.org/x/net/html (fetched via go get)
