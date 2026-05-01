package zipcode

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		cep  string
		want bool
	}{
		{name: "valid", cep: "29902555", want: true},
		{name: "short", cep: "1234567", want: false},
		{name: "long", cep: "123456789", want: false},
		{name: "letters", cep: "12345abc", want: false},
		{name: "empty", cep: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValid(tt.cep); got != tt.want {
				t.Fatalf("IsValid(%q) = %v, want %v", tt.cep, got, tt.want)
			}
		})
	}
}
