#!/bin/sh
set -eu

docker build -t vesselflow-zxy-32 -f benzhi.Dockerfile .
