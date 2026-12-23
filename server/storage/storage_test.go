package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Assinaturas de referência geradas pelo botocore (o assinador oficial dos SDKs da AWS)
func TestSignMatchesBotocore(t *testing.T) {
	now, _ := time.Parse("20060102T150405Z", "20261223T152409Z")
	body := []byte("hello world")
	hash := sha256.Sum256(body)

	cases := []struct{ endpoint, bucket, key, want string }{
		{"https://acc123.r2.cloudflarestorage.com", "website-images", "works/3f9c1a2b-960.jpg", "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20261223/auto/s3/aws4_request, SignedHeaders=cache-control;content-type;host;x-amz-content-sha256;x-amz-date, Signature=8f2c9827aec00c744d88ec5ddd1eee0b5a8e0a5fe021e869b1994d9b45a7871f"},
		{"http://127.0.0.1:9100", "bucket", "a b/ç+$.png", "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20261223/auto/s3/aws4_request, SignedHeaders=cache-control;content-type;host;x-amz-content-sha256;x-amz-date, Signature=8d193a334138ae9710b909792bcb4a45b1a760297002d089c4df2a890eafa687"},
	}

	for _, c := range cases {
		endpoint, _ := url.Parse(c.endpoint)
		s := &Storage{endpoint: endpoint, bucket: c.bucket, accessKey: "AKIDEXAMPLE", secretKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY"}

		target := *endpoint
		target.Path = "/" + c.bucket + "/" + c.key
		target.RawPath = escapePath(target.Path)

		req, _ := http.NewRequest(http.MethodPut, target.String(), strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "image/jpeg")
		req.Header.Set("Cache-Control", cacheControl)
		s.sign(req, hex.EncodeToString(hash[:]), now)

		if got := req.Header.Get("Authorization"); got != c.want {
			t.Errorf("%s/%s:\n got %s\nwant %s", c.bucket, c.key, got, c.want)
		}
	}
}
