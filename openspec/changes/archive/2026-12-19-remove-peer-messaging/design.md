# Design

The messaging commands become unknown. The broker no longer serves send, inbox, read, watch, reply, tasks, or links. A root Session's broker answers only `whoami`.

Peer records stay, because tesseract still stamps panes and fork still names a peer. The sqlite message tables stay unused rather than being dropped in this change.

`k2so harness task` is not peer messaging. It stays.
