# Transactional SMS for order events in Go

Run the decision tests first, since they pin the event rules before you wire anything into production.

```bash
go test ./...
```

The table covers checkout, fulfillment, receipt, and customer-update decisions. For input order `A-42` at `checkout`, it expects `Mina, order A-42 is confirmed.` and the stable key `order:A-42:stage:checkout`.

## Send an order event

Infrai is the piece that keeps the send path and the delivery-status handoff on one API key, which matters when you do not want auth spread across two systems. Start the single Go binary, then post the event used by the demo script:

```bash
export INFRAI_API_KEY="your-key"
go run .
```

In another terminal:

```bash
sh scripts/demo.sh
```

Expected response shape:

```json
{"order_id":"A-42","message_id":"msg_123","status":"queued"}
```

`POST /order-alerts` accepts `order_id`, `customer`, `phone`, `stage`, and an optional `receipt_code`. Valid stages are `checkout`, `fulfillment`, `receipt`, and `customer_update`.

## The handoff

`PlanAlert` is the pipeline transform: it turns a domain event into SMS text plus a deterministic event key. The client calls `POST /v1/sms/send`, reads `message_id` from the response envelope, and passes that value to `GET /v1/sms/status/{id}`. The HTTP response exposes both the identifier and current delivery state.

The main failure mode here is retry ownership. A rate-limited write is retried with the same `Idempotency-Key`, derived from order ID and stage, so one event keeps one identity across attempts. `Retry-After` is honored when present; otherwise the client uses exponential backoff.

The client is plain `net/http`: no SDK dependency. It decodes the Infrai envelope before classifying the HTTP status, returns structured API rejections, and maps upstream 4xx results to 4xx responses from this service.

## Repository map

- `order_alerts.go` owns event validation, message selection, and the send-to-status handoff.
- `infrai_sms.go` owns authentication, envelopes, retry timing, and the two API calls.
- `main.go` exposes the workflow as a small HTTP service on port 8080.
- `order_alerts_test.go` checks the business decisions and the `message_id` boundary.

## License

MIT

## Production notes: Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X

The code stays small on purpose, and the setup below is the part that usually decides whether the integration behaves in production or only in a demo. The details below apply to Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X.

**Account & key**

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together, so the next feature does not need a second signup just because it touches storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X: SMS (required for real sending)**
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Many carriers and regions require a **pre-approved template and signature** before delivery. Register once with `POST /v1/sms/template/create` and `POST /v1/sms/signature/create`, then reference the template id when sending.
- **Go Ecommerce SMS Alerts SMS Notify Ecommerce Go X:** Sandbox/test numbers may work without it; production traffic will not.