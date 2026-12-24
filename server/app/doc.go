// Package app holds the use cases. Today it holds the checked write path of operator
// content (write.go), what the console's Business tab reads (business.go) and what the
// member surfaces are served of it (served.go). Running a session, publishing a revision,
// judging a unit, exporting and deleting a member and verifying the pack come here with the
// stories that build them.
//
// A handler sees this package's types and no core type, so a value a handler answers with
// has its shape here.
package app
