package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// label is the key every object the check creates carries, with the run's tag as its
// value: a run removes its own objects by the pair, and whatever any run left by the key.
const label = "deploysmoke.check"

// The check's network and its fixed addresses. The network is internal: it has no default
// route, so nothing on it reaches anything off it.
const (
	subnet      = "10.213.29.0/24"
	dbIP        = "10.213.29.10"
	recorderIP  = "10.213.29.11"
	migratorIP  = "10.213.29.12"
	instanceIP  = "10.213.29.13"
	probeIP     = "10.213.29.14"
	dbHost      = "db"
	consoleHost = "console.smoke.test"
)

// errCannotRun is a check that could not run at all: exit 2, not 1.
var errCannotRun = errors.New("the check cannot run")

func runCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	work := flags.String("work", "", "a directory Docker can bind-mount from, for the check's files (default: the system's temporary directory)")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: deploysmoke run [-work DIR] ROOT")
		return 2
	}
	c := &check{root: flags.Arg(0), out: stdout}
	err := c.run(ctx, *work)
	switch {
	case err == nil:
		fmt.Fprintln(stdout, "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3")
		return 0
	case errors.Is(err, errCannotRun):
		fmt.Fprintf(stdout, "deploy check could not run: %v\n", err)
		return 2
	default:
		fmt.Fprintf(stdout, "deploy check FAILED: %v\n", err)
		return 1
	}
}

type check struct {
	root string
	out  io.Writer
	dir  string   // the check's files: the cross-built binary, the certificate, resolv.conf
	tag  string   // this run's suffix for every name
	made []string // the images this run's builds made, oldest first
}

func (c *check) step(format string, a ...any) {
	fmt.Fprintf(c.out, "- "+format+"\n", a...)
}

func (c *check) name(part string) string { return "deploysmoke-" + c.tag + "-" + part }

// own is the label of this run's objects; anyRun matches every run's.
func (c *check) own() string { return label + "=" + c.tag }

const anyRun = label

// run is the whole check. Whatever happens, it removes what it created.
func (c *check) run(ctx context.Context, work string) (err error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("%w: no docker on the path", errCannotRun)
	}
	if _, _, err := docker(ctx, nil, "info", "--format", "{{.ServerVersion}}"); err != nil {
		return fmt.Errorf("%w: docker does not answer: %v", errCannotRun, err)
	}
	if _, err := os.Stat(filepath.Join(c.root, "Dockerfile")); err != nil {
		return fmt.Errorf("%w: %s holds no Dockerfile", errCannotRun, c.root)
	}
	// The tree's identity is read before the build, so what is compared is the tree as built.
	tree, err := treeIdentity(ctx, c.root)
	if err != nil {
		return err
	}
	c.tag = randomHex(4)
	c.removeLeftovers(ctx, anyRun)
	defer func() {
		c.removeLeftovers(context.WithoutCancel(ctx), c.own())
		c.removeMade(context.WithoutCancel(ctx))
	}()

	c.dir, err = os.MkdirTemp(work, "deploysmoke-")
	if err != nil {
		return fmt.Errorf("%w: %v", errCannotRun, err)
	}
	defer os.RemoveAll(c.dir)
	if err := c.prepare(ctx); err != nil {
		return err
	}

	release, planted := c.name("release"), c.name("planted")
	for _, b := range []struct{ image, arg string }{{release, ""}, {planted, "egressplant"}} {
		// --force-rm: without it, a step that fails leaves its container, which has no label.
		args := []string{"build", "--force-rm", "--label", c.own(), "-t", b.image}
		if b.arg != "" {
			args = append(args, "--build-arg", "EGRESS_PLANT="+b.arg)
		}
		steps, out, err := docker(ctx, nil, append(args, c.root)...)
		c.made = append(c.made, madeImages(steps)...)
		if err != nil {
			return fmt.Errorf("the image %s does not build: %v\n%s", b.image, err, tail(out, 30))
		}
		c.step("built %s", b.image)
	}

	if err := c.byteCheck(ctx, release, false); err != nil {
		return err
	}
	if err := c.byteCheck(ctx, planted, true); err != nil {
		return err
	}

	log, instanceLog, noRoute, err := c.deploy(ctx, release)
	if err != nil {
		return fmt.Errorf("release: %w", err)
	}
	if err := sameIdentity(instanceLog, tree); err != nil {
		return fmt.Errorf("release: %w", err)
	}
	c.step("release: the image's build identity is the tree's: %s", tree)
	if err := releaseVerdict(log, probeIP, noRoute); err != nil {
		return err
	}
	c.step("release: the recorder was shown recording, and nothing reached outside: no name, no connection, no packet without a route")

	log, _, noRoute, err = c.deploy(ctx, planted)
	if err != nil {
		return fmt.Errorf("planted: %w", err)
	}
	if err := plantedVerdict(log, instanceIP, probeIP, noRoute); err != nil {
		return err
	}
	c.step("planted: each of the three planted calls was caught, and the bare-address dial was counted (a no-route count of %d)", noRoute)
	return nil
}

