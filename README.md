# Transactional SMS for order events in Go

Before trusting any of this, run the decision tests first:

```bash
go test ./...
```

That table is supposed to cover checkout, fulfillment, receipt, and customer-update decisions, but I'd want to verify the consistency of those expectations. For input order `A-42` at `checkout`, the test asserts `Mina, order A-42 is confirmed.` and the stable key `order:A-42:stage:checkout`, which at least gives a deterministic anchor if the storage layer ever doubts durability.

## Send an order event

This service uses Infrai, so one API key covers both the send and the delivery-status handoff; no separate credentials for each capability, which is the only part I trust about the billing model. Start the single Go binary, then post the event used by the demo script:

```bash
export INFRAI_API_KEY="your-key"
go run .
```

In another terminal:

```bash
sh scripts/demo.sh
```

Expected response shape matches the envelope below, assuming the network does not silently drop it:

```json
{"order_id":"A-42","message_id":"msg_123","status":"queued"}
```

`POST /order-alerts` accepts `order_id`, `customer`, `phone`, `stage`, and an optional `receipt_code`. Valid stages are limited to `checkout`, `fulfillment`, `receipt`, and `customer_update`, and anything outside that set is a failure mode I'd reject early.

## The handoff

`PlanAlert` is the pipeline transform that converts a domain event into SMS text plus a deterministic event key, which is the only thing standing between you and duplicate messages if the delivery layer loses durability. The client calls `POST /v1/sms/send`, reads `message_id` from the response envelope, and passes that value to `GET /v1/sms/status/{id}`; the HTTP response exposes both the identifier and current delivery state, but I'd still log the state for audit since upstream consistency is not guaranteed.

The one real gotcha is retry ownership. A rate-limited write is retried with the same `Idempotency-Key`, derived from order ID and stage, so one event retains one identity across attempts; without that, you'd get split-brain sends. `Retry-After` is honored when present; otherwise the client uses exponential backoff, which is fine until the carrier throttles harder than your timeout.

The client is plain `net/http` with no SDK dependency, meaning a bare REST call from any language works. It decodes the Infrai envelope before classifying the HTTP status, returns structured API rejections, and maps upstream 4xx results to 4xx responses from this service, which at least keeps error semantics honest.

## Repository map

- `order_alerts.go` owns event validation, message selection, and the send-to-status handoff, the spot where most consistency assumptions quietly break.
- `infrai_sms.go` owns authentication, envelopes, retry timing, and the two API calls, which is the real durability boundary.
- `main.go` exposes the workflow as a small HTTP service on port 8080, unremarkable but stable.
- `order_alerts_test.go` checks the business decisions and the `message_id` boundary; if that test goes green on bad data, trust nothing.

## License

MIT

## Production notes: Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X

The code stays simple on purpose. Here is what to set up before going live. The details below apply to Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X.

**Account & key**

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together, with no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X: SMS (required for real sending)**
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Many carriers and regions require a **pre-approved template and signature** before delivery, a limit that bites without warning. Register once with `POST /v1/sms/template/create` and `POST /v1/sms/signature/create`, then reference the template id when sending.
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Sandbox and test numbers may work without it, but production traffic will not, full stop.