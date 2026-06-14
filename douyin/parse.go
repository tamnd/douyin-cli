package douyin

import (
	"errors"
	"regexp"
	"strings"
)

var (
	reVideoID = regexp.MustCompile(`/video/(\d+)`)
	reNoteID  = regexp.MustCompile(`/note/(\d+)`)
	reUserID  = regexp.MustCompile(`/user/([A-Za-z0-9_\-]+)`)
	reDigits  = regexp.MustCompile(`^\d+$`)
)

// ParseVideoID pulls a numeric aweme id out of a /video/{id} or /note/{id} url,
// or accepts a bare numeric id.
func ParseVideoID(in string) (string, error) {
	in = strings.TrimSpace(in)
	if reDigits.MatchString(in) {
		return in, nil
	}
	if m := reVideoID.FindStringSubmatch(in); m != nil {
		return m[1], nil
	}
	if m := reNoteID.FindStringSubmatch(in); m != nil {
		return m[1], nil
	}
	return "", errors.New("could not read a video id from " + in)
}

// ParseSecUID pulls a sec_uid out of a /user/{sec_uid} url, or accepts a bare
// sec_uid token. A Douyin sec_uid is a long opaque string starting with
// "MS4wLjAB" and is not all digits.
func ParseSecUID(in string) (string, error) {
	in = strings.TrimSpace(in)
	if in == "" {
		return "", errors.New("empty sec_uid")
	}
	if m := reUserID.FindStringSubmatch(in); m != nil {
		return m[1], nil
	}
	if strings.ContainsAny(in, "/ ?#") {
		return "", errors.New("could not read a sec_uid from " + in)
	}
	if reDigits.MatchString(in) {
		return "", errors.New("a bare number is a video id, not a sec_uid: " + in)
	}
	return in, nil
}

// IsSecUID reports whether s looks like a Douyin sec_uid rather than a video id.
// A sec_uid is a long opaque token starting with "MS4wLjAB".
func IsSecUID(s string) bool {
	return strings.HasPrefix(s, "MS4wLjAB")
}
