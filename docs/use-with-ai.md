---
sidebar_position: 10
description: Ask an AI assistant about Pedantigo, or install the Pedantigo skill so your coding agent uses it correctly.
---

import AskAiRow from '@site/src/components/AskAiRow';
import SkillInstall from '@site/src/components/SkillInstall';

# Use Pedantigo with AI

Two things help when an AI is part of how you work: asking an assistant about Pedantigo, and giving your coding agent the Pedantigo skill.

## Ask an AI about Pedantigo

Each button opens the assistant with a ready-made question. The question points it at the [llms.txt](https://pedantigo.dev/llms.txt) index and the [benchmark results](./benchmarks), and asks it to explain what Pedantigo is, what you can build with it, how it compares with other Go validation libraries, and how to start.

<AskAiRow />

## Install the skill

Pedantigo v2 reads the same `validate` struct tag as go-playground/validator, so a coding agent trained on that library writes rules that look right and behave differently. The most common case is `required`: in Pedantigo it means the JSON key was present, so a key holding `""`, `0` or `false` passes.

The skill gives your agent Pedantigo's own model before it writes or reviews any tag. It covers a setup flow for a project that does not use Pedantigo yet, a review flow for one that does, where Pedantigo fits, choosing constraints, error handling, and the Echo binder.

<SkillInstall />

Run the command from your project. It installs the skill into the current project, and `-g` installs it for all your projects. The skill lives in the [Pedantigo/skills](https://github.com/Pedantigo/skills) repository, where the README lists how to copy it by hand.

## Prompts for your agent

Open your Go project in your agent and paste one of these. Each one asks the agent to suggest installing the skill first, and falls back to reading the skill file when it cannot install it.

### Find where Pedantigo can be used

```text
I want to find where Pedantigo (https://pedantigo.dev) can be used in this Go project.

First, suggest that I install the Pedantigo skill by running
`npx skills add Pedantigo/skills`, and wait for my answer. If I decline, or you
cannot run commands, read
https://raw.githubusercontent.com/Pedantigo/skills/main/skills/using-pedantigo/SKILL.md
and follow it instead.

Then look through this project and find every place that accepts untrusted
data: HTTP request bodies, config files, queue messages, and LLM or tool
output. For each one, tell me what validates it today and whether Pedantigo
would be a good fit, with the file and line. Say where another approach is the
better choice. Do not change any code.
```

### Review existing Pedantigo usage

```text
I want to review how this Go project uses Pedantigo (https://pedantigo.dev).

First, suggest that I install the Pedantigo skill by running
`npx skills add Pedantigo/skills`, and wait for my answer. If I decline, or you
cannot run commands, read
https://raw.githubusercontent.com/Pedantigo/skills/main/skills/using-pedantigo/SKILL.md
and follow it instead.

Then, for each struct with a validate tag, check that every rule means what the
author intended, especially `required` (key present, not non-empty), which
function parses the data, and how errors reach the caller. Report findings
grouped by file with the file and line, and say what the one-line fix is. Do
not change any code.
```

## Pedantigo docs for AI tools

The full documentation is available as plain text for AI tools: the [llms.txt](https://pedantigo.dev/llms.txt) index and the whole site in one file, [llms-full.txt](https://pedantigo.dev/llms-full.txt).
