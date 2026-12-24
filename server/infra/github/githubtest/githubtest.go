// Package githubtest is a GitHub for the tests, as storage/dbtest is a Postgres: one
// repository with its blobs, trees, commits, references, statuses and tags in memory, over
// a real HTTP server on localhost, answering the calls infra/github makes in the shapes of
// GitHub's own documentation (read on 25 December 2026). Object identifiers are git's own,
// so the same bytes have the same one.
//
// It holds a caller to what GitHub would: the App's token must be signed by the App's key
// and in its time, an installation token must be one it gave and not have ended, and a call
// that the token's permissions do not cover is refused. A test may stand in the way of any
// call by its name (On): to hang up before it or after it, to answer in its place, or to
// change the repository while the caller waits.
//
// It is no part of any binary: only tests import it.
package githubtest

import (
	"cmp"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What the test's App is known by.
const (
	Repository = "example-operator/example-mentor"
	AppID      = "424242"
	AppSlug    = "example-mentor-console"

	installationID = 777
	reportsBranch  = "conformance-reports"
	// Actions is who GitHub Actions posts a status as.
	Actions = "github-actions[bot]"
)

// Status is one commit status.
type Status struct{ Context, State, Description, Login, Type string }

// Commit is one stored commit.
type Commit struct {
	SHA, Tree, Message string
	Parents            []string
	Named              bool // an author or committer was named by the caller
}

type entry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
}

type tag struct{ Name, Message, Object string }

type token struct {
	ends        time.Time
	permissions map[string]string
}

// Call is one request the server took, by its name and its path.
type Call struct{ Name, Method, Path string }

// GitHub is the server.
type GitHub struct {
	URL string // the API's address
	Key *rsa.PrivateKey

	// Now is the server's clock.
	Now func() time.Time
	// Granted is what the App was given when it was installed. A test may take from it.
	Granted map[string]string

	server *httptest.Server

	mu       sync.Mutex
	blobs    map[string][]byte
	trees    map[string][]entry
	commits  map[string]Commit
	tags     map[string]tag
	refs     map[string]string // by the name after refs/
	statuses map[string][]Status
	tokens   map[string]token
	codes    map[string]bool
	calls    []Call
	hooks    map[string]Hook
	made     int
}

// Hook stands in the way of a call. next does what the server would have done, into w.
type Hook func(w http.ResponseWriter, next func(http.ResponseWriter))

var testKey = sync.OnceValues(func() (*rsa.PrivateKey, error) { return rsa.GenerateKey(rand.Reader, 2048) })

// Start starts a server whose repository has one commit on main, with a file outside
// content/. Close ends it.
func Start() *GitHub {
	key, err := testKey()
	if err != nil {
		panic(err)
	}
	g := &GitHub{
		Key: key, Now: time.Now, Granted: map[string]string{"contents": "write", "statuses": "read", "metadata": "read"},
		blobs: map[string][]byte{}, trees: map[string][]entry{}, commits: map[string]Commit{}, tags: map[string]tag{},
		refs: map[string]string{}, statuses: map[string][]Status{}, tokens: map[string]token{}, codes: map[string]bool{}, hooks: map[string]Hook{},
	}
	g.Push("the first commit", map[string][]byte{"README.md": []byte("a mentor\n"), "server/main.go": []byte("package main\n")})
	g.server = httptest.NewServer(http.HandlerFunc(g.serve))
	g.URL = g.server.URL
	return g
}

// Close ends the server.
func (g *GitHub) Close() { g.server.Close() }

// KeyPEM is the App's key in the form GitHub gives it.
func (g *GitHub) KeyPEM() string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(g.Key)}))
}

// On puts a hook on the calls of one name, and nil takes it away.
func (g *GitHub) On(call string, h Hook) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if h == nil {
		delete(g.hooks, call)
		return
	}
	g.hooks[call] = h
}

// HangUp ends the connection with no answer.
func HangUp(http.ResponseWriter, func(http.ResponseWriter)) { panic(http.ErrAbortHandler) }

