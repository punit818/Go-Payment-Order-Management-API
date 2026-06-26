package payment

import "testing"

func TestDecodeJob(t *testing.T) {
	job, err := DecodeJob(`{"payment_id":15,"order_id":100,"amount":5000}`)
	if err != nil {
		t.Fatalf("decode job: %v", err)
	}
	if job.PaymentID != 15 || job.OrderID != 100 || job.Amount != 5000 {
		t.Fatalf("unexpected job: %+v", job)
	}
}
