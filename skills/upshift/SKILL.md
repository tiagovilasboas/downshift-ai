---
name: upshift
description: Run one turn on the strong model when the last delivery failed. Typed by the user.
model: opus
disable-model-invocation: true
---

# Upshift

The last delivery did not solve the task. Fix it in this turn.

1. If this turn is not running on a stronger model than the one that did the work (your harness
   ignores the `model` field, or the current mode keeps the session model), say so in one line,
   ask the user to switch with the harness's model picker and type the command again, and stop.
2. Read what failed: the user's words below, the test output and the current diff.
3. Find the cause, fix it, and run the check that shows it is fixed.
4. Report in a few lines what was wrong and what you ran.

$ARGUMENTS