// prepare cross-builds this command for Docker's architecture, so the recorder, the probe
// and the counters run as containers on the check's network, and writes Postgres's
// certificate and the resolv.conf that sends every name to the recorder.
func (c *check) prepare(ctx context.Context) error {
	arch, _, err := docker(ctx, nil, "version", "--format", "{{.Server.Arch}}")
	if err != nil {
		return fmt.Errorf("%w: docker's architecture: %v", errCannotRun, err)
	}
	arch = strings.TrimSpace(arch)
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", filepath.Join(c.dir, "deploysmoke"), "./cmd/deploysmoke")
	build.Dir = filepath.Join(c.root, "server")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch)
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: cross-building the recorder: %v\n%s", errCannotRun, err, out)
	}
	if err := writeCertificate(c.dir); err != nil {
		return fmt.Errorf("%w: %v", errCannotRun, err)
	}
	if err := os.WriteFile(filepath.Join(c.dir, "resolv.conf"), []byte("nameserver "+recorderIP+"\n"), 0o644); err != nil {
		return fmt.Errorf("%w: %v", errCannotRun, err)
	}
	c.step("cross-built the recorder for linux/%s", arch)
	return nil
}

// byteCheck copies /instance out of an image and checks its bytes for a planted host: a
// release holds none, and the planted image must, so the check is shown to find one. It
// is a check on the build argument, that the release was built with the plant file out,
// not on what the binary does: the runs below are that.
func (c *check) byteCheck(ctx context.Context, image string, wantPlant bool) error {
	box := c.name("bytes")
	if _, out, err := docker(ctx, nil, "create", "--label", c.own(), "--name", box, image); err != nil {
		return fmt.Errorf("creating a container of %s: %v\n%s", image, err, out)
	}
	defer docker(context.WithoutCancel(ctx), nil, "rm", "-f", "-v", box)
	dst := filepath.Join(c.dir, "instance-"+image)
	if _, out, err := docker(ctx, nil, "cp", box+":/instance", dst); err != nil {
		return fmt.Errorf("copying /instance out of %s: %v\n%s", image, err, out)
	}
	b, err := os.ReadFile(dst)
	if err != nil {
		return err
	}
	if got := holdsPlant(b); got != wantPlant {
		if wantPlant {
			return fmt.Errorf("the planted image's /instance holds no %s: the byte check finds nothing", plantMark)
		}
		return fmt.Errorf("the release image's /instance holds %s", plantMark)
	}
	if wantPlant {
		c.step("the byte check finds the plant in the planted image")
	} else {
		c.step("the release image's /instance holds no plant: it was built with the plant file out")
	}
	return nil
}

