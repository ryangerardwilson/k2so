# Change: Allow k2so fork from the super session

`k2so fork` refuses `super` before it looks up the peer. `tesseract fork super 1 agy` depends on that check succeeding.

## Outcome

`k2so fork super <position>` and `k2so fork super <position> <agent>` accept `super` as the session name. Every other refusal stays.

## Non-goals

No change to native fork, handoff, or confinement.
