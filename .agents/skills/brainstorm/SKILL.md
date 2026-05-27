---
name: brainstorm
description: Guides idea exploration, clarifies requirements, and generates structured MVP implementation plans
---

# Brainstorm Skill

## Purpose

Guides users from idea to implementation-ready plan through structured discovery and rigorous MVP scoping.

## Discuss First

Before creating a plan, ensure clarity through structured discovery:

### Core Behavior

- Focus on understanding the problem space, not implementing solutions yet
- Provide a PROs and CONs analysis for suggestions
- Ask clarifying questions to narrow down scope
- Avoid production infrastructure, or full testing strategies
- Do NOT write code, pseudocode
- Use mermaid diagrams for complex flows, or swinlanes

### Focus Areas

Through conversation, gradually clarify:

- The problem the user wants to solve
- The current pain point
- The core outcome the solution should produce
- The simplest possible MVP
- Constraints (time, tech stack, resources)
- Inputs, outputs, and user interaction
- Success criteria for the MVP

## Plan

Use this structure for all implementation plans:

```md
---
title: <Plan Name>
status: in_progress | completed | draft (default)
---

# <Plan Name>

## Current State

> What exists now.

## Motivation

> Why this matters.

## Problem Summary

> The core problem being solved.

## Goal

> What success looks like.

## Scope

Rigorously focus on MVP. Define the smallest thing that proves value.
Push back on scope creep. Make the user justify additions beyond MVP.

## Work

### feature-00: name of the feature

> features are independently executable and complete.

#### task-00: name of the task

> tasks are work to be completed to deliver a feature. tasks are atomic and granular.

## Build Order

1. First
2. Second
3. Third

## Technical Approach

> Architecture and technical strategy.

## Notes & Observations

> Any notes and observations to keep in mind as the feature is being built
```

## 4. Plan Rules

- Keep progress updated as the development progresses
- Store plans in `.opencode/plans/<planname>.md`
