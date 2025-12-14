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

