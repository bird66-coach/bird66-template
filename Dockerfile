# The instance's image: both binaries on a distroless base, every base pinned by digest.
#
# The build context is the repository's root, less what .dockerignore names: every tracked
# file outside content/. The first stage computes the build identity over it, and the second
# compiles only server/ and pack/, so a change anywhere else rebuilds no package. The
# identity is never a build argument: a platform hands its variables to any the file declares.
#
# Nothing is fetched but Go modules, which go.sum pins, and the web build and the pack are
# the committed copies the binaries embed, so no Node runs here. The setup guide
# (docs/setup-guide.md) records how an operator's Railway project runs this image.

FROM golang:1.26.8-trixie@sha256:f9ba8b46015c33f916fbd7120a2a105dd4b8e77d739ec0642a659ac4f4efae24 AS identity

# The build identity: the SHA-256 over the hashes of every tracked file outside content/, by
# the script CI runs. The deploy check holds this answer to CI's.
COPY . /tree
RUN bash /tree/ci/build-identity.sh walk > /identity \
 && test "$(wc -c < /identity)" -eq 65 && grep -Eqx '[0-9a-f]{64}' /identity

FROM golang:1.26.8-trixie@sha256:f9ba8b46015c33f916fbd7120a2a105dd4b8e77d739ec0642a659ac4f4efae24 AS build

ENV GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS=-mod=readonly

WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download && go mod verify

COPY server/ ./
COPY pack/ /src/pack/

# The embedded pack must be the root pack, byte for byte, as its test holds in CI.
RUN diff -r /src/pack /src/server/adapters/pack/pack

# Empty in a release. The deploy check's planted image sets it to egressplant, the one
# value it may carry: any other stops the build.
ARG EGRESS_PLANT=
RUN test -z "$EGRESS_PLANT" || test "$EGRESS_PLANT" = egressplant
RUN go build -trimpath -tags "$EGRESS_PLANT" -o /out/instance ./cmd/instance \
 && go build -trimpath -tags "$EGRESS_PLANT" -o /out/migrate ./cmd/migrate

# The instance again, over the first, with the identity linked in. Every package is already
# in this stage's build cache, so this only links: with the identity above the first build,
# any change to the tree would recompile everything.
COPY --from=identity /identity /identity
RUN identity="$(cat /identity)" \
 && go build -trimpath -tags "$EGRESS_PLANT" -ldflags "-X main.buildIdentity=$identity" -o /out/instance ./cmd/instance

FROM gcr.io/distroless/static-debian13:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3

COPY --from=build /out/instance /out/migrate /

# Every address, IPv4 and IPv6; the platform's PORT names the same port.
ENV INSTANCE_ADDR=:8080
EXPOSE 8080

# No ENTRYPOINT: a platform's start command, /migrate on the migrator, replaces this whole.
CMD ["/instance"]
