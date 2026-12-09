# Reconciliation checklist

## Before running

- Export the expected COD ledger and the received remittance statement for the same settlement scope. A shipment may settle later than its dispatch date.
- Keep shipment IDs as text in spreadsheets to preserve leading zeros. Use the exact documented CSV headers and one row per shipment per file.
- Export nonnegative INR amounts with no currency symbol and no more than two decimal places. Keep the original exports unchanged for reference.
- Use synthetic or redacted shipment IDs when sharing a reproduction of a problem.

## Review the report

| Status | Follow-up |
| --- | --- |
| `missing` | Check settlement timing and whether the shipment appears in a later remittance. |
| `unexpected` | Verify the date range and whether the expected ledger omitted the shipment. |
| `short` | Compare the remittance line with the expected amount and separately documented deductions. |
| `over` | Check for adjustments or a mismatch in the expected amount. |

These statuses describe differences, not proof of a courier error. Review individual exceptions even when the net difference is zero: shortages and overpayments can cancel out.

## Automation

Build once with `go build -o parcelledger .`, then run the executable with `-strict` and the two CSV paths. Treat exit code 1 as a reconciliation exception and exit code 2 as an input or execution error. Store the JSON report separately from the original CSVs, and avoid placing reports containing real shipment IDs in public repositories.
