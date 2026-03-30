# Agent Instructions

## Post-Feature Checklist

Run this checklist after completing a feature (when explicitly asked):

### 1. Linter
```bash
go vet ./...
go fmt ./...
```

### 2. Tests
```bash
go test ./...
```

### 3. Update Repository Docs (if affected)
- `README.md` - usage examples, configuration
- `API_MAPPING.md` - new API patterns discovered
- `adr/*.md` - design decisions
- `todo.md` - progress tracker

### 4. Update Confluence (if significant changes)
- Page: https://numsproduct.atlassian.net/wiki/spaces/iaas/pages/314572816
- Update: status table, discoveries, examples

### 5. Update JIRA Epic CLOS-2593 (if milestone reached)
- Progress table in description
- Comments for blockers/decisions

---

## Project Context

| Item | Reference |
|------|-----------|
| JIRA Epic | CLOS-2593 |
| Confluence | [Packer Plugin for Numspot](https://numsproduct.atlassian.net/wiki/spaces/iaas/pages/314572816) |
| Phase Tracker | `todo.md` |

## Discoveries

### API Constraints

| Constraint | Description |
|------------|-------------|
| `CreateVms` SubnetId | Required (no omitempty) - must be provided or discovered |
| Keypair name | Max 32 chars, pattern `^[a-zA-Z0-9-]+$` (no underscores) |
| Security Group name | Must NOT start with `sg-`, `VpcId` is required |
| Public IP | After `LinkPublicIp`, VM object doesn't contain `PublicIp` - must fetch from `ReadPublicIps` API |
| VM types | Use Numspot types (`ns-eco7-2c2r`), not Outscale types (`tinav5.c1r1p1`) |

### Network Requirements

- Security Group must be attached to **VM**, not VPC
- IGW must be attached to VPC with proper route table
- Route `0.0.0.0/0` must point to IGW

### SSH Configuration

- Image `ami-52b3214f` (Rancher Debian 10) uses username `outscale`
- Keypair public key is injected via cloud-init

## Trigger

Run checklist when user says:
- "run the checklist"
- "checklist"
- "update docs"
