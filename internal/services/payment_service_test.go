package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifyPaymentSignature(t *testing.T) {
	t.Setenv("RAZORPAY_KEY_ID", "rzp_test_key")
	t.Setenv("RAZORPAY_SECRET", "test_secret_123")

	svc := NewPaymentService()
	orderID := "order_ABC123"
	paymentID := "pay_XYZ789"

	mac := hmac.New(sha256.New, []byte("test_secret_123"))
	mac.Write([]byte(orderID + "|" + paymentID))
	validSig := hex.EncodeToString(mac.Sum(nil))

	if err := svc.VerifyPaymentSignature(orderID, paymentID, validSig); err != nil {
		t.Fatalf("expected valid signature to succeed, got: %v", err)
	}

	if err := svc.VerifyPaymentSignature(orderID, paymentID, "tampered_signature"); err == nil {
		t.Fatal("expected tampered signature to fail verification")
	}
}
