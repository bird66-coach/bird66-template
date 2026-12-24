package github

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// The modes and types of a tree's entries that this package's callers name.
const (
	ModeFile      = "100644"
	ModeDirectory = "040000"
	TypeBlob      = "blob"
	TypeTree      = "tree"
)

// reportsBranch and maxReport are where a commit's conformance report is, and the most of
// one that is read (Story 3.3).
const (
	reportsBranch = "conformance-reports"
	maxReport     = 1 << 20
)

const pageSize = 100

var objectID = regexp.MustCompile(`^[0-9a-f]{40}$`)

func isObject(id string) bool { return objectID.MatchString(id) }

// escaped escapes a name that may hold slashes, as a branch's and a file's may.
func escaped(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// Commit is a commit's identifier, its root tree and its parents.
type Commit struct {
	SHA     string
	Tree    string
	Parents []string
}

// Head is the newest commit of the default branch, and the branch's name.
type Head struct {
	Branch string
	Commit
}

// Branch returns the default branch's name.
func (c *Client) Branch(ctx context.Context) (string, error) {
	var a struct {
		DefaultBranch string `json:"default_branch"`
	}
	err := c.get(ctx, "repository", "", &a, func() bool { return a.DefaultBranch != "" })
	return a.DefaultBranch, err
}

// Head reads the default branch and the commit it is at.
func (c *Client) Head(ctx context.Context) (Head, error) {
	branch, err := c.Branch(ctx)
	if err != nil {
		return Head{}, err
	}
	var a reference
	if err := c.get(ctx, "branch", "/git/ref/heads/"+escaped(branch), &a, func() bool { return a.Object.Type == "commit" && isObject(a.Object.SHA) }); err != nil {
		return Head{}, err
	}
	commit, err := c.Commit(ctx, a.Object.SHA)
	return Head{Branch: branch, Commit: commit}, err
}

type reference struct {
	Object struct {
		SHA  string `json:"sha"`
		Type string `json:"type"`
	} `json:"object"`
}

type object struct {
	SHA string `json:"sha"`
}

func shas(list []object) ([]string, bool) {
	var out []string
	for _, o := range list {
		if !isObject(o.SHA) {
			return nil, false
		}
		out = append(out, o.SHA)
	}
	return out, true
}

// Commit reads one commit.
func (c *Client) Commit(ctx context.Context, sha string) (Commit, error) {
	var a struct {
		SHA     string   `json:"sha"`
		Tree    object   `json:"tree"`
		Parents []object `json:"parents"`
	}
	var parents []string
	err := c.get(ctx, "commit", "/git/commits/"+url.PathEscape(sha), &a, func() bool {
		var ok bool
		parents, ok = shas(a.Parents)
		return ok && a.SHA == sha && isObject(a.Tree.SHA)
	})
	if err != nil {
		return Commit{}, err
	}
	return Commit{SHA: a.SHA, Tree: a.Tree.SHA, Parents: parents}, nil
}

// Line returns the branch's own line of commits, newest first: from the commit given, along
// first parents, at most limit of them.
func (c *Client) Line(ctx context.Context, from string, limit int) ([]Commit, error) {
	var page []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Tree object `json:"tree"`
		} `json:"commit"`
		Parents []object `json:"parents"`
	}
	known := map[string]Commit{}
	err := c.get(ctx, "commits", "/commits?sha="+url.QueryEscape(from)+"&per_page="+strconv.Itoa(pageSize), &page, func() bool {
		for _, p := range page {
			parents, ok := shas(p.Parents)
			if !ok || !isObject(p.SHA) || !isObject(p.Commit.Tree.SHA) {
				return false
			}
			known[p.SHA] = Commit{SHA: p.SHA, Tree: p.Commit.Tree.SHA, Parents: parents}
		}
		return len(page) > 0
	})
	if err != nil {
		return nil, err
	}
	var out []Commit
	for at := from; len(out) < limit; {
		commit, ok := known[at]
		if !ok {
			// The list is by time, and a merge can push a first parent off the page.
			if commit, err = c.Commit(ctx, at); err != nil {
				return nil, err
			}
		}
		out = append(out, commit)
		if len(commit.Parents) == 0 {
			break
		}
		at = commit.Parents[0]
	}
	return out, nil
}

