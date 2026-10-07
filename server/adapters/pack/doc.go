// Package pack is the vendor adapter that reads the signed supplier pack and meets
// ports.PackLoader. It verifies the pack offline against the supplier keys compiled in,
// presents core's typed tables, and composes nothing. Sign builds the same bytes for the
// supplier's signing command.
package pack
