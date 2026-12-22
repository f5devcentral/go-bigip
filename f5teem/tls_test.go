package f5teem

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

// setEnvForTest sets an environment variable and returns a function that restores the previous state.
func setEnvForTest(t *testing.T, key, value string) func() {
	t.Helper()
	prev, had := os.LookupEnv(key)
	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("setenv %s: %v", key, err)
	}
	return func() {
		if had {
			os.Setenv(key, prev)
		} else {
			os.Unsetenv(key)
		}
	}
}

// unsetEnvForTest unsets an environment variable and returns a function that restores the previous state.
func unsetEnvForTest(t *testing.T, key string) func() {
	t.Helper()
	prev, had := os.LookupEnv(key)
	os.Unsetenv(key)
	return func() {
		if had {
			os.Setenv(key, prev)
		}
	}
}

// newTLSTelemetryServer returns a self-signed HTTPS server that accepts telemetry
// with 204 and counts the requests it receives. The caller must Close the server.
func newTLSTelemetryServer() (*httptest.Server, *int32) {
	var hits int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusNoContent)
	}))
	return srv, &hits
}

// newClientForServer builds a client via AnonymousClient (so env-based defaults apply)
// and points it at the local test server instead of the real TEEM endpoint.
func newClientForServer(srv *httptest.Server) *TeemObject {
	c := AnonymousClient(AssetInfo{Name: "test-asset", Version: "1.0.0"}, "")
	c.ServiceHost = strings.TrimPrefix(srv.URL, "https://")
	return c
}

func reportForTest(c *TeemObject) error {
	return c.Report(map[string]interface{}{"Device": 1}, "test-type", "1")
}

func TestInsecureSkipVerifyEnvParsing(t *testing.T) {
	cases := []struct {
		name  string
		set   bool
		value string
		want  bool
	}{
		{"unset defaults to skip", false, "", true},
		{"empty defaults to skip", true, "", true},
		{"true skips", true, "true", true},
		{"1 skips", true, "1", true},
		{"TRUE skips", true, "TRUE", true},
		{"false verifies", true, "false", false},
		{"0 verifies", true, "0", false},
		{"FALSE verifies", true, "FALSE", false},
		{"garbage falls back to default skip", true, "maybe", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var restore func()
			if tc.set {
				restore = setEnvForTest(t, insecureSkipVerifyEnvVar, tc.value)
			} else {
				restore = unsetEnvForTest(t, insecureSkipVerifyEnvVar)
			}
			defer restore()

			if got := insecureSkipVerifyFromEnv(); got != tc.want {
				t.Errorf("insecureSkipVerifyFromEnv() = %v, want %v", got, tc.want)
			}
			if got := AnonymousClient(AssetInfo{}, "").InsecureSkipVerify; got != tc.want {
				t.Errorf("AnonymousClient().InsecureSkipVerify = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDefaultSkipsCertificateVerification(t *testing.T) {
	defer unsetEnvForTest(t, insecureSkipVerifyEnvVar)()

	srv, hits := newTLSTelemetryServer()
	defer srv.Close()
	c := newClientForServer(srv)

	if !c.InsecureSkipVerify {
		t.Fatal("expected InsecureSkipVerify to default to true")
	}
	if err := reportForTest(c); err != nil {
		t.Fatalf("default client should accept self-signed cert, got error: %v", err)
	}
	if atomic.LoadInt32(hits) != 1 {
		t.Errorf("expected 1 request at server, got %d", *hits)
	}
}

func TestEnvFalseVerifiesCertificate(t *testing.T) {
	defer setEnvForTest(t, insecureSkipVerifyEnvVar, "false")()

	srv, hits := newTLSTelemetryServer()
	defer srv.Close()
	c := newClientForServer(srv)

	err := reportForTest(c)
	if err == nil {
		t.Fatal("expected certificate verification failure for self-signed cert, got nil")
	}
	if !strings.Contains(err.Error(), "x509") {
		t.Errorf("expected x509 error, got: %v", err)
	}
	if atomic.LoadInt32(hits) != 0 {
		t.Errorf("request should not reach server when verification fails, got %d hits", *hits)
	}
}

func TestEnvTrueSkipsCertificateVerification(t *testing.T) {
	defer setEnvForTest(t, insecureSkipVerifyEnvVar, "true")()

	srv, _ := newTLSTelemetryServer()
	defer srv.Close()
	if err := reportForTest(newClientForServer(srv)); err != nil {
		t.Fatalf("expected success with TEEM_INSECURE_SKIP_VERIFY=true, got: %v", err)
	}
}

func TestEnvFalseAcceptsTrustedCertificate(t *testing.T) {
	defer setEnvForTest(t, insecureSkipVerifyEnvVar, "false")()

	srv, hits := newTLSTelemetryServer()
	defer srv.Close()

	// Trust the test server's certificate explicitly. A real deployment would
	// rely on the system trust store (RootCAs nil) for publicly signed certificates.
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	c := newClientForServer(srv)
	c.RootCAs = pool

	if err := reportForTest(c); err != nil {
		t.Fatalf("expected success with a trusted certificate and verification enabled, got: %v", err)
	}
	if atomic.LoadInt32(hits) != 1 {
		t.Errorf("expected 1 request at server, got %d", *hits)
	}
}

func TestInvalidEnvValueKeepsDefaultSkip(t *testing.T) {
	defer setEnvForTest(t, insecureSkipVerifyEnvVar, "not-a-bool")()

	srv, _ := newTLSTelemetryServer()
	defer srv.Close()
	if err := reportForTest(newClientForServer(srv)); err != nil {
		t.Fatalf("expected invalid env value to keep default skip, got: %v", err)
	}
}

func TestFieldOverridesEnvInBothDirections(t *testing.T) {
	t.Run("env skip, field verify", func(t *testing.T) {
		defer setEnvForTest(t, insecureSkipVerifyEnvVar, "true")()
		srv, hits := newTLSTelemetryServer()
		defer srv.Close()
		c := newClientForServer(srv)
		c.InsecureSkipVerify = false

		if err := reportForTest(c); err == nil {
			t.Fatal("expected verification failure after setting InsecureSkipVerify=false")
		}
		if atomic.LoadInt32(hits) != 0 {
			t.Errorf("request should not reach server, got %d hits", *hits)
		}
	})

	t.Run("env verify, field skip", func(t *testing.T) {
		defer setEnvForTest(t, insecureSkipVerifyEnvVar, "false")()
		srv, _ := newTLSTelemetryServer()
		defer srv.Close()
		c := newClientForServer(srv)
		c.InsecureSkipVerify = true

		if err := reportForTest(c); err != nil {
			t.Fatalf("expected success after setting InsecureSkipVerify=true, got: %v", err)
		}
	})
}