// deploy runs one image the way the setup guide's deploy runs it, on a fresh internal
// network with a fresh Postgres: the migrator to completion, then the instance, then the probe, which ends
// by showing the recorder recording. It returns the recorder's log, the instance's own log
// and the instance's count of packets sent with no route. On a failure it prints the end of every container's log.
func (c *check) deploy(ctx context.Context, image string) (log, instanceLog string, noRoute uint64, err error) {
	c.removeContainers(ctx, c.own())
	network := c.name("net")
	db, recorder, migrator, instance, prober := c.name("db"), c.name("recorder"), c.name("migrate"), c.name("instance"), c.name("probe")
	defer func() {
		if err != nil {
			for _, n := range []string{db, recorder, migrator, instance, prober} {
				stdout, stderr, _ := docker(context.WithoutCancel(ctx), nil, "logs", "--tail", "25", n)
				fmt.Fprintf(c.out, "--- the last lines of %s\n%s%s", n, stdout, stderr)
			}
		}
		c.removeContainers(context.WithoutCancel(ctx), c.own())
		docker(context.WithoutCancel(ctx), nil, "network", "rm", network)
	}()

	// A network that cannot be made (the subnet in use by another run or by the host) is
	// the check unable to run, not the product failing.
	if _, out, err := docker(ctx, nil, "network", "create", "--internal", "--subnet", subnet, "--label", c.own(), network); err != nil {
		return "", "", 0, fmt.Errorf("%w: creating the network: %v\n%s", errCannotRun, err, out)
	}
	internal, _, err := docker(ctx, nil, "network", "inspect", "--format", "{{.Internal}}", network)
	if err != nil {
		return "", "", 0, fmt.Errorf("inspecting the network: %v", err)
	}
	if strings.TrimSpace(internal) != "true" {
		return "", "", 0, fmt.Errorf("the network %s is not internal: it would have a route out, so the check refuses to run", network)
	}
	c.step("%s: an internal network, with no route out", image)

	password := randomHex(24)
	secret := randomHex(32)
	on := func(name, ip string) []string {
		return []string{"--label", c.own(), "--name", name, "--network", network, "--ip", ip}
	}
	// Names go to the recorder; only Postgres's name is in /etc/hosts.
	resolving := []string{"--add-host", dbHost + ":" + dbIP, "-v", filepath.Join(c.dir, "resolv.conf") + ":/etc/resolv.conf:ro"}
	tool := []string{"-v", filepath.Join(c.dir, "deploysmoke") + ":/deploysmoke:ro"}

	// Postgres with TLS: the official image refuses a key readable by others, so the
	// container copies the mounted pair into place before it starts the server.
	pgArgs := append([]string{"run", "-d"}, on(db, dbIP)...)
	pgArgs = append(pgArgs, "-e", "POSTGRES_PASSWORD", "-v", filepath.Join(c.dir, "tls")+":/tls:ro",
		"--entrypoint", "sh", postgresImage, "-c",
		"install -o postgres -g postgres -m 600 /tls/server.key /tmp/server.key && "+
			"install -o postgres -g postgres -m 644 /tls/server.crt /tmp/server.crt && "+
			"exec docker-entrypoint.sh postgres -c ssl=on -c ssl_cert_file=/tmp/server.crt -c ssl_key_file=/tmp/server.key")
	if _, out, err := docker(ctx, []string{"POSTGRES_PASSWORD=" + password}, pgArgs...); err != nil {
		return "", "", 0, fmt.Errorf("starting Postgres: %v\n%s", err, out)
	}
	if err := waitFor(ctx, 60*time.Second, func() error {
		_, _, err := docker(ctx, nil, "exec", db, "pg_isready", "-h", "127.0.0.1", "-U", "postgres")
		return err
	}); err != nil {
		return "", "", 0, errors.New("Postgres was not ready within 60 s")
	}
	c.step("%s: Postgres 18 ready, with TLS", image)

	recArgs := append([]string{"run", "-d"}, on(recorder, recorderIP)...)
	recArgs = append(recArgs, tool...)
	recArgs = append(recArgs, runtimeImage, "/deploysmoke", "watch", "-answer", recorderIP)
	if _, out, err := docker(ctx, nil, recArgs...); err != nil {
		return "", "", 0, fmt.Errorf("starting the recorder: %v\n%s", err, out)
	}
	var recorderErr string
	if err := waitFor(ctx, 20*time.Second, func() error {
		_, stderr, err := docker(ctx, nil, "logs", recorder)
		recorderErr = stderr
		if err == nil && strings.Contains(stderr, "watching") {
			return nil
		}
		return errors.New("not yet")
	}); err != nil {
		return "", "", 0, fmt.Errorf("the recorder did not start:\n%s", tail(recorderErr, 5))
	}

	superURL := (&url.URL{
		Scheme: "postgres", User: url.UserPassword("postgres", password), Host: dbHost + ":5432",
		Path: "/postgres", RawQuery: "sslmode=require",
	}).String()
	migArgs := append([]string{"run"}, on(migrator, migratorIP)...)
	migArgs = append(migArgs, resolving...)
	migArgs = append(migArgs, "-e", "DATABASE_URL", "-e", "INSTANCE_SECRET", image, "/migrate")
	_, migOut, err := docker(ctx, []string{"DATABASE_URL=" + superURL, "INSTANCE_SECRET=" + secret}, migArgs...)
	if err != nil {
		return "", "", 0, fmt.Errorf("the migrator did not exit 0: %v\n%s", err, tail(migOut, 20))
	}
	if !strings.Contains(migOut, "msg=migrated") {
		return "", "", 0, fmt.Errorf("the migrator exited 0 without logging migrated:\n%s", tail(migOut, 20))
	}
	c.step("%s: the migrator exited 0 having migrated", image)

	env := []string{
		"INSTANCE_DATABASE_URL=postgresql://" + dbHost + ":5432/postgres?sslmode=require",
		"INSTANCE_SECRET=" + secret,
		"INSTANCE_VENDOR_API_KEY=placeholder",
		"INSTANCE_CONSOLE_ORIGIN=https://" + consoleHost,
		"INSTANCE_OPERATOR_EMAIL=operator@smoke.test",
		"INSTANCE_MAIL_HOST=relay.smoke.test",
		"INSTANCE_MAIL_FROM=console@smoke.test",
	}
	insArgs := append([]string{"run", "-d"}, on(instance, instanceIP)...)
	insArgs = append(insArgs, resolving...)
	for _, e := range env {
		k, _, _ := strings.Cut(e, "=")
		insArgs = append(insArgs, "-e", k)
	}
	insArgs = append(insArgs, image)
	if _, out, err := docker(ctx, env, insArgs...); err != nil {
		return "", "", 0, fmt.Errorf("starting the instance: %v\n%s", err, out)
	}

	// The probe resolves names through the recorder too, for its canary.
	proArgs := append([]string{"run"}, on(prober, probeIP)...)
	proArgs = append(proArgs, resolving...)
	proArgs = append(proArgs, tool...)
	proArgs = append(proArgs, runtimeImage, "/deploysmoke", "probe", "-addr", instanceIP+":8080", "-host", consoleHost, "-recorder", recorderIP)
	probeOut, _, err := docker(ctx, nil, proArgs...)
	if err != nil {
		return "", "", 0, fmt.Errorf("the probe failed: %s", strings.TrimSpace(probeOut))
	}
	c.step("%s: ready within 120 s; the console's page served; no operator enrolled; the canary recorded", image)

	// The maintenance loop ticks every five seconds: wait for at least two ticks, so a call
	// on the schedule has been made. This is the check's window: start, the probe's
	// requests and two ticks. A call on a longer schedule or a later event is outside it,
	// and the story that adds one adds its plant.
	select {
	case <-ctx.Done():
		return "", "", 0, ctx.Err()
	case <-time.After(12 * time.Second):
	}

	// The instance's own count of packets sent with no route, read in its network namespace.
	cntArgs := []string{"run", "--rm", "--label", c.own(), "--name", c.name("counters"), "--network", "container:" + instance}
	cntArgs = append(cntArgs, tool...)
	cntArgs = append(cntArgs, runtimeImage, "/deploysmoke", "counters")
	cntOut, cntErr, err := docker(ctx, nil, cntArgs...)
	if err != nil {
		return "", "", 0, fmt.Errorf("reading the instance's counters: %v\n%s", err, cntErr)
	}
	if noRoute, err = parseCounter(cntOut); err != nil {
		return "", "", 0, err
	}

	// The recorder must still be running when its log is read: a recorder that exited
	// leaves a log that is silent from its exit, which is not a clean log.
	running, _, err := docker(ctx, nil, "inspect", "--format", "{{.State.Running}}", recorder)
	if err != nil || strings.TrimSpace(running) != "true" {
		return "", "", 0, fmt.Errorf("the recorder is not running at the end of the run (%q, %v)", strings.TrimSpace(running), err)
	}
	log, _, err = docker(ctx, nil, "logs", recorder)
	if err != nil {
		return "", "", 0, fmt.Errorf("reading the recorder: %v", err)
	}
	// The instance writes its log to standard error.
	_, instanceLog, err = docker(ctx, nil, "logs", instance)
	if err != nil {
		return "", "", 0, fmt.Errorf("reading the instance's log: %v", err)
	}
	return log, instanceLog, noRoute, nil
}

