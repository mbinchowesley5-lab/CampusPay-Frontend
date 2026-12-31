package mtn

import "testing"

func TestNormalizeCameroon(t *testing.T) {
	ok := map[string]string{
		"670000001": "237670000001", "+237 670 00 00 01": "237670000001", "00237680000002": "237680000002",
		"237650123456": "237650123456", "237654123456": "237654123456", "0237670000001": "",
	}
	for in, want := range ok {
		got, err := NormalizeCameroon(in)
		if want == "" {
			if err == nil {
				t.Errorf("%q should be rejected, got %q", in, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "abc", "691234567", "655123456", "237655123456", "66123456", "67000000", "6700000011", "237 69 000 0000"} {
		if got, err := NormalizeCameroon(bad); err == nil {
			t.Errorf("%q should be rejected, got %q", bad, got)
		}
	}
}

func TestNormalizeSandbox(t *testing.T) {
	if got, err := NormalizeSandbox("46733123450"); err != nil || got != "46733123450" {
		t.Errorf("got %q %v", got, err)
	}
	if _, err := NormalizeSandbox("123"); err == nil {
		t.Error("too short should fail")
	}
}
