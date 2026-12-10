# Stage 1: Build the Go application using the official Go image
# AS builder assigns a name to this stage so it can be referenced later
FROM golang:latest AS builder

# Define the maintainer responsible for maintaining the Docker image
LABEL maintainer="Dayan"

# Identify the intended deployment environment for this image.
# This is metadata only and does not configure environment variables.
LABEL env="production"

# Enable Traefik to discover and manage the container through its Docker provider.
# This label is used for automatic service discovery and routing configuration.
# LABEL traefik.enable="true"

# Create and set /app as the working directory inside the image
WORKDIR /app

# Copy all files from the build context into the working directory,
# excluding files and directories defined in .dockerignore
COPY . .

# Compile the Go application:
# CGO_ENABLED=0 disables dependencies on C libraries through CGO
# -ldflags passes additional flags to the Go linker
# -s removes the symbol table and debug information
# -w disables DWARF debug information
# -o server defines the output binary name
# main.go is the source file to compile
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server main.go

# Stage 2: Create a minimal runtime image
# scratch is an empty base image without an operating system
# distribution, shell, package manager, or compiler
# FROM scratch

# Run the application using a non-root user with UID 1001
# This reduces privileges and follows the principle of least privilege
# USER 1001

# Copy only the compiled binary from the builder stage
# --from=builder references the stage named in the first FROM instruction
# /app/server is the source path in the builder stage
# /server is the destination path in the final image
#  COPY --from=builder /app/server /server

# Define the default command executed when the container starts
# Execute the compiled Go binary without requiring a shell
# CMD ["./server"]

# Define the main executable of the container using the exec form.
# Unlike CMD, ENTRYPOINT is not replaced by arguments passed to docker run.
# Instead, those arguments are appended to the executable as parameters.
# ENTRYPOINT can be explicitly overridden using the --entrypoint flag.
ENTRYPOINT ["./server"]
CMD ["8080"]