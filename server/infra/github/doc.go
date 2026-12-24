// Package github is the GitHub infrastructure adapter: a concrete type over GitHub's REST
// API, with no vendor-swap interface and no library. It acts as the operator's own GitHub
// App on the one repository the instance is configured with, and holds what a publish and
// the reading of its result need (Story 3.4): the branch and its commits, blobs, trees,
// references and tags, a commit's statuses, and the conformance report.
//
// client.go has the App's token, the one request function and the three classes of error;
// repo.go the repository's calls; app.go the registration of an App from a manifest, which
// needs no App and no client. The package githubtest holds a GitHub for the tests.
package github
