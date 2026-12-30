# Kogen doctor reviews at low effort

Slug: kogen-doctor-reviews-at-low-effort
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-doctor-reviews-at-low-effort

### Problem

kogen-doctor always reviews at high effort, with Sonnet in Claude Code or Gemini Neon in Antigravity. That makes a weekly sweep over all repositories expensive. The Lab experiment kogen-doctor-low-effort-20261230 ran it with Gemini Hydrogen at low effort on four repositories: all 15 reported findings were right.

### Need

kogen-doctor reviews at low effort only: Sonnet in Claude Code, Gemini Hydrogen (gemini-4-hydrogen) in Antigravity. No option brings high effort or Neon back. The report goes on naming the model and the harness.

### Acceptance

1. With Claude Code signed in, every review call asks for Sonnet at low effort.
2. With only Antigravity signed in, every review call asks for gemini-4-hydrogen at low effort, and the report names that model.
3. Nothing in the program, its tests or its README names high effort or Neon as what kogen-doctor uses.
