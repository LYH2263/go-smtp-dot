package smtpbody

import "strings"

// Escape performs SMTP dot-stuffing on a message body.
//
// Per RFC 5321 §4.5.2, any line of the body that begins with a "." must have
// an additional "." prepended before transmission, so that a line containing
// only "." (the end-of-data indicator) is not confused with body content.
// The receiver strips exactly one leading "." from each line to recover the
// original text.
//
// Both LF- and CRLF-terminated lines are handled.
func Escape(body string) string {
	if body == "" {
		return body
	}

	var b strings.Builder
	b.Grow(len(body) + 16)

	for {
		// Isolate the current line and its terminator.
		nl := strings.IndexByte(body, '\n')
		var line, rest string
		if nl < 0 {
			line = body
			rest = ""
		} else {
			line = body[:nl]
			rest = body[nl+1:]
		}

		// Inspect the line content, ignoring a trailing CR so a CRLF line
		// that starts with "." is still stuffed.
		content := line
		if len(content) > 0 && content[len(content)-1] == '\r' {
			content = content[:len(content)-1]
		}

		if strings.HasPrefix(content, ".") {
			b.WriteByte('.')
		}
		b.WriteString(line)

		if nl < 0 {
			break
		}
		b.WriteByte('\n')
		body = rest
	}

	return b.String()
}
