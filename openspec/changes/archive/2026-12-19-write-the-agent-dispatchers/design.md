# Design

The dispatcher keeps the `# c3po shim` marker so existing detection still skips it. The exec target is the k2so binary that wrote the dispatcher.

The bashrc hook matches `*/k2so/harness/sessions/*/bin/path.sh`. An older `*/c3po/harness/sessions/*/bin/path.sh` hook is replaced on install.
