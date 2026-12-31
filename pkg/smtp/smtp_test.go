package smtp

import (
	"bytes"
	"testing"

	"github.com/ViBiOh/mailer/pkg/model"
)

func TestWriteHeaders(t *testing.T) {
	t.Parallel()

	const contentType = "Content-Type: text/html; charset=\"utf-8\"\r\n\r\n"

	cases := map[string]struct {
		mail model.Mail
		want string
	}{
		"plain": {
			mail: model.Mail{
				From:    "bob@example.com",
				Sender:  "Bob",
				Subject: "Hello",
				To:      []string{"alice@example.com", "carol@example.com"},
			},
			want: "From: \"Bob\" <bob@example.com>\r\nTo: alice@example.com,carol@example.com\r\nSubject: Hello\r\n" + contentType,
		},
		"no sender": {
			mail: model.Mail{
				From:    "bob@example.com",
				Subject: "Hello",
				To:      []string{"alice@example.com"},
			},
			want: "From: <bob@example.com>\r\nTo: alice@example.com\r\nSubject: Hello\r\n" + contentType,
		},
		"subject with line break": {
			mail: model.Mail{
				From:    "bob@example.com",
				Subject: "Hello\r\nBcc: eve@example.com",
				To:      []string{"alice@example.com"},
			},
			want: "From: <bob@example.com>\r\nTo: alice@example.com\r\nSubject: =?utf-8?q?Hello=0D=0ABcc:_eve@example.com?=\r\n" + contentType,
		},
		"sender with line break": {
			mail: model.Mail{
				From:    "bob@example.com",
				Sender:  "Bob\r\nBcc: eve@example.com",
				Subject: "Hello",
				To:      []string{"alice@example.com"},
			},
			want: "From: =?utf-8?b?Qm9iDQpCY2M6IGV2ZUBleGFtcGxlLmNvbQ==?= <bob@example.com>\r\nTo: alice@example.com\r\nSubject: Hello\r\n" + contentType,
		},
		"recipient with line break is left to smtp rcpt validation": {
			mail: model.Mail{
				From:    "bob@example.com",
				Subject: "Hello",
				To:      []string{"alice@example.com\r\nBcc: eve@example.com"},
			},
			want: "From: <bob@example.com>\r\nTo: alice@example.com\r\nBcc: eve@example.com\r\nSubject: Hello\r\n" + contentType,
		},
		"non ascii": {
			mail: model.Mail{
				From:    "bob@example.com",
				Sender:  "Bérénice",
				Subject: "Café",
				To:      []string{"alice@example.com"},
			},
			want: "From: =?utf-8?q?B=C3=A9r=C3=A9nice?= <bob@example.com>\r\nTo: alice@example.com\r\nSubject: =?utf-8?q?Caf=C3=A9?=\r\n" + contentType,
		},
	}

	for intention, testCase := range cases {
		t.Run(intention, func(t *testing.T) {
			t.Parallel()

			var body bytes.Buffer

			writeHeaders(&body, testCase.mail)

			if got := body.String(); got != testCase.want {
				t.Errorf("writeHeaders() = %q, want %q", got, testCase.want)
			}
		})
	}
}
