#!/bin/bash
set -e
cd /home/exedev/hn-randomizer

# Fetch latest from origin
git fetch origin main

# Check if there are new commits
LOCAL=$(git rev-parse HEAD)
REMOTE=$(git rev-parse origin/main)

if [ "$LOCAL" = "$REMOTE" ]; then
  exit 0
fi

echo "New commits detected ($LOCAL -> $REMOTE), deploying..."
git merge origin/main --ff-only
go build -o /home/exedev/srv ./cmd/srv/
sudo systemctl restart srv
echo "Deploy complete at $(date)"