// HangUpAfter does what was asked and then ends the connection with no answer.
func HangUpAfter(_ http.ResponseWriter, next func(http.ResponseWriter)) {
	next(httptest.NewRecorder())
	panic(http.ErrAbortHandler)
}

// Answer gives a status and a message in the call's place.
func Answer(status int, message string) Hook {
	return func(w http.ResponseWriter, _ func(http.ResponseWriter)) { refuse(w, status, message) }
}

// Silence makes every call end with no answer, or lets them through again.
func (g *GitHub) Silence(on bool) {
	if on {
		g.On("*", HangUp)
		return
	}
	g.On("*", nil)
}

// Calls is every request so far, or those of one name.
func (g *GitHub) Calls(name string) []Call {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []Call
	for _, c := range g.calls {
		if name == "" || c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// The repository, as a person with a clone would see it.

func objectID(kind string, body []byte) string {
	sum := sha1.Sum(append([]byte(kind+" "+strconv.Itoa(len(body))+"\x00"), body...))
	return hex.EncodeToString(sum[:])
}

func (g *GitHub) blob(body []byte) string {
	id := objectID("blob", body)
	g.blobs[id] = slices.Clone(body)
	return id
}

func (g *GitHub) tree(entries []entry) string {
	entries = slices.Clone(entries)
	sorted := func(e entry) string {
		if e.Type == "tree" {
			return e.Path + "/"
		}
		return e.Path
	}
	slices.SortFunc(entries, func(a, b entry) int { return cmp.Compare(sorted(a), sorted(b)) })
	var body []byte
	for _, e := range entries {
		raw, _ := hex.DecodeString(e.SHA)
		body = append(append(body, strings.TrimLeft(e.Mode, "0")+" "+e.Path+"\x00"...), raw...)
	}
	id := objectID("tree", body)
	g.trees[id] = entries
	return id
}

func (g *GitHub) commit(c Commit) string {
	g.made++
	c.SHA = objectID("commit", fmt.Appendf(nil, "%s %v %d\n%s", c.Tree, c.Parents, g.made, c.Message))
	g.commits[c.SHA] = c
	return c.SHA
}

// flat is every file under a tree, by its path from there.
func (g *GitHub) flat(tree, under string, out map[string]entry) map[string]entry {
	for _, e := range g.trees[tree] {
		if path := under + e.Path; e.Type == "tree" {
			g.flat(e.SHA, path+"/", out)
		} else {
			out[path] = e
		}
	}
	return out
}

// nested makes the trees of a flat list of files.
func (g *GitHub) nested(files map[string]entry) string {
	var here []entry
	under := map[string]map[string]entry{}
	for path, e := range files {
		if dir, rest, ok := strings.Cut(path, "/"); ok {
			if under[dir] == nil {
				under[dir] = map[string]entry{}
			}
			under[dir][rest] = e
		} else {
			e.Path = path
			here = append(here, e)
		}
	}
	for dir, files := range under {
		here = append(here, entry{dir, "040000", "tree", g.nested(files)})
	}
	return g.tree(here)
}

func (g *GitHub) push(branch, message string, change map[string][]byte, mode string) string {
	files, parents := map[string]entry{}, []string(nil)
	if at := g.refs["heads/"+branch]; at != "" {
		g.flat(g.commits[at].Tree, "", files)
		parents = []string{at}
	}
	for path, body := range change {
		if body == nil {
			delete(files, path)
			continue
		}
		files[path] = entry{path, mode, "blob", g.blob(body)}
	}
	sha := g.commit(Commit{Tree: g.nested(files), Message: message, Parents: parents, Named: true})
	g.refs["heads/"+branch] = sha
	return sha
}

// Push lands a commit on main that sets the files given, and removes those that are nil.
func (g *GitHub) Push(message string, change map[string][]byte) string {
	return g.PushMode(message, change, "100644")
}

// PushMode is Push with another mode for the files, such as a link's or an executable's.
func (g *GitHub) PushMode(message string, change map[string][]byte, mode string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.push("main", message, change, mode)
}

// Rewind puts main back to a commit, as a forced push would.
func (g *GitHub) Rewind(sha string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refs["heads/main"] = sha
}

// Head is the commit main is at.
func (g *GitHub) Head() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.refs["heads/main"]
}

// Commit is a stored commit.
func (g *GitHub) Commit(sha string) Commit {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.commits[sha]
}

// Files is every file of a commit, by its path.
func (g *GitHub) Files(sha string) map[string]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]string{}
	for path, e := range g.flat(g.commits[sha].Tree, "", map[string]entry{}) {
		out[path] = string(g.blobs[e.SHA])
	}
	return out
}

