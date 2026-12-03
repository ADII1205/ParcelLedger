# ParcelLedger

A local Go CLI that compares a courier’s cash-on-delivery ledger with a remittance statement. It reports missing, unexpected, short and overpaid shipments without uploading either CSV. It keeps money in integer paise and sorts exceptions for reproducible reports.

```sh
go run . -expected examples/expected.csv -received examples/received.csv
go test ./...
```

Go 1.21+. Inputs use headers `shipment_id,expected_inr` and `shipment_id,received_inr`. Use one line per shipment; duplicate IDs are rejected rather than double-counted. Add `-strict` to return exit status 1 when discrepancies exist; malformed input returns 2. Output is JSON and amounts are in paise. The example data is synthetic and not tied to a courier provider.
