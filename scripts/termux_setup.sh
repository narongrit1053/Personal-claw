#!/data/data/com.termux/files/usr/bin/bash

# Termux Setup Script for Gravity Claw
# Installs necessary dependencies for a Go-based agent environment

echo "Starting Gravity Claw Termux Setup..."

# Update and upgrade packages
pkg update -y
pkg upgrade -y

# Install Core Dependencies
pkg install -y \
  golang \
  git \
  sqlite \
  build-essential \
  curl \
  wget

# Install web scraping dependencies (minimal Chromium for Playwright)
# Note: Full playwright browsers don't work natively in Termux,
# we install a lightweight chromium.
pkg install -y chromium

# Ensure Go environment is set up
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.bashrc

echo "Setup Complete!"
echo "Go Version:"
go version

echo "Chromium Version:"
chromium --version

echo "Please run: source ~/.bashrc"
