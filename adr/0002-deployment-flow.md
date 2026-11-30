# ADR-0002: Deployment Flow - GitLab to GitHub

## Status

**Proposed**

## Context

Numspot develops the Packer plugin internally on a private GitLab instance. However, for end users to install the plugin via `packer init`, it must be published on GitHub with proper release artifacts.

### Requirements

1. **Automated releases** - No manual steps required for publishing
2. **Cross-platform binaries** - darwin, linux, windows (amd64, arm64)
3. **GPG signed releases** - For trust and verification
4. **Individual attribution** - Preserve author information from GitLab
5. **Security** - Secrets never committed to code

### Constraints

- Packer plugins require GitHub releases for `packer init` compatibility
- Numspot team works on internal GitLab (`gitlab.tooling.cloudgouv-eu-west-1.numspot.internal`)
- Must follow same pattern as existing `terraform-provider-numspot`

---

## Decision

Implement a **GitLab CI → GitHub Actions** pipeline with the following flow:

```
Developer → GitLab (MR/Tag) → GitLab CI → push_to_github → GitHub → GitHub Actions → Release
```

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         DEVELOPMENT                              │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   Developer ──▶ GitLab (Internal) ──▶ CI/CD Pipeline            │
│                    │                                              │
│                    │ On tag (v*.*.*)                              │
│                    ▼                                              │
│            ┌──────────────┐                                       │
│            │push_to_github│ ──────────────────────┐              │
│            └──────────────┘                       │              │
│                                                   │              │
└───────────────────────────────────────────────────│──────────────┘
                                                    │
                                                    │ git push + tag
                                                    ▼
┌─────────────────────────────────────────────────────────────────┐
│                          RELEASE                                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   GitHub (Public) ◀── git push                                  │
│        │                                                         │
│        │ Tag received (v*.*.*)                                   │
│        ▼                                                         │
│   ┌──────────────────┐                                           │
│   │ release.yml      │                                           │
│   │ (GitHub Actions) │                                           │
│   └────────┬─────────┘                                           │
│            │                                                     │
│            │ goreleaser                                          │
│            ▼                                                     │
│   ┌──────────────────┐                                           │
│   │ GitHub Release   │                                           │
│   │ + Binaries       │                                           │
│   │ + SHA256SUMS     │                                           │
│   │ (GPG signed)     │                                           │
│   └──────────────────┘                                           │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Author Attribution

When a developer pushes a tag on GitLab, the commit author on GitHub is preserved:

```
┌─────────────────────────────────────────────────────────────────┐
│                   AUTHOR ATTRIBUTION                             │
└─────────────────────────────────────────────────────────────────┘

GitLab                                            GitHub
────────                                          ──────

Alice pushes tag                                   
      │                                            
      │ git tag v1.0.0                             
      ▼                                            
┌──────────────────┐                               
│ $GITLAB_USER_    │                               
│ EMAIL = alice@   │                               
│ numspot.com      │──────────────────────────────▶
└──────────────────┘                               
                                                   GitHub commit:
                                                   author.email = alice@numspot.com
                                                          │
                                                          ▼
                                              ┌───────────────────────┐
                                              │ Email linked to       │
                                              │ GitHub account?       │
                                              └───────────┬───────────┘
                                                          │
                                           ┌──────────────┴──────────────┐
                                           │                             │
                                           ▼                             ▼
                                          YES                           NO
                                           │                             │
                                           ▼                             ▼
                              GitHub shows:                    GitHub shows:
                          "alice-numspot"                    "root"
                           (with avatar)                      (no avatar)
```

The `$GITLAB_USER_EMAIL` variable contains the email of whoever pushed the tag. GitHub matches this email to GitHub accounts to display the correct author.

---

## Security Model

