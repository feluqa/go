#!/usr/bin/env sh
# Prints the directory of the installed Feluqa Panels module.
set -eu

go list -m -f '{{.Dir}}' go.feluqa.numerimondes.com/panels
