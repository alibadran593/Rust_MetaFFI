#!/usr/bin/env bash
set -e

export LD_LIBRARY_PATH=/usr/local/metaffi/openjdk:/usr/local/metaffi:$(pwd):$LD_LIBRARY_PATH

CP=/usr/local/metaffi/openjdk/metaffi.api.jar:/usr/local/metaffi/openjdk/xllr.openjdk.bridge.jar:.

# 1) Compile (rebuild rust_test.class every time)
javac -cp "$CP" rust_test.java

# 2) Run
java \
  -cp "$CP" \
  -Djava.library.path=/usr/local/metaffi/openjdk:/usr/local/metaffi \
  rust_test
