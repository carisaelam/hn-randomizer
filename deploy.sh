#!/bin/bash
set -e
cd /home/exedev/hn-randomizer
git pull
make deploy
echo "Deploy complete at $(date)"
