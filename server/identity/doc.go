// Package identity holds member and operator sign-in, as a concrete infrastructure
// adapter with no vendor-swap interface. The two doors are packages beneath it; what both
// use, the identifiers, the codes and the limiter, is here, and their passkey ceremonies are
// the package passkey beside them.
package identity
