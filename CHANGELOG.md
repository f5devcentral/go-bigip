## 0.1.1 (Unreleased)
- f5teem: Added `InsecureSkipVerify` to `TeemObject`, which defaults to `true` so existing behavior is unchanged. Set it to `false` to verify the TEEM server's TLS certificate.
- f5teem: Added the `TEEM_INSECURE_SKIP_VERIFY` environment variable (`true`/`false`) to control TLS verification for `AnonymousClient`.
- f5teem: Added `RootCAs` to `TeemObject` for verifying the TEEM server certificate against a private CA.
- f5teem: Added `tls_test.go` covering the TLS verification settings and documented them in the module README.

## 0.1.0
- Added app.go
- Added vxlan in net.go
- Added net_test.go
- Updated device.go
- Added device_test.go