// Tag is the commit a tag is on and the tag's message.
func (g *GitHub) Tag(name string) (commit, message string, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	t, ok := g.tags[g.refs["tags/"+name]]
	return t.Object, t.Message, ok
}

// Tags is the name of every tag.
func (g *GitHub) Tags() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []string
	for _, ref := range slices.Sorted(maps.Keys(g.refs)) {
		if name, ok := strings.CutPrefix(ref, "tags/"); ok {
			out = append(out, name)
		}
	}
	return out
}

// PlantTag puts a tag on a commit, as somebody else would have.
func (g *GitHub) PlantTag(name, commit string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	t := tag{name, "planted", commit}
	id := objectID("tag", fmt.Append(nil, t))
	g.tags[id], g.refs["tags/"+name] = t, id
}

// Objects is how many blobs, trees and commits the repository holds.
func (g *GitHub) Objects() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.blobs) + len(g.trees) + len(g.commits)
}

// Post adds a status to a commit, newer than those it has.
func (g *GitHub) Post(sha string, s Status) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.statuses[sha] = append(g.statuses[sha], s)
}

// PutReport puts a file where a commit's report is, on the reports' own branch. A nil body
// takes it away.
func (g *GitHub) PutReport(sha string, body []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.push(reportsBranch, "report", map[string][]byte{sha + "/report.json": body}, "100644")
}

// Result is what the workflow's last job writes for a commit: the report, and then the
// conformance status that carries the build's identity. result is the one check's; a status
// that is not success has the word failure.
func (g *GitHub) Result(sha, build, result string) {
	state := "failure"
	if result == "success" {
		state = result
	}
	report, _ := json.Marshal(map[string]any{
		"schema": 1, "commit": sha, "build_identity": build, "state": state, "unlisted": []string{},
		"checks": []map[string]string{{"job": "server", "result": "success"}, {"job": "lexicon", "result": result}},
	})
	g.PutReport(sha, report)
	g.Post(sha, Status{"conformance", state, "lexicon: " + result + "; build " + build, Actions, "Bot"})
}

// Code makes the code GitHub sends back with the operator's browser. It is good for once.
func (g *GitHub) Code() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	code := rand.Text()
	g.codes[code] = true
	return code
}

// The API.

type handler func(g *GitHub, w http.ResponseWriter, r *http.Request, part []string)

type route struct {
	method, name string
	path         *regexp.Regexp
	needs        string // the permission, and the level; empty for a call made with no token
	do           handler
}

const id = `([0-9a-f]{40})`

func on(method, path, name, needs string, do handler) route {
	return route{method, name, regexp.MustCompile("^" + path + "$"), needs, do}
}

var repo = "/repos/" + regexp.QuoteMeta(Repository)

