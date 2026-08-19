package main

import (
	"context"
	"fmt"
	"strings"
)

type OrderEvent struct {
	OrderID     string `json:"order_id"`
	Customer    string `json:"customer"`
	Phone       string `json:"phone"`
	Stage       string `json:"stage"`
	ReceiptCode string `json:"receipt_code,omitempty"`
}

type AlertPlan struct {
	Text string
	Key  string
}

func PlanAlert(event OrderEvent) (AlertPlan, error) {
	if strings.TrimSpace(event.OrderID) == "" || strings.TrimSpace(event.Phone) == "" {
		return AlertPlan{}, fmt.Errorf("order_id and phone are required")
	}

	var text string
	switch event.Stage {
	case "checkout":
		text = fmt.Sprintf("%s, order %s is confirmed.", event.Customer, event.OrderID)
	case "fulfillment":
		text = fmt.Sprintf("Order %s has entered fulfillment.", event.OrderID)
	case "receipt":
		if strings.TrimSpace(event.ReceiptCode) == "" {
			return AlertPlan{}, fmt.Errorf("receipt_code is required for a receipt update")
		}
		text = fmt.Sprintf("Receipt %s is ready for order %s.", event.ReceiptCode, event.OrderID)
	case "customer_update":
		text = fmt.Sprintf("Order %s has a new customer update.", event.OrderID)
	default:
		return AlertPlan{}, fmt.Errorf("unknown order stage %q", event.Stage)
	}

	return AlertPlan{Text: text, Key: "order:" + event.OrderID + ":stage:" + event.Stage}, nil
}

type AlertSender interface {
	Send(context.Context, SendSMSRequest, string) (SendSMSResult, error)
	Status(context.Context, string) (SMSStatus, error)
}

type AlertReceipt struct {
	OrderID   string `json:"order_id"`
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}

func SendOrderAlert(ctx context.Context, client AlertSender, event OrderEvent) (AlertReceipt, error) {
	plan, err := PlanAlert(event)
	if err != nil {
		return AlertReceipt{}, err
	}
	sent, err := client.Send(ctx, SendSMSRequest{To: event.Phone, Message: plan.Text}, plan.Key)
	if err != nil {
		return AlertReceipt{}, err
	}
	status, err := client.Status(ctx, sent.MessageID)
	if err != nil {
		return AlertReceipt{}, err
	}
	return AlertReceipt{OrderID: event.OrderID, MessageID: sent.MessageID, Status: status.Status}, nil
}
