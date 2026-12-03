// Package kms is the Go client for the Nscale Key Management Service (KMS).
//
// KMS has not cut a stable release, so this client tracks the service's main
// branch (kms/main in nscaledev/openapi) and its API surface can change
// without a version bump. Until the spec is published there, the vendored
// openapi.yaml is the bundled customer spec from the KMS service repository.
// Do not hand-edit it or kms.gen.go; refresh both with `just update kms` from
// the repo root once the spec is published.
package kms

//go:generate go tool oapi-codegen -config config.yaml openapi.yaml
