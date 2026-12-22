package client

import "testing"

func TestOperationPriority(t *testing.T) {
	tests := []struct {
		name     string
		op       int32
		urgent   bool
		critical bool
	}{
		{"invite", 124, true, false},
		{"cancel invitation", 126, false, true},
		{"accept invitation", 130, false, true},
		{"delete other", 133, true, false},
		{"ordinary message", 26, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := urgentOperation(tt.op); got != tt.urgent {
				t.Errorf("urgentOperation(%d) = %v, want %v", tt.op, got, tt.urgent)
			}
			if got := criticalOperation(tt.op); got != tt.critical {
				t.Errorf("criticalOperation(%d) = %v, want %v", tt.op, got, tt.critical)
			}
		})
	}
}
