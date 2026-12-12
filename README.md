# ParcelLedger

A local Go CLI that compares a courier’s cash-on-delivery ledger with a remittance statement. It reports missing, unexpected, short and overpaid shipments without uploading either CSV. It keeps money in integer paise and sorts exceptions for reproducible reports.

```sh
go run . -expected examples/expected.csv -received examples/received.csv
go test ./...
```

Go 1.21+. Inputs use headers `shipment_id,expected_inr` and `shipment_id,received_inr`. Use one line per shipment; duplicate IDs are rejected rather than double-counted. Add `-strict` to return exit status 1 when discrepancies exist; malformed input returns 2. Default output is JSON and amounts are in paise. The example data is synthetic and not tied to a courier provider.

## Read the sample report

The bundled CSVs contain one exact match and four exceptions:

| Shipment | Status | Expected INR | Received INR |
|---|---|---:|---:|
| S-101 | short | 520.50 | 500.50 |
| S-102 | missing | 249.00 | — |
| S-103 | over | 175.00 | 180.00 |
| S-104 | unexpected | — | 99.00 |

Expected total: ₹1,293.50; received total: ₹1,128.50; net difference: ₹165.00 (16,500 paise). `difference_paise` is expected minus received, so overpayments offset shortages in the net total. Inspect individual exceptions as well as the total.

For automation, build the executable with `go build -o parcelledger .` and run `./parcelledger -expected examples/expected.csv -received examples/received.csv -strict`. The executable returns 0 for success, 1 for discrepancies in strict mode, and 2 for invalid input or other reported errors. A CSV must be a regular file of at most 16 MiB and 100,000 data rows; amounts must be nonnegative decimal INR with at most two decimal places.


## Export exceptions for review

```sh
go run . -expected examples/expected.csv -received examples/received.csv -format csv > exceptions.csv
```

CSV contains one row per exception, sorted by shipment ID. Values are integer paise. A negative difference means the courier sent more than expected. A missing side contributes zero to the difference. Use the status column to distinguish an absent shipment from a zero payment. A clean reconciliation produces only the header. The strict exit codes apply to both formats.