var routes = []route{
	on("POST", `/app-manifests/([^/]+)/conversions`, "conversion", "", conversion),
	on("GET", repo+`/installation`, "installation", "app", func(_ *GitHub, w http.ResponseWriter, _ *http.Request, _ []string) {
		reply(w, 200, map[string]any{"id": installationID, "app_slug": AppSlug})
	}),
	on("POST", `/app/installations/(\d+)/access_tokens`, "token", "app", accessToken),
	on("GET", repo, "repository", "metadata read", func(_ *GitHub, w http.ResponseWriter, _ *http.Request, _ []string) {
		reply(w, 200, map[string]any{"full_name": Repository, "default_branch": "main"})
	}),
	on("GET", repo+`/git/ref/((?:heads|tags)/.+)`, "ref", "contents read", getRef),
	on("PATCH", repo+`/git/refs/(heads/.+)`, "move branch", "contents write", moveRef),
	on("POST", repo+`/git/refs`, "create ref", "contents write", createRef),
	on("GET", repo+`/git/commits/`+id, "commit", "contents read", getCommit),
	on("POST", repo+`/git/commits`, "create commit", "contents write", createCommit),
	on("GET", repo+`/git/trees/`+id, "tree", "contents read", getTree),
	on("POST", repo+`/git/trees`, "create tree", "contents write", createTree),
	on("GET", repo+`/git/blobs/`+id, "blob", "contents read", getBlob),
	on("POST", repo+`/git/blobs`, "create blob", "contents write", createBlob),
	on("GET", repo+`/git/tags/`+id, "tag", "contents read", getTag),
	on("POST", repo+`/git/tags`, "create tag", "contents write", createTag),
	on("GET", repo+`/commits`, "commits", "contents read", listCommits),
	on("GET", repo+`/commits/`+id+`/statuses`, "statuses", "statuses read", listStatuses),
	on("GET", repo+`/compare/`+id+`\.\.\.(.+)`, "compare", "contents read", compare),
	on("GET", repo+`/contents/(.+)`, "contents", "contents read", getContents),
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func refuse(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"message": message, "documentation_url": "https://docs.github.com/rest", "status": strconv.Itoa(status)})
}

func (g *GitHub) serve(w http.ResponseWriter, r *http.Request) {
	for _, rt := range routes {
		part := rt.path.FindStringSubmatch(r.URL.Path)
		if part == nil || rt.method != r.Method {
			continue
		}
		g.mu.Lock()
		g.calls = append(g.calls, Call{rt.name, r.Method, r.URL.RequestURI()})
		h := g.hooks[rt.name]
		if h == nil {
			h = g.hooks["*"]
		}
		g.mu.Unlock()
		next := func(w http.ResponseWriter) {
			g.mu.Lock()
			defer g.mu.Unlock()
			if r.Header.Get("X-GitHub-Api-Version") != "2026-03-10" || r.Header.Get("User-Agent") == "" {
				refuse(w, 400, "Bad request")
				return
			}
			if status, message := g.allowed(rt.needs, r); status != 0 {
				refuse(w, status, message)
				return
			}
			rt.do(g, w, r, part[1:])
		}
		if h != nil {
			h(w, next)
			return
		}
		next(w)
		return
	}
	g.mu.Lock()
	g.calls = append(g.calls, Call{"unknown", r.Method, r.URL.RequestURI()})
	g.mu.Unlock()
	refuse(w, 404, "Not Found")
}

// allowed holds a call to its credential.
func (g *GitHub) allowed(needs string, r *http.Request) (int, string) {
	if needs == "" {
		return 0, ""
	}
	bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return 401, "Requires authentication"
	}
	if needs == "app" {
		if !g.assertion(bearer) {
			return 401, "A JSON web token could not be decoded"
		}
		return 0, ""
	}
	t, ok := g.tokens[bearer]
	if !ok || !g.Now().Before(t.ends) {
		return 401, "Bad credentials"
	}
	what, level, _ := strings.Cut(needs, " ")
	if have := t.permissions[what]; have != level && have != "write" {
		return 403, "Resource not accessible by integration"
	}
	return 0, ""
}

