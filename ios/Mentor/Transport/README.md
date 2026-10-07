# Dev configuration

The client needs two values, and **neither is committed**:

| Setting | What it is |
|---|---|
| `MENTOR_SERVER_URL` | Where the server is — `http://<your-mac>:8080` in dev |
| `MENTOR_DEV_MEMBER_ID` | The seeded dev member identifier |

Both reach the app through `Info.plist`, substituted from build settings, and both are
empty unless your machine supplies them. An empty value is a legitimate state: the app
runs, the session surface works, and no turn is claimed to have been delivered. There is
no compiled-in default server address, because a compiled-in default is how a development
address ends up in a shipped build.

## Why the member identifier is not in the repository

It grants nothing. The rule is absolute that a shared secret
is unacceptable at any point, and this is not one — it is not checked against anything and
possession of it confers no access that possession of any other string would not. Real
authentication is a magic link created at Stripe checkout, and it is Epic 3.

It stays out of the repository anyway, because it names a row in a database holding
GDPR Article 9 special-category health data. An identifier for such a row
does not belong in version control even when the row is the owner's own, and the policy
sets the posture for the machines that hold it.

## Setting them

**Either** create `ios/Local.xcconfig` — gitignored, never committed:

```
MENTOR_SERVER_URL = http://your-mac.local:8080
MENTOR_DEV_MEMBER_ID = your-seeded-member-id
```

**Name the Mac, do not number it.** `scutil --get LocalHostName` gives the name macOS
advertises over Bonjour, and `<that>.local` follows the machine across DHCP leases, networks
and reboots. A LAN address does not: the router changes it without warning, and an app built
against a stale one fails in exactly the way a broken app does — the microphone opens, the
turn is captured and sent, and nothing ever comes back. That cost a device pass once, and
the symptom pointed at the code rather than the lease.

Note the `//` has to be broken up in an xcconfig file, where it starts a comment. Write
`http:/$()/your-mac.local:8080`.

`Dev.xcconfig` is already wired in as the project's base configuration and includes
`Local.xcconfig` optionally, so there is nothing to set up in Xcode — a plain Cmd-R picks
the values up. A checkout without `Local.xcconfig` still builds; the server URL is simply
empty, which the client treats as a legitimate state.

**Or** pass them on the command line:

```
xcodebuild -project Mentor.xcodeproj -scheme Mentor \
  MENTOR_SERVER_URL=http://your-mac.local:8080 \
  MENTOR_DEV_MEMBER_ID=your-seeded-member-id
```

The environment is also read first at runtime, which is how Xcode's scheme supplies them
when you are running from the IDE — but note the scheme in `xcshareddata` **is** committed,
so do not put values there.

## Seeding the member

On the server side:

```
INSTANCE_DEV_MEMBER_ID=your-seeded-member-id go run ./cmd/seed-dev-member
```

## The server must be reachable from the phone

`127.0.0.1` is the phone, not the Mac. Use the Mac's Bonjour name (above) and bind the
server to every interface so the phone can reach it:

```
INSTANCE_ADDR=0.0.0.0:8080 go run ./cmd/instance
```

`NSAllowsLocalNetworking` in `Info.plist` is what permits the un-TLS'd local hop, and it
is the narrowest exception that makes this work — arbitrary loads stay forbidden, so
the encryption-in-transit requirement for anything non-local is untouched.
