# Shared Maintainer Skills

Crabbox is maintained in [openclaw/agent-skills](https://github.com/openclaw/agent-skills).
Maintainers must install the shared skill before running Crabbox proof. The
catalog installer requires Node.js. Run this command from a retained checkout of
the catalog.

```sh
node scripts/install-skills.cjs crabbox
```

Use `--mode copy` when symlinks are unavailable. The installer skips existing
skill destinations. Review an existing entry before replacing it.

Read the complete installed `~/.agents/skills/crabbox/SKILL.md` and its required
references before use. Honor an alternate installation location configured by
the operator. If the skill is missing, report that prerequisite.

Repository test, platform, live-access, and approval rules still apply. Installing
a skill grants no credentials or authority to run remote or live operations.
Keep shared workflow changes in the catalog, rather than copying them here.

When editing source or proof scripts, follow the repository’s [source comment rules](../../AGENTS.md#source-comments).