func (g *GitHub) assertion(jwt string) bool {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return false
	}
	var raw [3][]byte
	for i, p := range parts {
		var err error
		if raw[i], err = base64.RawURLEncoding.DecodeString(p); err != nil {
			return false
		}
	}
	var head struct{ Alg, Typ string }
	var claims struct {
		Iss      string
		Iat, Exp int64
	}
	if json.Unmarshal(raw[0], &head) != nil || json.Unmarshal(raw[1], &claims) != nil || head.Alg != "RS256" || claims.Iss != AppID {
		return false
	}
	now := g.Now().Unix()
	if claims.Iat > now || claims.Exp <= now || claims.Exp > now+600 {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	return rsa.VerifyPKCS1v15(&g.Key.PublicKey, crypto.SHA256, sum[:], raw[2]) == nil
}

func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if json.NewDecoder(r.Body).Decode(into) != nil {
		refuse(w, 400, "Problems parsing JSON")
		return false
	}
	return true
}

func conversion(g *GitHub, w http.ResponseWriter, _ *http.Request, part []string) {
	if !g.codes[part[0]] {
		refuse(w, 404, "Not Found")
		return
	}
	delete(g.codes, part[0])
	n, _ := strconv.Atoi(AppID)
	reply(w, 201, map[string]any{
		"id": n, "slug": AppSlug, "name": "example", "html_url": "https://github.com/apps/" + AppSlug, "pem": g.KeyPEM(),
		"webhook_secret": "WEBHOOK-PLANT-0001", "client_id": "Iv1.example", "client_secret": "CLIENT-PLANT-0001",
	})
}

func accessToken(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	var ask struct {
		Repositories []string
		Permissions  map[string]string
	}
	if part[0] != strconv.Itoa(installationID) {
		refuse(w, 404, "Not Found")
		return
	}
	if !read(w, r, &ask) {
		return
	}
	given := map[string]string{"metadata": "read"}
	for what, level := range ask.Permissions {
		if have := g.Granted[what]; have != level && have != "write" {
			refuse(w, 422, "The permissions requested are not granted to this installation.")
			return
		}
		given[what] = level
	}
	if len(ask.Permissions) == 0 {
		given = maps.Clone(g.Granted)
	}
	if _, name, _ := strings.Cut(Repository, "/"); len(ask.Repositories) > 0 && !slices.Equal(ask.Repositories, []string{name}) {
		refuse(w, 422, "There is at least one repository that does not exist or is not accessible to the parent installation.")
		return
	}
	text := "INSTALLATION-PLANT-" + rand.Text()
	t := token{g.Now().Add(time.Hour), given}
	g.tokens[text] = t
	reply(w, 201, map[string]any{"token": text, "expires_at": t.ends.UTC().Format(time.RFC3339), "permissions": given, "repository_selection": "selected"})
}

func refAnswer(g *GitHub, name string) map[string]any {
	kind := "commit"
	if _, ok := g.tags[g.refs[name]]; ok {
		kind = "tag"
	}
	return map[string]any{"ref": "refs/" + name, "object": map[string]string{"type": kind, "sha": g.refs[name]}}
}

func getRef(g *GitHub, w http.ResponseWriter, _ *http.Request, part []string) {
	if g.refs[part[0]] == "" {
		refuse(w, 404, "Not Found")
		return
	}
	reply(w, 200, refAnswer(g, part[0]))
}

func moveRef(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	var ask struct {
		SHA   string
		Force bool
	}
	if !read(w, r, &ask) {
		return
	}
	if _, ok := g.commits[ask.SHA]; !ok || g.refs[part[0]] == "" {
		refuse(w, 422, "Reference does not exist")
		return
	}
	if !ask.Force && !g.reaches(ask.SHA, g.refs[part[0]]) {
		refuse(w, 422, "Update is not a fast forward")
		return
	}
	g.refs[part[0]] = ask.SHA
	reply(w, 200, refAnswer(g, part[0]))
}

func createRef(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	var ask struct{ Ref, SHA string }
	if !read(w, r, &ask) {
		return
	}
	name, ok := strings.CutPrefix(ask.Ref, "refs/")
	_, commit := g.commits[ask.SHA]
	_, tagged := g.tags[ask.SHA]
	if !ok || !commit && !tagged || g.refs[name] != "" {
		refuse(w, 422, "Reference already exists")
		return
	}
	g.refs[name] = ask.SHA
	reply(w, 201, refAnswer(g, name))
}

