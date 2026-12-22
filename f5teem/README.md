# f5teem
Go Module providing an interface for F5's TEEM infrastructure to provide usage analytics to F5.

# Usage (Anonymous API)

```go

package main

import (
	//"github.com/RavinderReddyF5/f5-teem"
	"github.com/f5devcentral/go-bigip/f5teem"
	"log"
)

func main() {
	assetInfo := f5teem.AssetInfo{
		"Terraform-Provider-BIGIP-Ecosystem",
		"1.2.0",
		"",
	}
	teemDevice := f5teem.AnonymousClient(assetInfo, "")
	d := map[string]interface{}{
		"Device":          1,
		"Tenant":          1,
		"License":         1,
		"DNS":             1,
		"NTP":             1,
		"Provision":       1,
		"VLAN":            2,
		"SelfIp":          2,
		"platform":        "BIG-IP",
		"platformVersion": "15.1.0.5",
	}
	err := teemDevice.Report(d, "Terraform BIGIP-ravinder-latest", "1")
	if err != nil {
		log.Printf("Error:%v", err)
	}
}
```
# Example Telemetry Record
```
{
    "digitalAssetName": "f5-example-product",
    "digitalAssetVersion": "1.0.0",
    "digitalAssetId": "<asset UUID>",
    "documentType": "Installation Usage",
    "documentVersion": "1",
    "observationStartTime": "",
    "observationEndTime": "",
    "epochTime": "",
    "telemetryId": "",
    "telemetryRecords": [
        {
        "Device":          1,
        "Tenant":          1,
        "License":         1,
        "DNS":             1,
        "NTP":             1,
        "Provision":       1,
        "VLAN":            2,
        "SelfIp":          2,
        "platform":        "BIG-IP",
        "platformVersion": "15.1.0.5",
	   }]
}
```
# Use TEEM staging environment
  Set environment variable
  ```
  export TEEM_API_ENVIRONMENT='staging'
  ```
# TLS certificate verification
  By default, `Report()` does not verify the TEEM server's TLS certificate
  (`InsecureSkipVerify` is `true`). This is kept for backward compatibility with existing users.

  Control it in either of these ways. Code overrides the environment variable:

  1. Environment variable `TEEM_INSECURE_SKIP_VERIFY`, read when `AnonymousClient` is called:
     | Value | Behavior |
     |-------|----------|
     | unset, empty, or unparseable | skip verification (default) |
     | `true`, `1` | skip verification |
     | `false`, `0` | verify the server certificate |

     ```
     export TEEM_INSECURE_SKIP_VERIFY=false
     ```

  2. Set the `InsecureSkipVerify` field on the client after creating it. The field overrides the
     environment variable in both directions:
     ```go
     // Verify the server certificate (system trust store):
     teemDevice := f5teem.AnonymousClient(assetInfo, "")
     teemDevice.InsecureSkipVerify = false

     // Skip verification (the default):
     teemDevice.InsecureSkipVerify = true
     ```

  When verification is enabled, `RootCAs` sets the trusted roots. Leave it nil to use the
  system trust store, which covers publicly signed certificates. Set it to trust a private CA:
  ```go
  pool := x509.NewCertPool()
  pool.AppendCertsFromPEM(caPEM) // caPEM is []byte holding your CA certificate
  teemDevice.InsecureSkipVerify = false
  teemDevice.RootCAs = pool
  ```

  When verification is enabled and the certificate is not trusted, `Report()` returns an
  error containing `x509:` and the telemetry is not sent.

# Tests
  `tls_test.go` covers these settings using a local self-signed `httptest` server, so it
  does not contact F5 endpoints:
  ```
  go test -run 'InsecureSkip|DefaultSkips|EnvFalse|EnvTrue|InvalidEnv|FieldOverrides' ./...
  ```
# Additional Notes
This library is similar to the node-based f5-teem library (https://www.npmjs.com/package/@f5devcentral/f5-teem),
python library(https://pypi.org/project/f5-teem/)
