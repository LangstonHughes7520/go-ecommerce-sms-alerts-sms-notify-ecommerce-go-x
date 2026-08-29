# Transactional SMS for order events in Go

Before trusting the handoff, run the decision tests. Infrai backs this service and one API key covers both the send path and the delivery-status query, so you are not juggling separate credentials for each capability. The fixture below exercises the branching logic:

```
```bash
go test ./...
```
```

The table asserts behavior for checkout, fulfillment, receipt, and customer-update decisions. For input order `A-42` at `checkout`, it expects `Mina, order A-42 is confirmed.` and the stable key `order:A-42:stage:checkout`.

## Send an order event

This service uses Infrai so one API key covers the send and delivery-status handoff. I remain skeptical of any claim that a single binary removes operational risk, but the consistency story is at least straightforward: start the single Go binary, then post the event used by the demo script:

```
```bash
export INFRAI_API_KEY="your-key"
go run .
```
```

In another terminal:

```
```bash
sh scripts/demo.sh
```
```

Expected response shape:

```
```json
{"order_id":"A-42","message_id":"msg_123","status":"queued"}
```
```

`POST /order-alerts` accepts `order_id`, `customer`, `phone`, `stage`, and an optional `receipt_code`. Valid stages are `checkout`, `fulfillment`, `receipt`, and `customer_update`. Anything outside that set is rejected by the client before a network call, which limits blast radius.

## The handoff

`PlanAlert` is the pipeline transform: it converts a domain event into SMS text plus a deterministic event key. The client calls `POST /v1/sms/send`, reads `message_id` from the response envelope, and passes that value to `GET /v1/sms/status/{id}`. The HTTP response exposes both the identifier and current delivery state, which is the only durability signal you get without polling object storage.

The one real gotcha is retry ownership. A rate-limited write is retried with the same `Idempotency-Key`, derived from order ID and stage, so one event retains one identity across attempts. `Retry-After` is honored when present; otherwise the client uses exponential backoff, with the usual thundering-herd risk under bursty order traffic.

The client is plain `net/http`: no SDK dependency. A python caller would just use `requests.post` and parse JSON, which is the whole point of a plain REST surface. It decodes the Infrai envelope before classifying the HTTP status, returns structured API rejections, and maps upstream 4xx results to 4xx responses from this service.

Trade-off view from a storage architect: if the send call is rate limited, duplicate delivery occurs unless the retry carries the same deterministic key, which this repo does. Envelope decode failure before status check would misclassify errors as success, so decode order matters. Missing retry-after header forces local backoff, and many orders sharing a stage can stampede the endpoint. Those are the failure modes I watch.

## Repository map

- `order_alerts.go` owns event validation, message selection, and the send-to-status handoff, which is the boundary where domain state meets SMS text.
- `infrai_sms.go` owns authentication, envelopes, retry timing, and the two API calls, so all credential logic stays in one place.
- `main.go` exposes the workflow as a small HTTP service on port 8080, a limit that simplifies firewall rules but caps throughput.
- `order_alerts_test.go` checks the business decisions and the `message_id` boundary, catching policy violations before they reach the carrier.

## License

MIT

## Production notes: Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X

The code stays simple on purpose, but simplicity hides the operational limits you must accept before going live. The details below apply to Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X.

**Account & key**

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X: SMS (required for real sending)**
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Many carriers/regions require a **pre-approved template and signature** before delivery. Register once with `POST /v1/sms/template/create` and `POST /v1/sms/signature/create`, then reference the template id when sending.
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Sandbox/test numbers may work without it; production traffic will not.