// removeContainers removes every container carrying the label filter, each with the
// unnamed volumes made for it: the Postgres image declares one, and "docker rm" without
// -v leaves it behind.
func (c *check) removeContainers(ctx context.Context, filter string) {
	ids, _, _ := docker(ctx, nil, "ps", "-aq", "--filter", "label="+filter)
	if f := strings.Fields(ids); len(f) > 0 {
		docker(ctx, nil, append([]string{"rm", "-f", "-v"}, f...)...)
	}
}

// removeLeftovers removes every container, network and image carrying the label filter:
// this run's own at its end, and whatever any run left at its start.
func (c *check) removeLeftovers(ctx context.Context, filter string) {
	c.removeContainers(ctx, filter)
	if ids, _, _ := docker(ctx, nil, "network", "ls", "-q", "--filter", "label="+filter); len(strings.Fields(ids)) > 0 {
		docker(ctx, nil, append([]string{"network", "rm"}, strings.Fields(ids)...)...)
	}
	if ids, _, _ := docker(ctx, nil, "images", "-q", "--filter", "label="+filter); len(strings.Fields(ids)) > 0 {
		docker(ctx, nil, append([]string{"rmi", "-f"}, strings.Fields(ids)...)...)
	}
}

// madeImages reads the images a build made from its output, oldest first. Docker's builder
// without BuildKit prints one line per step that names the step's image, and leaves an
// earlier stage's images behind untagged and without the build's label. A FROM step's image
// is the base and a cached step's is an earlier build's: neither was made here. BuildKit
// prints no such line and leaves no such image, so for it the list is empty.
func madeImages(steps string) []string {
	var made []string
	ours := false
	for _, line := range strings.Split(steps, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "Step ") {
			_, instruction, _ := strings.Cut(line, " : ")
			ours = !strings.HasPrefix(strings.ToUpper(instruction), "FROM ")
			continue
		}
		rest, ok := strings.CutPrefix(line, " ---> ")
		if !ok {
			continue
		}
		if rest == "Using cache" {
			ours = false
			continue
		}
		if ours && isImageID(rest) {
			made = append(made, rest)
		}
	}
	return made
}

