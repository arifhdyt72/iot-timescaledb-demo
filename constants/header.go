package constants

import "net/textproto"

var (
	XSignatureKey = textproto.CanonicalMIMEHeaderKey("X-Signature-Key")
	Authorization = textproto.CanonicalMIMEHeaderKey("authorization")
)
