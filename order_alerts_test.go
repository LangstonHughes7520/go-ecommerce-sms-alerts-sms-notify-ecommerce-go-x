package main

import (
	"context"
	"testing"
)

func TestPlanAlert(t *testing.T) {
	tests := []struct {
		name      string
		event     OrderEvent
		wantText  string
		wantError bool
	}{
		{name: "checkout", event: OrderEvent{OrderID: "A-42", Customer: "Mina", Phone: "+15550100", Stage: "checkout"}, wantText: "Mina, order A-42 is confirmed."},
		{name: "fulfillment", event: OrderEvent{OrderID: "A-42", Phone: "+15550100", Stage: "fulfillment"}, wantText: "Order A-42 has entered fulfillment."},
		{name: "receipt", event: OrderEvent{OrderID: "A-42", Phone: "+15550100", Stage: "receipt", ReceiptCode: "R-9"}, wantText: "Receipt R-9 is ready for order A-42."},
		{name: "receipt needs code", event: OrderEvent{OrderID: "A-42", Phone: "+15550100", Stage: "receipt"}, wantError: true},
		{name: "unknown stage", event: OrderEvent{OrderID: "A-42", Phone: "+15550100", Stage: "packed"}, wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan, err := PlanAlert(test.event)
			if test.wantError {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("PlanAlert: %v", err)
			}
			if plan.Text != test.wantText {
				t.Fatalf("text = %q, want %q", plan.Text, test.wantText)
			}
			if plan.Key != "order:A-42:stage:"+test.event.Stage {
				t.Fatalf("key = %q", plan.Key)
			}
		})
	}
}

type recordingSender struct {
	request  SendSMSRequest
	key      string
	statusID string
}

func (s *recordingSender) Send(_ context.Context, request SendSMSRequest, key string) (SendSMSResult, error) {
	s.request = request
	s.key = key
	return SendSMSResult{MessageID: "msg-123"}, nil
}

func (s *recordingSender) Status(_ context.Context, messageID string) (SMSStatus, error) {
	s.statusID = messageID
	return SMSStatus{MessageID: messageID, Status: "queued"}, nil
}

func TestSendOrderAlertHandsMessageIDToStatus(t *testing.T) {
	sender := &recordingSender{}
	receipt, err := SendOrderAlert(context.Background(), sender, OrderEvent{
		OrderID: "A-42", Customer: "Mina", Phone: "+15550100", Stage: "checkout",
	})
	if err != nil {
		t.Fatalf("SendOrderAlert: %v", err)
	}
	if sender.request.To != "+15550100" || sender.statusID != "msg-123" {
		t.Fatalf("handoff = request to %q, status id %q", sender.request.To, sender.statusID)
	}
	if sender.key != "order:A-42:stage:checkout" {
		t.Fatalf("idempotency key = %q", sender.key)
	}
	if receipt.MessageID != "msg-123" || receipt.Status != "queued" {
		t.Fatalf("receipt = %#v", receipt)
	}
}