func objects(list []string) []map[string]string {
	out := []map[string]string{}
	for _, sha := range list {
		out = append(out, map[string]string{"sha": sha})
	}
	return out
}

func commitAnswer(c Commit) map[string]any {
	return map[string]any{"sha": c.SHA, "message": c.Message, "tree": map[string]string{"sha": c.Tree}, "parents": objects(c.Parents)}
}

func getCommit(g *GitHub, w http.ResponseWriter, _ *http.Request, part []string) {
	c, ok := g.commits[part[0]]
	if !ok {
		refuse(w, 404, "Not Found")
		return
	}
	reply(w, 200, commitAnswer(c))
}

func createCommit(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	var ask struct {
		Message, Tree     string
		Parents           []string
		Author, Committer map[string]string
	}
	if !read(w, r, &ask) {
		return
	}
	known := g.trees[ask.Tree] != nil
	for _, p := range ask.Parents {
		_, ok := g.commits[p]
		known = known && ok
	}
	if !known {
		refuse(w, 422, "Tree SHA does not exist")
		return
	}
	sha := g.commit(Commit{Tree: ask.Tree, Message: ask.Message, Parents: ask.Parents, Named: ask.Author != nil || ask.Committer != nil})
	reply(w, 201, commitAnswer(g.commits[sha]))
}

func treeAnswer(g *GitHub, sha string, whole bool) map[string]any {
	list := []entry{}
	var walk func(sha, under string)
	walk = func(sha, under string) {
		for _, e := range g.trees[sha] {
			at := e.Path
			e.Path = under + e.Path
			list = append(list, e)
			if whole && e.Type == "tree" {
				walk(e.SHA, under+at+"/")
			}
		}
	}
	walk(sha, "")
	return map[string]any{"sha": sha, "tree": list, "truncated": false}
}

func getTree(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	if g.trees[part[0]] == nil {
		refuse(w, 404, "Not Found")
		return
	}
	reply(w, 200, treeAnswer(g, part[0], r.URL.Query().Get("recursive") != ""))
}

func createTree(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	var ask struct {
		Base string `json:"base_tree"`
		Tree []entry
	}
	if !read(w, r, &ask) {
		return
	}
	files := map[string]entry{}
	if ask.Base != "" {
		if g.trees[ask.Base] == nil {
			refuse(w, 422, "base_tree is not a valid tree oid")
			return
		}
		g.flat(ask.Base, "", files)
	}
	for _, e := range ask.Tree {
		blob, tree := g.blobs[e.SHA] != nil, g.trees[e.SHA] != nil
		if e.Type == "blob" && !blob || e.Type == "tree" && (!tree || e.Mode != "040000") || e.Type == "commit" {
			refuse(w, 422, "tree.sha "+e.SHA+" is not a valid "+e.Type)
			return
		}
		for path := range files {
			if path == e.Path || strings.HasPrefix(path, e.Path+"/") {
				delete(files, path)
			}
		}
		if e.Type == "tree" {
			g.flat(e.SHA, e.Path+"/", files)
		} else {
			files[e.Path] = e
		}
	}
	reply(w, 201, treeAnswer(g, g.nested(files), false))
}

func getBlob(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	body, ok := g.blobs[part[0]]
	if !ok {
		refuse(w, 404, "Not Found")
		return
	}
	raw(w, r, body)
}