// Contains reports whether the branch holds the commit.
func (c *Client) Contains(ctx context.Context, branch, sha string) (bool, error) {
	var a struct {
		Status string `json:"status"`
	}
	// The comparison lists the changed files on its first page only, and none is wanted.
	err := c.get(ctx, "compare", "/compare/"+url.PathEscape(sha)+"..."+escaped(branch)+"?per_page=1&page=2", &a, func() bool {
		switch a.Status {
		case "ahead", "identical", "behind", "diverged":
			return true
		}
		return false
	})
	if status(err) == http.StatusNotFound {
		// The commit is not there, unless it is the repository that is not.
		if _, err := c.Branch(ctx); err != nil {
			return false, err
		}
		return false, nil
	}
	return err == nil && (a.Status == "ahead" || a.Status == "identical"), err
}

// Status is one commit status.
type Status struct {
	Context     string `json:"context"`
	State       string `json:"state"`
	Description string `json:"description"`
	Creator     struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"creator"`
}

// maxStatusPages is where the search for a context ends: GitHub takes a thousand statuses
// of one context on a commit.
const maxStatusPages = 20

// NewestStatus returns the newest status of a commit whose context is exactly the one
// named, whoever made it and whatever it says. GitHub lists them newest first.
func (c *Client) NewestStatus(ctx context.Context, sha, context string) (Status, bool, error) {
	for page := 1; page <= maxStatusPages; page++ {
		var a []Status
		if err := c.get(ctx, "statuses", "/commits/"+url.PathEscape(sha)+"/statuses?per_page="+strconv.Itoa(pageSize)+"&page="+strconv.Itoa(page),
			&a, func() bool { return a != nil }); err != nil {
			return Status{}, false, err
		}
		for _, s := range a {
			if s.Context == context {
				return s, true, nil
			}
		}
		if len(a) < pageSize {
			break
		}
	}
	return Status{}, false, nil
}

// Report returns a commit's conformance report, and false when there is none.
func (c *Client) Report(ctx context.Context, sha string) ([]byte, bool, error) {
	const call = "report"
	body, _, err := c.do(ctx, request{call: call, method: http.MethodGet, accept: acceptRaw,
		address: "/contents/" + url.PathEscape(sha) + "/report.json?ref=" + reportsBranch})
	switch {
	case status(err) == http.StatusNotFound:
		return nil, false, nil
	case err != nil:
		return nil, false, err
	case len(body) > maxReport:
		return nil, false, &Error{Class: ErrRefused, Call: call, Status: http.StatusOK}
	}
	return body, true, nil
}

// Entry is one entry of a tree. In a tree read whole its path is from that tree's root.
type Entry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
}

// Tree is a tree's entries. Truncated is a tree GitHub would not list whole.
type Tree struct {
	SHA       string  `json:"sha"`
	Entries   []Entry `json:"tree"`
	Truncated bool    `json:"truncated"`
}

func (t *Tree) ok() bool {
	for _, e := range t.Entries {
		if e.Path == "" || e.Mode == "" || e.Type == "" || !isObject(e.SHA) {
			return false
		}
	}
	return isObject(t.SHA) && t.Entries != nil
}

// Tree reads a tree: its own entries, or, when whole, those of every tree under it too.
func (c *Client) Tree(ctx context.Context, sha string, whole bool) (Tree, error) {
	path := "/git/trees/" + url.PathEscape(sha)
	if whole {
		path += "?recursive=1"
	}
	var a Tree
	err := c.get(ctx, "tree", path, &a, a.ok)
	return a, err
}

// Blob reads a file's bytes.
func (c *Client) Blob(ctx context.Context, sha string) ([]byte, error) {
	body, _, err := c.do(ctx, request{call: "blob", method: http.MethodGet, accept: acceptRaw, address: "/git/blobs/" + url.PathEscape(sha)})
	return body, err
}

// CreateBlob stores a file's bytes and returns the blob's identifier.
func (c *Client) CreateBlob(ctx context.Context, body []byte) (string, error) {
	var a object
	err := c.post(ctx, "create blob", "/git/blobs", map[string]string{
		"content": base64.StdEncoding.EncodeToString(body), "encoding": "base64",
	}, &a, func() bool { return isObject(a.SHA) })
	return a.SHA, err
}

// CreateTree stores a tree of the entries given and no others, or, on a base, of the base's
// with the ones given in place of those at the same path.
func (c *Client) CreateTree(ctx context.Context, base string, entries []Entry) (Tree, error) {
	body := map[string]any{"tree": entries}
	if base != "" {
		body["base_tree"] = base
	}
	var a Tree
	err := c.post(ctx, "create tree", "/git/trees", body, &a, a.ok)
	return a, err
}

// CreateCommit stores a commit with one parent. No author is named, so GitHub writes the
// App as both author and committer.
func (c *Client) CreateCommit(ctx context.Context, message, tree, parent string) (string, error) {
	var a object
	err := c.post(ctx, "create commit", "/git/commits", map[string]any{
		"message": message, "tree": tree, "parents": []string{parent},
	}, &a, func() bool { return isObject(a.SHA) })
	return a.SHA, err
}

// MoveBranch moves the branch to a commit that has where the branch is now among its
// parents. A branch that has gone elsewhere since is ErrMoved, and stays where it is.
func (c *Client) MoveBranch(ctx context.Context, branch, sha string) error {
	const call = "move branch"
	answer, message, err := c.do(ctx, request{call: call, method: http.MethodPatch,
		address: "/git/refs/heads/" + escaped(branch), body: map[string]any{"sha": sha, "force": false}})
	if s := status(err); s == http.StatusConflict ||
		s == http.StatusUnprocessableEntity && strings.Contains(strings.ToLower(message), "fast forward") {
		return &Error{Class: ErrMoved, Call: call, Status: s}
	}
	if err != nil {
		return err
	}
	// The branch has moved, or GitHub would not have answered so: an answer in another shape
	// is no refusal, and is for the caller to look into as no answer is.
	var a reference
	if decode(call, answer, &a, func() bool { return a.Object.SHA == sha }) != nil {
		return &Error{Class: ErrUnreachable, Call: call, Status: http.StatusOK}
	}
	return nil
}

// Tag returns the commit a tag names, following an annotated tag to what it is on, and
// false when there is no such tag.
func (c *Client) Tag(ctx context.Context, name string) (string, bool, error) {
	var a reference
	known := func() bool { return isObject(a.Object.SHA) && a.Object.Type != "" }
	err := c.get(ctx, "tag", "/git/ref/tags/"+escaped(name), &a, known)
	if status(err) == http.StatusNotFound {
		return "", false, nil
	}
	if err == nil && a.Object.Type == "tag" {
		err = c.get(ctx, "tag object", "/git/tags/"+a.Object.SHA, &a, known)
	}
	if err != nil {
		return "", false, err
	}
	return a.Object.SHA, true, nil
}

// CreateTag makes an annotated tag on a commit.
func (c *Client) CreateTag(ctx context.Context, name, commit, message string) error {
	var a object
	if err := c.post(ctx, "create tag", "/git/tags", map[string]string{
		"tag": name, "message": message, "object": commit, "type": "commit",
	}, &a, func() bool { return isObject(a.SHA) }); err != nil {
		return err
	}
	return c.post(ctx, "create tag reference", "/git/refs", map[string]string{"ref": "refs/tags/" + name, "sha": a.SHA},
		&a, func() bool { return true })
}
