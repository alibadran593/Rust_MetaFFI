#!/usr/bin/env bash
set -e

# Make sure MetaFFI core runtime can be found
export LD_LIBRARY_PATH=/usr/local/metaffi:${LD_LIBRARY_PATH}

./call_from_c
