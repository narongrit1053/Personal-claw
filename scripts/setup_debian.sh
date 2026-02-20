#!/bin/bash

# Standard Linux/Debian Setup Script for Gravity Claw (proot-distro compatible)
# Installs necessary dependencies for a Go-based agent environment

echo "Starting Gravity Claw Standard Linux Setup..."

# Update and upgrade packages
apt-get update -y
apt-get upgrade -y

# Install Core Dependencies
apt-get install -y \
  golang \
  git \
  sqlite3 \
  build-essential \
  curl \
  wget

# Install lightweight chromium for scraping
apt-get install -y chromium

# Ensure Go environment is set up
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin

if ! grep -q "export GOPATH=\$HOME/go" ~/.bashrc; then
    echo 'export GOPATH=$HOME/go' >> ~/.bashrc
    echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.bashrc
fi

echo "Setup Complete!"
echo "Go Version:"
go version

echo "Chromium Version:"
chromium --version || chromium-browser --version

echo "Please run: source ~/.bashrc"