func isImageID(s string) bool {
	if len(s) != 12 {
		return false
	}
	return strings.Trim(s, "0123456789abcdef") == ""
}

// removeMade removes the images this run's builds made, newest first, since an image
// cannot go before the ones built on it. Most are gone with the two tagged images by now.
// It does not force: an image that another build or container has come to use stays.
func (c *check) removeMade(ctx context.Context) {
	var left []string
	for i := len(c.made) - 1; i >= 0; i-- {
		id := c.made[i]
		if _, _, err := docker(ctx, nil, "image", "inspect", id); err != nil {
			continue // already gone
		}
		if _, _, err := docker(ctx, nil, "rmi", id); err != nil {
			left = append(left, id)
		}
	}
	if len(left) > 0 {
		c.step("left %d image(s) of this run's builds, in use elsewhere: %s", len(left), strings.Join(left, " "))
	}
}

// docker runs one docker command. A value that must not be printed goes in env, and the
// command line names it by its key only.
func docker(ctx context.Context, env []string, args ...string) (stdout, stderr string, err error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Env = append(os.Environ(), env...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return o.String(), e.String(), err
}

func waitFor(ctx context.Context, bound time.Duration, try func() error) error {
	deadline := time.Now().Add(bound)
	for {
		err := try()
		if err == nil {
			return nil
		}
		if !time.Now().Before(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n") + "\n"
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// writeCertificate writes a self-signed certificate and its key for Postgres under
// dir/tls. The clients use sslmode=require, which encrypts and does not verify, as the
// setup guide's deploy has them do.
func writeCertificate(dir string) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: dbHost},
		DNSNames:     []string{dbHost},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	tls := filepath.Join(dir, "tls")
	if err := os.MkdirAll(tls, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tls, "server.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return err
	}
	// Readable by the container's root, which installs it as postgres's own, mode 600.
	return os.WriteFile(filepath.Join(tls, "server.key"), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o644)
}
