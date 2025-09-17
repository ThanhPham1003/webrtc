#!/bin/bash

# Docker Hub configuration
DOCKERHUB_USERNAME="chithanh1999"
IMAGE_NAME="webrtc"
FULL_IMAGE_NAME="${DOCKERHUB_USERNAME}/${IMAGE_NAME}"

# Get version from git tag or use 'latest'
VERSION=${1:-latest}

echo "Building and pushing Docker image: ${FULL_IMAGE_NAME}:${VERSION}"

# Build the Docker image
echo "Building Docker image..."
docker build -f dockerfile-app -t ${FULL_IMAGE_NAME}:${VERSION} .

if [ $? -ne 0 ]; then
    echo "❌ Docker build failed!"
    exit 1
fi

echo "✅ Docker image built successfully!"

# Tag as latest if version is not latest
if [ "$VERSION" != "latest" ]; then
    echo "Tagging as latest..."
    docker tag ${FULL_IMAGE_NAME}:${VERSION} ${FULL_IMAGE_NAME}:latest
fi

# Login to Docker Hub (will prompt for credentials)
echo "Logging in to Docker Hub..."
docker login -u ${DOCKERHUB_USERNAME}

if [ $? -ne 0 ]; then
    echo "❌ Docker Hub login failed!"
    exit 1
fi

# Push the image
echo "Pushing image to Docker Hub..."
docker push ${FULL_IMAGE_NAME}:${VERSION}

if [ "$VERSION" != "latest" ]; then
    echo "Pushing latest tag..."
    docker push ${FULL_IMAGE_NAME}:latest
fi

if [ $? -eq 0 ]; then
    echo "✅ Successfully pushed ${FULL_IMAGE_NAME}:${VERSION} to Docker Hub!"
    echo "You can now pull it with: docker pull ${FULL_IMAGE_NAME}:${VERSION}"
else
    echo "❌ Failed to push image to Docker Hub!"
    exit 1
fi
