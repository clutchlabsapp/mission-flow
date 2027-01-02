package connections

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// The signatures below are AWS's own published examples, so a mistake in
// any step of the signing shows as a different signature.
func TestSigV4MatchesAWSsExamples(t *testing.T) {
	cases := []struct {
		name, method, url, body, access, secret, region, service, at, want string
		headers                                                            map[string]string
	}{
		{name: "the test suite's get-vanilla", method: "GET", url: "https://example.amazonaws.com/",
			access: "AKIDEXAMPLE", secret: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", region: "us-east-1",
			service: "service", at: "20150830T123600Z",
			want: "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20150830/us-east-1/service/aws4_request, " +
				"SignedHeaders=host;x-amz-date, Signature=5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31"},
		{name: "S3's GET object", method: "GET", url: "https://examplebucket.s3.amazonaws.com/test.txt",
			access: "AKIAIOSFODNN7EXAMPLE", secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", region: "us-east-1",
			service: "s3", at: "20130524T000000Z", headers: map[string]string{"Range": "bytes=0-9"},
			want: "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
				"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
				"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"},
		{name: "S3's PUT object", method: "PUT", url: "https://examplebucket.s3.amazonaws.com/test$file.text",
			body: "Welcome to Amazon S3.", access: "AKIAIOSFODNN7EXAMPLE", secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			region: "us-east-1", service: "s3", at: "20130524T000000Z",
			headers: map[string]string{"Date": "Fri, 24 May 2013 00:00:00 GMT", "X-Amz-Storage-Class": "REDUCED_REDUNDANCY"},
			want: "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
				"SignedHeaders=date;host;x-amz-content-sha256;x-amz-date;x-amz-storage-class, " +
				"Signature=98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body *strings.Reader
			req, _ := http.NewRequest(c.method, c.url, nil)
			if c.body != "" {
				body = strings.NewReader(c.body)
				req, _ = http.NewRequest(c.method, c.url, body)
			}
			for name, value := range c.headers {
				req.Header.Set(name, value)
			}
			at, _ := time.Parse("20060102T150405Z", c.at)
			if err := signV4(req, c.access, c.secret, c.region, c.service, at); err != nil {
				t.Fatal(err)
			}
			if got := req.Header.Get("Authorization"); got != c.want {
				t.Errorf("authorization\n got %s\nwant %s", got, c.want)
			}
			if c.body != "" {
				sent, _ := req.GetBody()
				buf := new(strings.Builder)
				_, _ = bufCopy(buf, sent)
				if buf.String() != c.body {
					t.Errorf("the body sent is %q, not the whole of it", buf.String())
				}
			}
		})
	}
}

func bufCopy(b *strings.Builder, r interface{ Read([]byte) (int, error) }) (int, error) {
	p := make([]byte, 512)
	total := 0
	for {
		n, err := r.Read(p)
		b.Write(p[:n])
		total += n
		if err != nil {
			return total, nil
		}
	}
}

func TestSigV4ConnectionsSignAndRefuseForgedHeaders(t *testing.T) {
	def := plugins.Connection{ID: "s3", Label: "Storage", Hosts: []string{"bucket.example.com"},
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthSigV4, Username: "accessKey", Password: "secretKey",
			Region: "region", Service: "s3"}}
	c := &Connection{PluginID: "store", ConnectionID: "s3", Settings: map[string]string{"accessKey": "AKID", "region": "auto"},
		secrets: map[string]string{"secretKey": "shh"}}
	tokens := &Tokens{Now: func() time.Time { return time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC) }}
	req, _ := http.NewRequest(http.MethodPut, "https://bucket.example.com/files/a", strings.NewReader("bytes"))
	req.Header.Set("X-Amz-Date", "19990101T000000Z")
	req.Header.Set("Authorization", "forged")
	if err := tokens.Authorize(context.Background(), def, c, req); err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("X-Amz-Date"); got != "20270102T030405Z" {
		t.Errorf("the date the plugin set went out: %s", got)
	}
	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKID/20270102/auto/s3/aws4_request") || strings.Contains(auth, "shh") {
		t.Errorf("authorization = %s", auth)
	}
	if err := CheckKeys(def, &Connection{Settings: map[string]string{"region": "US East"}}); err == nil {
		t.Error("a region that isn't one was kept")
	}
}