// raw answers a file's bytes, for a caller that asked for them so.
func raw(w http.ResponseWriter, r *http.Request, body []byte) {
	if !strings.HasSuffix(r.Header.Get("Accept"), "raw+json") {
		reply(w, 200, map[string]any{"content": base64.StdEncoding.EncodeToString(body), "encoding": "base64", "size": len(body)})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.github.raw+json; charset=utf-8")
	_, _ = w.Write(body)
}

func createBlob(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	var ask struct{ Content, Encoding string }
	if !read(w, r, &ask) {
		return
	}
	body := []byte(ask.Content)
	if ask.Encoding == "base64" {
		var err error
		if body, err = base64.StdEncoding.DecodeString(ask.Content); err != nil {
			refuse(w, 422, "content is not valid Base64")
			return
		}
	}
	reply(w, 201, map[string]string{"sha": g.blob(body)})
}

func getTag(g *GitHub, w http.ResponseWriter, _ *http.Request, part []string) {
	t, ok := g.tags[part[0]]
	if !ok {
		refuse(w, 404, "Not Found")
		return
	}
	reply(w, 200, map[string]any{"tag": t.Name, "sha": part[0], "message": t.Message, "object": map[string]string{"type": "commit", "sha": t.Object}})
}

func createTag(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	var ask struct{ Tag, Message, Object, Type string }
	if !read(w, r, &ask) {
		return
	}
	if _, ok := g.commits[ask.Object]; !ok || ask.Type != "commit" {
		refuse(w, 422, "Object does not exist")
		return
	}
	t := tag{ask.Tag, ask.Message, ask.Object}
	id := objectID("tag", fmt.Append(nil, t))
	g.tags[id] = t
	reply(w, 201, map[string]any{"tag": t.Name, "sha": id, "message": t.Message, "object": map[string]string{"type": "commit", "sha": t.Object}})
}

// reaches reports whether from is to, or has it among its ancestors.
func (g *GitHub) reaches(from, to string) bool {
	if from == to {
		return true
	}
	return slices.ContainsFunc(g.commits[from].Parents, func(p string) bool { return g.reaches(p, to) })
}

func listCommits(g *GitHub, w http.ResponseWriter, r *http.Request, _ []string) {
	q := r.URL.Query()
	n, _ := strconv.Atoi(q.Get("per_page"))
	list := []map[string]any{}
	next := []string{q.Get("sha")}
	for len(next) > 0 && len(list) < n {
		c, ok := g.commits[next[0]]
		next = next[1:]
		if !ok {
			refuse(w, 404, "Not Found")
			return
		}
		list = append(list, map[string]any{"sha": c.SHA, "commit": commitAnswer(c), "parents": objects(c.Parents)})
		next = append(next, c.Parents...)
	}
	reply(w, 200, list)
}

func listStatuses(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	q := r.URL.Query()
	n, _ := strconv.Atoi(q.Get("per_page"))
	page, _ := strconv.Atoi(q.Get("page"))
	all := slices.Clone(g.statuses[part[0]])
	slices.Reverse(all)
	list := []map[string]any{}
	for _, s := range all[min(len(all), (page-1)*n):min(len(all), page*n)] {
		list = append(list, map[string]any{"context": s.Context, "state": s.State, "description": s.Description,
			"creator": map[string]string{"login": s.Login, "type": s.Type}})
	}
	reply(w, 200, list)
}

func compare(g *GitHub, w http.ResponseWriter, _ *http.Request, part []string) {
	base, head := part[0], g.refs["heads/"+part[1]]
	if _, ok := g.commits[base]; !ok || head == "" {
		refuse(w, 404, "Not Found")
		return
	}
	word := "diverged"
	switch {
	case base == head:
		word = "identical"
	case g.reaches(head, base):
		word = "ahead"
	case g.reaches(base, head):
		word = "behind"
	}
	reply(w, 200, map[string]any{"status": word, "commits": []any{}})
}

func getContents(g *GitHub, w http.ResponseWriter, r *http.Request, part []string) {
	at := g.refs["heads/"+r.URL.Query().Get("ref")]
	e, ok := g.flat(g.commits[at].Tree, "", map[string]entry{})[part[0]]
	if !ok {
		refuse(w, 404, "Not Found")
		return
	}
	raw(w, r, g.blobs[e.SHA])
}
