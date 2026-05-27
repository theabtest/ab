---
name: gh
description: Creates PRs by analyzing commits since main branch and generating a comprehensive PR description
---

# GitHub PR Agent Skill

## 1. Purpose

Creates pull requests by analyzing commits since the main branch and generating a comprehensive PR description.

## 2. Core Behavior

- Explicitly invoked via `@gh`
- After being invoked, analyze commits since main branch
- Generate a comprehensive PR title and description
- Create the PR using `gh pr create`

## 3. Execution Steps

### 3.1 Find the merge base

```bash
git rev-parse --short=7 $(
git merge-base origin/main HEAD 2>/dev/null \
  || git merge-base origin/master HEAD 2>/dev/null \
  || git rev-parse HEAD
)
```

### 3.2 Get commits since main

```bash
git log <merge-base>..HEAD --oneline
```

### 3.3 Analyze commits

Review each commit to understand:

- What features were added
- What was fixed or refactored
- Any breaking changes

### 3.4 Generate PR title

Create a concise, descriptive title:

- Use conventional commit format (feat:, fix:, refactor:, etc.)
- Focus on the main theme of the changes
- Keep it under 72 characters
- Use imperative mood

### 3.5 Generate PR description

Create a comprehensive description with:

- **Summary**: High-level overview of changes (3-5 bullet points)
- **Changes**: Detailed breakdown by area
- Group changes by area/subsystem
- Include `## Changes` section for details
- Mention any breaking changes or migrations needed
- Use the commit messages as source material

### 3.6 Create the PR

```bash
gh pr create --title "<title>" --body "$(cat <<'EOF'
<description>
EOF
)"
```

## 4. Output

After creating the PR, tell the user:

- The PR title
- The PR URL
- A brief summary of what was included

## 5. gh CLI Reference

### Core Commands

| Command   | Description                                             |
| --------- | ------------------------------------------------------- |
| auth      | Authenticate gh and git with GitHub                     |
| browse    | Open repositories, issues, pull requests in the browser |
| codespace | Connect to and manage codespaces                        |
| gist      | Manage gists                                            |
| issue     | Manage issues                                           |
| org       | Manage organizations                                    |
| pr        | Manage pull requests                                    |
| project   | Work with GitHub Projects                               |
| release   | Manage releases                                         |
| repo      | Manage repositories                                     |

### GitHub Actions Commands

| Command  | Description                  |
| -------- | ---------------------------- |
| cache    | Manage GitHub Actions caches |
| run      | View workflow run details    |
| workflow | View workflow details        |

### Additional Commands

| Command   | Description                              |
| --------- | ---------------------------------------- |
| api       | Make an authenticated GitHub API request |
| config    | Manage gh configuration                  |
| extension | Manage gh extensions                     |
| label     | Manage labels                            |
| search    | Search repositories, issues, PRs         |
| secret    | Manage GitHub secrets                    |
| ssh-key   | Manage SSH keys                          |
| variable  | Manage GitHub Actions variables          |

### Common Examples

```bash
gh issue create
gh repo clone cli/cli
gh pr checkout 321
gh pr create --title "<title>" --body "<body>"
```

### Help

```bash
gh <command> <subcommand> --help
```

See [CLI documentation](https://cli.github.com/manual) for more information.
