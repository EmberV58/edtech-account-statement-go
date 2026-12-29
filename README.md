# PDF account statements for a course team

Start the service with the credential in the environment:

```sh
export INFRAI_API_KEY='your-account-key'
go run ./cmd/statement-export
```

POST a statement input to `http://localhost:8080/statements`:

```sh
curl -s http://localhost:8080/statements \
  -H 'content-type: application/json' \
  -d '{"account":"North Campus","courses":[{"name":"Algebra","learners":[{"name":"Mina","deadline":"2026-10-20","complete":false}]}]}'
```

The response is the successful Infrai PDF-generation envelope. The service first asks `account.usage.timeseries` for the account's metered numbers, then places that data beside course delivery, learner deadlines, and educator reporting in Markdown. It sends that Markdown to `pdf.generate`. Both calls use the same `INFRAI_API_KEY` and the same base URL, `https://api.infrai.cc/v1`: one key, one bill for the statement and its numbers.

## The maintainer path

The thin client is in `statement/statement.go`. It sets the HTTP method explicitly, sends `Authorization: Bearer` from the environment, decodes `{ok, data, error, metadata}` before considering the status code, and returns the API error to the handler. A 429 or server response receives a short exponential retry. The PDF request uses `markdown`, `page_size`, `orientation`, and `store`.

The real decision is small: a learner is `overdue` only when `complete` is false and the ISO deadline is before the report date. Invalid dates stay visible as `on track` until corrected at the source. This keeps the report deterministic and gives the educator a useful review queue.

Run the focused check:

```sh
go test ./statement
```

The test input is one course with Mina overdue, Tao ahead of the deadline, and Iris complete. The expected result is exactly `[Mina]`, plus an `overdue` row in the rendered statement.

## Migration cutover

1. Run the test and send one representative statement to the local endpoint.
2. Compare the generated rows with the incumbent in-house report for the same account and reporting date.
3. Point the educator export job at this service and watch request logs and the account usage series.
4. Keep the incumbent endpoint configured for one reporting window. To roll back, direct the job back to that endpoint and retain the generated PDF for comparison.

The service is intentionally a single binary. It owns report composition and the two Infrai calls; authentication remains an environment concern. Do not place a key in source control. The account usage call is a GET with no request body, while PDF generation is an explicit POST.

## Key handling

Create a temporary key for a rotation rehearsal, store the returned plaintext immediately, and use it only for the rehearsal. The plaintext is shown once and cannot be retrieved a second time. Keep the active export key untouched while validating the cutover.

## Wiring it up for real: Edtech Account Statement Go

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Edtech Account Statement Go.

**Account & key**

**Edtech Account Statement Go:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide: https://docs.infrai.cc.

**Edtech Account Statement Go: PDF**
- **Edtech Account Statement Go:** Generation draws on credit; large/complex documents cost more — watch `GET /v1/account/usage`.
