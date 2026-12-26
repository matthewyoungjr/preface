package app

import "testing"

func TestOpenLink(t *testing.T) {
	tests := []struct{ address, opened string }{
		{"https://a.test/x?b=1#c", "https://a.test/x?b=1#c"},
		{"HTTP://a.test", "http://a.test"},
		{"file:///etc/passwd", ""},
		{"javascript:x()", ""},
		{"mailto:a@a.test", ""},
		{"//a.test", ""},
		{"https:a.test", ""},
		{"/Applications/Calculator.app", ""},
		{"-a Calculator", ""},
		{"https://a.test/\nx", ""},
		{"", ""},
	}
	for _, test := range tests {
		t.Run(test.address, func(t *testing.T) {
			opened := ""
			s := NewService(nil, Desktop{OpenURL: func(address string) error { opened = address; return nil }})
			err := s.OpenLink(t.Context(), test.address)
			if opened != test.opened || (err == nil) != (test.opened != "") {
				t.Errorf("opened %q, error %v, want %q", opened, err, test.opened)
			}
		})
	}
}
