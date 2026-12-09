# Build-time argument used to define the Node.js version | wheel in the construction of the image
ARG NODE_VERSION=26.14.0

# Base image with the specified Node.js version
FROM node:${NODE_VERSION}
# alpine é uma imagem menor assim como slim
# FROM node:${NODE_VERSION}-alpine
# FROM node:${NODE_VERSION}-slim

# Update package lists, install Vim, and remove cached package lists to reduce image size
RUN apt-get update \
    && apt-get install -y vim \
    && rm -rf /var/lib/apt/list/*

# Environment variables available at build time and runtime | It runs during the container build process when we run `docker run`.
ENV PORT=3001
ENV MESSAGE="Hello Docker!"

# Set the working directory inside the image
WORKDIR /app

# Copy dependency manifest files to leverage Docker layer caching
COPY package*.json ./
# Install application dependencies
RUN npm install
# Copy application files into the working directory
COPY . .

# Create user
RUN useradd -m mynode
# Recursively change ownership of the application directory to the mynode user
RUN chown -R mynode /app
# The default user for the container is this user. 
USER mynode

# Check application health by sending an HTTP request every 10 seconds
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD [ "curl", "-f", "http://localhost:3001" ]

# Declare a volume for persistent application data
VOLUME ["/data"]

# It documents the port that exposes the application.
EXPOSE 3001

# Default command executed when the container starts
CMD ["node", "index.js"]