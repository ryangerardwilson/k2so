# Design

The session name lives in tesseract. k2so treats a pane as the operator's when tesseract reports kind `super`, and it opens that pane's peer with `--super`.

Stored peer kind `root` is rewritten to `super` in a new migration that rebuilds `harness_peer`, because the check constraint cannot be altered. Session triggers that allow a top-level Session to name a root peer are made again for `super`.

`C3PO_ROOT_BROKER` stays readable so an agent already running in the old session can still reach its broker until that session is restarted.
