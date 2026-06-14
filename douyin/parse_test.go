package douyin

import "testing"

func TestParseVideoID(t *testing.T) {
	cases := map[string]string{
		"7212345678901234567":                              "7212345678901234567",
		"https://www.douyin.com/video/7212345678901234567": "7212345678901234567",
		"https://www.douyin.com/note/7200000000000000000":  "7200000000000000000",
	}
	for in, want := range cases {
		got, err := ParseVideoID(in)
		if err != nil {
			t.Errorf("ParseVideoID(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseVideoID(%q) = %q, want %q", in, got, want)
		}
	}
	if _, err := ParseVideoID("not-a-video"); err == nil {
		t.Error("expected error for a non-video input")
	}
}

func TestParseSecUID(t *testing.T) {
	cases := map[string]string{
		"MS4wLjABAAAAxyz": "MS4wLjABAAAAxyz",
		"https://www.douyin.com/user/MS4wLjABAAAAxyz": "MS4wLjABAAAAxyz",
	}
	for in, want := range cases {
		got, err := ParseSecUID(in)
		if err != nil {
			t.Errorf("ParseSecUID(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseSecUID(%q) = %q, want %q", in, got, want)
		}
	}
	// A bare number is a video id, not a sec_uid.
	if _, err := ParseSecUID("7212345678901234567"); err == nil {
		t.Error("a bare number should not parse as a sec_uid")
	}
	if _, err := ParseSecUID(""); err == nil {
		t.Error("empty input should error")
	}
}

func TestIsSecUID(t *testing.T) {
	if !IsSecUID("MS4wLjABAAAAxyz") {
		t.Error("expected sec_uid to be recognized")
	}
	if IsSecUID("7212345678901234567") {
		t.Error("a video id is not a sec_uid")
	}
}

func TestFlexInt(t *testing.T) {
	var f flexInt
	if err := f.UnmarshalJSON([]byte(`"123"`)); err != nil || f != 123 {
		t.Errorf("string number: %v %d", err, f)
	}
	if err := f.UnmarshalJSON([]byte(`456`)); err != nil || f != 456 {
		t.Errorf("bare number: %v %d", err, f)
	}
	if err := f.UnmarshalJSON([]byte(`null`)); err != nil || f != 0 {
		t.Errorf("null: %v %d", err, f)
	}
	if err := f.UnmarshalJSON([]byte(`""`)); err != nil || f != 0 {
		t.Errorf("empty string: %v %d", err, f)
	}
}
