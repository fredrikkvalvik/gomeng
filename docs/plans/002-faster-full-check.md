# 002: Faster full check

`check:full` took 22 s, nearly all of it in three slow script tests.

- Memory test: 5 reloads instead of 20, with the limit scaled to match (1 MB per reload).
- Reload test: wait for the compiler error in the log instead of a fixed 2 s.
- Endless loop: lower the interpreter's step limit from 1 billion to 250 million, about 0.5 s.

## Outcome

Built 2026-12-27: 22 s became 10 s. An endless loop now stops after 0.5 s.
