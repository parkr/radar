package radar

import (
	"net/http"
	"strconv"
	"time"

	mailgun "github.com/mailgun/mailgun-go/v4"
)

// maxSignatureAge limits how long a leaked signature can be reused. Mailgun
// retries a failed delivery for 8 hours, so it has to be longer than that.
const maxSignatureAge = 12 * time.Hour

// verifyMailgunSignature reports whether Mailgun signed the request with
// signingKey, recently.
func verifyMailgunSignature(signingKey string, r *http.Request) bool {
	timestamp := r.FormValue("timestamp")
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(seconds, 0)).Abs() > maxSignatureAge {
		return false
	}

	mg := mailgun.NewMailgun("", "")
	mg.SetWebhookSigningKey(signingKey)
	verified, err := mg.VerifyWebhookSignature(mailgun.Signature{
		TimeStamp: timestamp,
		Token:     r.FormValue("token"),
		Signature: r.FormValue("signature"),
	})
	return err == nil && verified
}
