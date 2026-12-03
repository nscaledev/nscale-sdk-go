// Package kms is the Go client for the Nscale Key Management Service (KMS).
// The vendored openapi.yaml is copied verbatim from nscaledev/openapi
// (kms/main/openapi.yaml). Do not hand-edit it or kms.gen.go; refresh both
// with `just update kms` from the repo root.
//
// KMS has not cut a stable release, so this client tracks the service's main
// branch rather than a tagged version: its API surface can change without a
// version bump.
package kms

//go:generate go tool oapi-codegen -config config.yaml openapi.yaml
