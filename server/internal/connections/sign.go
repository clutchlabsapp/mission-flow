package connections

import (
	"bytes"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Two connection kinds sign with a sealed key instead of sending it. A jwt
// connection signs a short claim with a private key and trades it for a
// token. A sigv4 connection signs every request with AWS Signature Version
// 4, which AWS and every S3-compatible store use. Both are written here
// with the standard library alone, so the browser demo's build stays small.

// jwtGrant is the OAuth grant for a signed claim (RFC 7523).
const jwtGrant = "urn:ietf:params:oauth:grant-type:jwt-bearer"

// claimLife is how long a signed claim is good for. Salesforce takes no
// more than three minutes.
const claimLife = 3 * time.Minute

// ParsePrivateKey reads an RSA private key in PEM, as services give it. It
// takes the key however it was pasted: with its line breaks, with them
// written as \n the way Google's key file has them, or run together on
// one line, as a single-line box leaves it.
func ParsePrivateKey(text string) (*rsa.PrivateKey, error) {
	text = strings.ReplaceAll(strings.TrimSpace(text), `\n`, "\n")
	match := pemArmor.FindStringSubmatch(text)
	if match == nil {
		return nil, errors.New("the private key must start with -----BEGIN PRIVATE KEY----- and end with its END line")
	}
	der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(match[2]), ""))
	if err != nil {
		return nil, errors.New("the private key is damaged: copy it again, with its BEGIN and END lines")
	}
	if match[1] == "ENCRYPTED " {
		return nil, errors.New("the private key is locked with a passphrase: unlock it first")
	}
	block := pem.Block{Type: match[1] + "PRIVATE KEY", Bytes: der}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
		return nil, errors.New("the private key must be an RSA key")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, errors.New("the private key isn't one MissionFlow can read: it must be an RSA key in PEM")
}

var pemArmor = regexp.MustCompile(`(?s)-----BEGIN ((?:RSA |ENCRYPTED )?)PRIVATE KEY-----(.*?)-----END (?:RSA |ENCRYPTED )?PRIVATE KEY-----`)

// signClaim is a jwt connection's sign-in: a claim saying who is asking, for
// what, signed with its private key (RS256).
func signClaim(a plugins.ConnectionAuth, c *Connection, tokenURL string, now time.Time) (string, error) {
	key, err := ParsePrivateKey(c.Value(a.Key))
	if err != nil {
		return "", err
	}
	audience := strings.TrimSpace(c.Value(a.Audience))
	if audience == "" {
		audience = tokenURL
	}
	id := make([]byte, 16)
	rand.Read(id)
	claims := map[string]any{"iss": c.Value(a.Issuer), "aud": audience, "iat": now.Unix(),
		"exp": now.Add(claimLife).Unix(), "jti": hex.EncodeToString(id)}
	if subject := strings.TrimSpace(c.Value(a.Subject)); subject != "" {
		claims["sub"] = subject
	}
	if a.Scope != "" {
		claims["scope"] = a.Scope
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	body, _ := json.Marshal(claims)
	signing := header + "." + base64.RawURLEncoding.EncodeToString(body)
	sum := sha256.Sum256([]byte(signing))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", fmt.Errorf("signing in: %w", err)
	}
	return signing + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// regionPattern is a signing region, such as us-east-1 or auto.
var regionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// unsignedHeaders are left out of a signature, because something between
// MissionFlow and the service may change them.
var unsignedHeaders = []string{"authorization", "user-agent", "expect", "connection", "accept-encoding",
	"x-amzn-trace-id", "content-length"}

// signV4 signs a request with AWS Signature Version 4. The body is hashed
// and signed too, which every AWS service takes. S3 also wants that hash in
// a header of its own.
func signV4(req *http.Request, accessKey, secretKey, region, service string, now time.Time) error {
	if !regionPattern.MatchString(region) {
		return fmt.Errorf("'%s' is not a region, such as us-east-1", region)
	}
	payload, err := bodyHash(req)
	if err != nil {
		return err
	}
	now = now.UTC()
	stamp, day := now.Format("20060102T150405Z"), now.Format("20060102")
	req.Header.Set("X-Amz-Date", stamp)
	if service == "s3" {
		req.Header.Set("X-Amz-Content-Sha256", payload)
	}

	names := []string{"host"}
	for name := range req.Header {
		lower := strings.ToLower(name)
		if !slices.Contains(unsignedHeaders, lower) && lower != "host" {
			names = append(names, lower)
		}
	}
	slices.Sort(names)
	var headers strings.Builder
	for _, name := range names {
		value := req.Host
		if value == "" {
			value = req.URL.Host
		}
		if name != "host" {
			value = strings.Join(req.Header.Values(name), ",")
		}
		headers.WriteString(name + ":" + strings.Join(strings.Fields(value), " ") + "\n")
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, canonicalPath(req.URL, service), canonicalQuery(req.URL),
		headers.String(), signed, payload}, "\n")

	scope := day + "/" + region + "/" + service + "/aws4_request"
	sum := sha256.Sum256([]byte(canonical))
	toSign := "AWS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + hex.EncodeToString(sum[:])
	key := []byte("AWS4" + secretKey)
	for _, part := range []string{day, region, service, "aws4_request"} {
		key = hmacSHA256(key, part)
	}
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		accessKey, scope, signed, hex.EncodeToString(hmacSHA256(key, toSign))))
	return nil
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

// bodyHash is the hex SHA-256 of the request's body, read from a copy so
// the body still goes out whole.
func bodyHash(req *http.Request) (string, error) {
	h := sha256.New()
	if req.Body != nil && req.Body != http.NoBody {
		if req.GetBody == nil {
			data, err := io.ReadAll(req.Body)
			if err != nil {
				return "", err
			}
			req.Body = io.NopCloser(bytes.NewReader(data))
			req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil }
		}
		body, err := req.GetBody()
		if err != nil {
			return "", err
		}
		defer body.Close()
		if _, err := io.Copy(h, body); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// canonicalPath is the path with each part encoded as SigV4 wants: once for
// S3, twice for every other service.
func canonicalPath(u *url.URL, service string) string {
	path := u.EscapedPath()
	if path == "" {
		return "/"
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		plain, err := url.PathUnescape(part)
		if err != nil {
			plain = part
		}
		parts[i] = uriEncode(plain)
		if service != "s3" {
			parts[i] = uriEncode(parts[i])
		}
	}
	return strings.Join(parts, "/")
}

// canonicalQuery is the query sorted by name, then value, every part
// encoded.
func canonicalQuery(u *url.URL) string {
	values := u.Query()
	var pairs []string
	for name, list := range values {
		for _, value := range list {
			pairs = append(pairs, uriEncode(name)+"="+uriEncode(value))
		}
	}
	slices.Sort(pairs)
	return strings.Join(pairs, "&")
}

// uriEncode escapes everything but the letters, digits and -_.~ that SigV4
// leaves alone.
func uriEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// CheckKeys refuses keys that can't work before they are saved: a private
// key MissionFlow can't read, or a region that isn't one.
func CheckKeys(def plugins.Connection, c *Connection) error {
	switch def.Auth.Kind {
	case plugins.AuthJWT:
		if _, err := ParsePrivateKey(c.Value(def.Auth.Key)); err != nil {
			return err
		}
	case plugins.AuthSigV4:
		if region := c.Value(def.Auth.Region); !regionPattern.MatchString(region) {
			return fmt.Errorf("'%s' is not a region, such as us-east-1 or auto", region)
		}
	}
	return nil
}
