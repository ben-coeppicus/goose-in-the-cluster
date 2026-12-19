// Package apiserver is the server side of the api feature
// (internal/feature/api): the generated chi server interface of the GOOSE
// operator API. Schema types are dot-imported from the public pkg/api so
// the module has exactly one set of API types.
//
// The operator implements ServerInterface; HandlerFromMux wires it into a
// chi router. Regenerate with `task generate`; do not edit server.gen.go.
package apiserver
