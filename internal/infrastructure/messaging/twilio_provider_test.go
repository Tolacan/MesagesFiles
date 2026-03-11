package messaging

import (
	"testing"
)

func Test_normalizeWhatsAppNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "mexico_10_digits_normalized_to_11",
			input: "+529996090293",
			want:  "whatsapp:+5219996090293",
		},
		{
			name:  "mexico_with_whatsapp_prefix",
			input: "whatsapp:+529996090293",
			want:  "whatsapp:+5219996090293",
		},
		{
			name:  "mexico_already_with_1_unchanged",
			input: "+5219996090293",
			want:  "whatsapp:+5219996090293",
		},
		{
			name:  "us_number_unchanged",
			input: "+14155238886",
			want:  "whatsapp:+14155238886",
		},
		{
			name:  "other_country_unchanged",
			input: "+34912345678",
			want:  "whatsapp:+34912345678",
		},
		{
			name:    "empty_fails",
			input:   "",
			wantErr: true,
		},
		{
			name:    "no_plus_fails",
			input:   "529996090293",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeWhatsAppNumber(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("normalizeWhatsAppNumber() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("normalizeWhatsAppNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}