```
┌─────────────────────────────────┐   ┌─────────────────────────────┐
│        GITLAB CI                │   │        GITHUB ACTIONS        │
├─────────────────────────────────┤   ├─────────────────────────────┤
│                                 │   │                             │
│  CI Variables:                  │   │  Secrets:                   │
│  ┌─────────────────────────┐    │   │  ┌─────────────────────┐    │
│  │ GITHUB_DEPLOY_KEY       │    │   │  │ GPG_PRIVATE_KEY     │    │
│  │ (SSH private key)       │    │   │  │ (ASCII-armored)     │    │
│  │                         │    │   │  │                     │    │
│  │ Used for:               │    │   │  │ Used for:           │    │
│  │ - git push to GitHub    │    │   │  │ - Sign releases     │    │
│  └─────────────────────────┘    │   │  │ - Sign SHA256SUMS   │    │
│                                 │   │  └─────────────────────┘    │
│                                 │   │                             │
│                                 │   │  ┌─────────────────────┐    │
│                                 │   │  │ PASSPHRASE          │    │
│                                 │   │  │                     │    │
│                                 │   │  │ Used for:           │    │
│                                 │   │  │ - Unlock GPG key    │    │
│                                 │   │  └─────────────────────┘    │
│                                 │   │                             │
│                                 │   │  ┌─────────────────────┐    │
│                                 │   │  │ GITHUB_TOKEN        │    │
│                                 │   │  │ (auto-generated)    │    │
│                                 │   │  └─────────────────────┘    │
└─────────────────────────────────┘   └─────────────────────────────┘

         │                                        │
         │ SSH key                                │ GPG key
         │ (deploy only)                          │ (signing only)
         ▼                                        ▼

┌─────────────────────────────────────────────────────────────────┐
│                         PRINCIPLE                                │
│                                                                  │
│  - SSH key can ONLY push to GitHub (no read, no admin)          │
│  - GPG key can ONLY sign releases (no push access)              │
│  - Secrets separated by platform (least privilege)              │
│  - No credentials in code repository                             │
└─────────────────────────────────────────────────────────────────┘
```

### Secret Locations

| Secret | Location | Purpose |
|--------|----------|---------|
| `GITHUB_DEPLOY_KEY` | GitLab CI Variables | SSH key for git push to GitHub |
| `GPG_PRIVATE_KEY` | GitHub Secrets | Signing release artifacts |
| `PASSPHRASE` | GitHub Secrets | GPG key passphrase |
| `GITHUB_TOKEN` | GitHub (auto) | API access for release creation |

### Security Principles

1. **Least Privilege**: SSH key is a deploy key with only write access to one repository
2. **Separation of Concerns**: SSH for push, GPG for signing - never both in one place
3. **No Secrets in Code**: All credentials stored in CI/Secrets management
4. **Rotatable**: Both SSH key and GPG key can be rotated independently

---

## Files Involved

| File | Location | Purpose |
|------|----------|---------|
| `.gitlab-ci.yml` | GitLab | CI/CD pipeline + push_to_github job |
| `.goreleaser.yml` | GitLab → GitHub | Cross-compile configuration |
| `.github/workflows/release.yml` | GitLab → GitHub | GitHub Actions release workflow |

### Files NOT Synced to GitHub

These files remain internal only:
- `.gitlab-ci.yml`
- `gl-code-quality-report.json`
- Internal test fixtures
- `GNUmakefile`

---

## Release Process

### Step 1: Development

```bash
# Work on GitLab
git checkout -b feature/my-feature
git commit -m "Add feature"
git push origin feature/my-feature

# Create MR, get review, merge to main
```

### Step 2: Tag and Release

```bash
# Tag on GitLab
git tag v0.0.1
git push origin v0.0.1

# GitLab CI:
#   1. Runs tests
#   2. push_to_github job triggers
#   3. Code synced to GitHub with tag

# GitHub:
#   1. release.yml triggered by tag
#   2. goreleaser builds binaries
#   3. GPG signs SHA256SUMS
#   4. GitHub Release created
```

### Step 3: User Installation

```hcl
packer {
  required_plugins {
    numspot = {
      version = ">= 0.0.1"
      source  = "github.com/numspot/numspot"
    }
  }
}
```

```bash
packer init .
# Automatically downloads from GitHub Release
```

---

## Consequences

### Positive

1. **Automated releases** - No manual steps after tagging
2. **Individual attribution** - Authors preserved from GitLab to GitHub
3. **Secure** - Secrets separated by platform
4. **Consistent** - Same model as terraform-provider-numspot
5. **Cross-platform** - Binaries for all major platforms
6. **Signed releases** - GPG signature for trust

### Negative

1. **Two places for secrets** - GitLab CI Variables + GitHub Secrets
2. **GitLab dependency** - GitHub releases require GitLab tag push
3. **Sync delay** - Small delay between GitLab tag and GitHub release
4. **Complexity** - More moving parts than single-repo release

### Neutral

1. Requires GPG key management
2. Requires SSH deploy key setup
3. Follows Numspot's existing patterns

---

## References

- [ADR-0001: Packer Plugin Design](./0001-packer-plugin-numspot.md)
- [terraform-provider-numspot/.gitlab-ci.yml](../terraform-provider-numspot/.gitlab-ci.yml)
- [GoReleaser Documentation](https://goreleaser.com/)
- [Packer Plugin Installation](https://developer.hashicorp.com/packer/docs/plugins/install)
- [GitHub Deploy Keys](https://docs.github.com/en/authentication/connecting-to-github-with-ssh/managing-deploy-keys)
