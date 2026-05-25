# Docker Lab Storage

This Docker lab demonstrates building Docker containers that use bind mounts
and volumes.  A simple Go web server that echoes back query parameters is used
for the demonstration.

## Docker Usage

The Dockerfile creates three images.  The development image provides an interactive
development environment by bind mounting the source directory into the container.  The 
builder image is used to build the application, and the production image provides a
production environment to deploy the application into.

### Development Container

The development container provides an interactive development environment.

```bash
# Build development image
docker build --target development --tag docker-lab-storage:dev .

# Run an interactive container with a bind mount for live development
docker run --interactive --tty --rm --volume "$(pwd)":/src --publish 8080:8080 docker-lab-storage:dev

# Inside the container, compile and run
go build -o /app/docker-lab-storage .
/app/docker-lab-storage
```

### Production Container

The production container is a minimal image with the compile binary from the builder
container.

```bash
# Build production image
docker build --target production --tag docker-lab-storage:prod .

# Create a volume for the logs
docker volume create docker-lab-storage-logs

# Run with volume for persistent logs
docker run --detach --publish 8080:8080 --volume docker-lab-storage-logs:/var/log docker-lab-storage:prod
```

## Commit Signature Verification

All commits from 2026-05-25 onward are signed using SSH keys backed by a YubiKey
FIDO2 hardware security key. Each signing operation requires physical presence
on the hardware device. Commits predating this policy are unsigned.

### Verifying commits locally

Configure Git to use the included trust files:

```bash
git config gpg.ssh.allowedSignersFile .allowed_signers
git config gpg.ssh.revocationFile .revoked_signers
```

Verify a specific commit:

```bash
git verify-commit <hash>
```

Verify the full log:

```bash
git log --show-signature
```

### Key rotation and revocation

The `.allowed_signers` file lists all currently trusted public keys. The
`.revoked_signers` file lists keys that must never be trusted, regardless of the
date of the commit they signed. Both files are updated and committed when keys
are added, rotated, or revoked.

In the event of a key compromise, the affected key will be removed from GitHub
and added to `.revoked_signers`. A signed notice commit will be pushed to this
repository identifying the old and new key fingerprints and the date from which
the old key must be considered untrusted.

Public keys for this account are discoverable at:
`https://github.com/snacksforus.keys`
