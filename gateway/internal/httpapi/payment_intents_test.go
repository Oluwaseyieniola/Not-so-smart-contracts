package httpapi

import "testing"

func TestValidateCreateRequest(t *testing.T) {
	tests := []struct {
		name string
		req createPaymentIntentRequest
		wantErr bool
	}{
		{name: "valid AED", req: createPaymentIntentRequest{AmountMinor: 100, Currency: "AED"}},
		{name: "zero amount", req: createPaymentIntentRequest{AmountMinor: 0, Currency: "AED"}, wantErr: true},
		{name: "negative amount", req: createPaymentIntentRequest{AmountMinor: -1, Currency: "AED"}, wantErr: true},
		{name: "lowercase currency", req: createPaymentIntentRequest{AmountMinor: 100, Currency: "aed"}, wantErr: true},
		{name: "wrong currency length", req: createPaymentIntentRequest{AmountMinor: 100, Currency: "US"}, wantErr: true},
		{name: "long description", req: createPaymentIntentRequest{AmountMinor: 100, Currency: "AED", Description: string(make([]byte, 501))}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreateRequest(tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCreateRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