func TestJWTConnectionsSignInWithTheirKey(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	var issued atomic.Int32
	var claims map[string]any
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != jwtGrant || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		parts := strings.Split(r.FormValue("assertion"), ".")
		if len(parts) != 3 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
		if rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], signature) != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := base64.RawURLEncoding.DecodeString(parts[1])
		claims = nil
		json.Unmarshal(body, &claims)
		issued.Add(1)
		w.Write([]byte(`{"access_token":"signed-in","expires_in":3600}`))
	}))
	defer server.Close()
	host := mustHost(t, server.URL)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	def := plugins.Connection{ID: "drive", Label: "Drive", Hosts: []string{host},
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthJWT, Key: "privateKey", Issuer: "email", Subject: "user",
			TokenURL: server.URL + "/token", Scope: "https://www.googleapis.com/auth/drive"}}
	tokens := &Tokens{Client: server.Client()}

	// As pasted from Google's key file, with \n written out, and as a
	// single-line box leaves it, run together.
	for _, pasted := range []string{pemKey, strings.ReplaceAll(pemKey, "\n", `\n`), strings.ReplaceAll(pemKey, "\n", " ")} {
		c := &Connection{PluginID: "drive", ConnectionID: "drive", Settings: map[string]string{"email": "robot@project.example"},
			secrets: map[string]string{"privateKey": pasted}}
		if err := CheckKeys(def, c); err != nil {
			t.Fatalf("a key pasted as %q was refused: %v", pasted[:40], err)
		}
		tokens.cache = nil
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/files", nil)
		if err := tokens.Authorize(context.Background(), def, c, req); err != nil {
			t.Fatal(err)
		}
		if req.Header.Get("Authorization") != "Bearer signed-in" {
			t.Errorf("authorization = %q", req.Header.Get("Authorization"))
		}
	}
	if claims["iss"] != "robot@project.example" || claims["aud"] != server.URL+"/token" ||
		claims["scope"] != "https://www.googleapis.com/auth/drive" || claims["sub"] != nil {
		t.Errorf("claims = %v", claims)
	}
	if exp, iat := claims["exp"].(float64), claims["iat"].(float64); exp-iat > claimLife.Seconds() {
		t.Errorf("the claim lasts %v seconds", exp-iat)
	}

	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	otherDER, _ := x509.MarshalPKCS8PrivateKey(other)
	wrong := &Connection{PluginID: "drive", ConnectionID: "drive", Settings: map[string]string{"email": "robot@project.example"},
		secrets: map[string]string{"privateKey": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: otherDER}))}}
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/files", nil)
	if err := tokens.Authorize(context.Background(), def, wrong, req); err == nil {
		t.Error("a key the service doesn't know got a token")
	}
	for _, bad := range []string{"not a key", "-----BEGIN PRIVATE KEY-----\n!!!\n-----END PRIVATE KEY-----",
		"-----BEGIN ENCRYPTED PRIVATE KEY-----\nAAAA\n-----END ENCRYPTED PRIVATE KEY-----"} {
		if err := CheckKeys(def, &Connection{secrets: map[string]string{"privateKey": bad}}); err == nil {
			t.Errorf("%q was kept as a private key", bad)
		}
	}
}

func TestOAuthSendsItsExtraSignInValues(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("box_subject_type") != "enterprise" || r.FormValue("box_subject_id") != "1234" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"access_token":"box","expires_in":3600}`))
	}))
	defer server.Close()
	def := plugins.Connection{ID: "box", Label: "Box", Hosts: []string{mustHost(t, server.URL)},
		Auth: plugins.ConnectionAuth{Kind: plugins.AuthOAuth2, Username: "clientId", Password: "secret",
			TokenURL: server.URL + "/token", Extra: map[string]string{"box_subject_type": "subjectType", "box_subject_id": "enterprise"}}}
	c := &Connection{PluginID: "box", ConnectionID: "box",
		Settings: map[string]string{"clientId": "id", "subjectType": "enterprise", "enterprise": "1234"},
		secrets:  map[string]string{"secret": "shh"}}
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/folders", nil)
	if err := (&Tokens{Client: server.Client()}).Authorize(context.Background(), def, c, req); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Authorization") != "Bearer box" {
		t.Errorf("authorization = %q", req.Header.Get("Authorization"))
	}
}
