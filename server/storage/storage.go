// Package storage sends files to Cloudflare R2 through its S3-compatible API, signing the
// requests with AWS Signature Version 4 (only object PUT, which is all the admin uses).
package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// File names come from a hash of the content and never change, so they can be cached forever
const cacheControl = "public, max-age=31536000, immutable"

// R2 accepts "auto" as the region
const region = "auto"

// ErrNotConfigured is returned by New when a required R2_* variable is empty.
var ErrNotConfigured = errors.New("storage is not configured (R2_* variables)")

// Storage sends objects to one bucket.
type Storage struct {
	endpoint  *url.URL
	bucket    string
	accessKey string
	secretKey string
	client    *http.Client
	now       func() time.Time
}

// Config comes from the R2_* variables. Endpoint is optional and points to another S3-compatible
// service; the default is the account's R2 endpoint.
type Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	Endpoint        string
}

// New validates the configuration; now is the clock used for the signature dates
func New(c Config, now func() time.Time) (*Storage, error) {
	endpoint := c.Endpoint
	if endpoint == "" && c.AccountID != "" {
		endpoint = "https://" + c.AccountID + ".r2.cloudflarestorage.com"
	}

	if endpoint == "" || c.AccessKeyID == "" || c.SecretAccessKey == "" || c.Bucket == "" {
		return nil, ErrNotConfigured
	}

	parsed, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("invalid R2_ENDPOINT %q", endpoint)
	}

	return &Storage{
		endpoint:  parsed,
		bucket:    c.Bucket,
		accessKey: c.AccessKeyID,
		secretKey: c.SecretAccessKey,
		client:    &http.Client{Timeout: time.Minute},
		now:       now,
	}, nil
}

// Put sends the object (path-style addressing: <endpoint>/<bucket>/<key>)
func (s *Storage) Put(ctx context.Context, key string, data []byte, contentType string) error {
	target := *s.endpoint
	target.Path = "/" + s.bucket + "/" + key
	target.RawPath = escapePath(target.Path)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target.String(), bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", cacheControl)

	payloadHash := sha256.Sum256(data)
	s.sign(req, hex.EncodeToString(payloadHash[:]), s.now())

	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return fmt.Errorf("PUT %s: %s: %s", key, res.Status, strings.TrimSpace(string(body)))
	}

	return nil
}

// sign adds X-Amz-Date, X-Amz-Content-Sha256 and Authorization, signing every header
// already set plus Host.
// Reference: https://docs.aws.amazon.com/AmazonS3/latest/API/sig-v4-header-based-auth.html
func (s *Storage) sign(req *http.Request, payloadHash string, now time.Time) {
	now = now.UTC()
	amzDate := now.Format("20060102T150405Z")
	date := now.Format("20060102")

	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	headers := map[string]string{"host": req.URL.Host}
	for name, values := range req.Header {
		headers[strings.ToLower(name)] = strings.TrimSpace(strings.Join(values, ","))
	}

	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)

	var canonicalHeaders strings.Builder
	for _, name := range names {
		canonicalHeaders.WriteString(name + ":" + headers[name] + "\n")
	}
	signedHeaders := strings.Join(names, ";")

	canonicalRequest := strings.Join([]string{
		req.Method,
		escapePath(req.URL.Path),
		req.URL.RawQuery, // no parameters on PUT
		canonicalHeaders.String(),
		signedHeaders,
		payloadHash,
	}, "\n")

	scope := date + "/" + region + "/s3/aws4_request"
	requestHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(requestHash[:])

	signingKey := hmacSHA256([]byte("AWS4"+s.secretKey), date)
	signingKey = hmacSHA256(signingKey, region)
	signingKey = hmacSHA256(signingKey, "s3")
	signingKey = hmacSHA256(signingKey, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.accessKey+"/"+scope+
		", SignedHeaders="+signedHeaders+", Signature="+signature)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

// Encodes each path segment the way S3 expects (RFC 3986: only A-Z a-z 0-9 - _ . ~ stay as they are)
func escapePath(path string) string {
	var b strings.Builder

	for _, c := range []byte(path) {
		if c == '/' || c == '-' || c == '_' || c == '.' || c == '~' ||
			('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || ('0' <= c && c <= '9') {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}

	return b.String()
}
