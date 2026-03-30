# ADR-0001: Create Packer Plugin for Numspot

## Status

**Accepted** - Phase 1 & 2 Complete, Phase 3 In Progress

## Context

Numspot needs a Packer plugin to enable users to build custom machine images on the Numspot cloud platform. Outscale already has a mature Packer plugin (`packer-plugin-outscale`) that provides similar functionality.

### Current State

**Outscale Plugin:**
- ~984 commits, 19 releases, mature project
- 4 builders (bsu, bsusurrogate, bsuvolume, chroot) + 1 datasource
- Uses `osc-sdk-go/v3` for API calls
- RPC-style API (POST with Action parameter)

**Numspot Ecosystem:**
- Has Terraform provider (`terraform-provider-numspot`)
- OAuth2-based authentication (client_id/client_secret)
- RESTful API (OpenAPI spec available)
- Same image format as Outscale

### API Comparison

| Aspect | Outscale | Numspot |
|--------|----------|---------|
| **Style** | RPC (POST with Action) | RESTful |
| **Create VM** | `POST /CreateVms` | `POST /compute/spaces/{spaceId}/vms` |
| **List VMs** | `POST /ReadVms` | `GET /compute/spaces/{spaceId}/vms` |
| **Get VM** | `POST /ReadVms` (filter) | `GET /compute/spaces/{spaceId}/vms/{id}` |
| **Delete VM** | `POST /DeleteVms` | `DELETE /compute/spaces/{spaceId}/vms/{id}` |
| **Auth** | AccessKey/SecretKey | OAuth2 (client_id/client_secret) + Bearer token |

### Field Name Mapping

| Outscale | Numspot |
|----------|---------|
| `vmId` | `id` |
| `netId` | `vpcId` |
| `vmType` | `type` |
| `subregionName` | `availabilityZoneName` |
| `routeTableId` | `id` |
| `natServiceId` | `natGatewayId` |
| `omi_name` | `image_name` |
| `omi_description` | `image_description` |

## Decision

We will **fork `packer-plugin-outscale`** and adapt it for Numspot. This approach is preferred over writing from scratch because:

1. Functionality is 1:1 matching with Outscale
2. Underlying API is the same (Numspot is a REST facade over Outscale backend)
3. Proven architecture and patterns already exist
4. Reduces development time and risk

## Implementation Plan

### Phase 1: Generate Numspot Go SDK (2-3 days)

Generate Go SDK from the OpenAPI spec at `~/Numspot/eclused-compute/eclused-compute/api/bundled-eclused-compute.yaml`.

```
bundled-eclused-compute.yaml  →  oapi-codegen  →  numspot-sdk-go
```

**Tasks:**
1. Use `oapi-codegen` to generate Go client from OpenAPI spec
2. Create auth layer with OAuth2 token management (copy from Terraform provider)
3. Add helper methods for common operations

**File structure:**
```
numspot-sdk-go/
├── client.go          # OAuth2 + token refresh
├── api.gen.go         # Generated from OpenAPI
├── types.gen.go       # Generated types
└── helpers.go         # Convenience wrappers
```

**Auth Client Pattern (from Terraform provider):**
```go
type NumspotClient struct {
    Client                *ClientWithResponses
    SpaceID               string
    ClientID              string
    ClientSecret          string
    Host                  string
    AccessTokenExpiration time.Time
}

func (c *NumspotClient) GetClient(ctx context.Context) (*ClientWithResponses, error) {
    if time.Now().After(c.AccessTokenExpiration) {
        if err := c.authenticate(ctx); err != nil {
            return nil, err
        }
    }
    return c.Client, nil
}
```

### Phase 2: Fork & Adapt Packer Plugin (8-15 days)

**Project Structure:**
```
packer-plugin-numspot/
├── main.go
├── go.mod
├── builder/
│   ├── bsu/
│   │   ├── builder.go
│   │   ├── step_create_image.go    # renamed from step_create_omi.go
│   │   └── ...
│   └── common/
│       ├── access_config.go        # MAJOR REWRITE
│       ├── run_config.go           # Minor updates
│       ├── image_config.go         # renamed from omi_config.go
│       ├── step_run_source_vm.go   # API call updates
│       └── ...
├── datasource/
│   └── image/                      # renamed from omi/
└── docs/
```

**Files to Modify:**

| File | Changes |
|------|---------|
| `go.mod` | Replace `osc-sdk-go` with `numspot-sdk-go` |
| `builder/common/access_config.go` | **Major rewrite**: Replace AccessKey/SecretKey with ClientId/ClientSecret/SpaceId; add OAuth2 |
| `builder/common/step_*.go` | **Moderate**: Update API calls to use REST SDK |
| `builder/common/omi_config.go` | Rename OMI → Image (field names) |
| `builder/bsu/builder.go` | Minimal (uses embedded configs) |
| `main.go` | Update plugin name/ID |

**Key Code Changes:**

1. **`access_config.go` (Major Rewrite):**
```go
type AccessConfig struct {
    ClientId     string `mapstructure:"client_id"`
    ClientSecret string `mapstructure:"client_secret"`
    SpaceId      string `mapstructure:"space_id"`
    Host         string `mapstructure:"numspot_host"`
    
    client *numspot.NumspotClient
}

func (c *AccessConfig) Prepare(ctx *interpolate.Context) []error {
    // Resolve from env vars: NUMSPOT_CLIENT_ID, NUMSPOT_CLIENT_SECRET, 
    // NUMSPOT_SPACE_ID, NUMSPOT_HOST
}
```

2. **API Call Updates:**

| Operation | Outscale | Numspot |
|-----------|----------|---------|
| Create VM | `POST /CreateVms` | `POST /compute/spaces/{spaceId}/vms` |
| List VMs | `POST /ReadVms` | `GET /compute/spaces/{spaceId}/vms` |
| Get VM | `POST /ReadVms` (filter) | `GET /compute/spaces/{spaceId}/vms/{id}` |
| Delete VM | `POST /DeleteVms` | `DELETE /compute/spaces/{spaceId}/vms/{id}` |
| Stop VM | `POST /StopVms` | `POST /compute/spaces/{spaceId}/vms/{id}/stop` |
| Start VM | `POST /StartVms` | `POST /compute/spaces/{spaceId}/vms/{id}/start` |
| Create Image | `POST /CreateImage` | `POST /compute/spaces/{spaceId}/images` |
| List Images | `POST /ReadImages` | `GET /compute/spaces/{spaceId}/images` |
| Create Tags | `POST /CreateTags` | `POST /compute/spaces/{spaceId}/tags` |
| Create Keypair | `POST /CreateKeypair` | `POST /compute/spaces/{spaceId}/keypairs` |
| Create Security Group | `POST /CreateSecurityGroup` | `POST /compute/spaces/{spaceId}/securityGroups` |

3. **Step Files to Update:**

| File | Changes Required |
|------|-----------------|
| `step_run_source_vm.go` | Replace `CreateVms` API call |
| `step_create_image.go` | Replace `CreateImage` API call |
| `step_source_image_info.go` | Replace `ReadImages` API call |
| `step_key_pair.go` | Replace `CreateKeypair` API call |
| `step_security_group.go` | Replace `CreateSecurityGroup` API call |
| `step_network_info.go` | Replace `ReadNets`, `ReadSubnets` API calls |
| `step_public_ip.go` | Replace `CreatePublicIp`, `LinkPublicIp` API calls |
| `step_stop_vm.go` | Replace `StopVms` API call |
| `step_deregister_image.go` | Replace `DeregisterImage` API call |
| `step_create_tags.go` | Replace `CreateTags` API call |

### Phase 3: Testing (5-10 days)

1. **Unit Tests:**
```go
// builder/common/access_config_test.go
func TestAccessConfig_NewNumspotClient(t *testing.T) {
    // Mock OAuth2 token endpoint
    // Test token refresh logic
}
```

2. **Acceptance Tests:**
```go
// builder/bsu/builder_acc_test.go
func TestBuilderAcc_basic(t *testing.T) {
    if os.Getenv("NUMSPOT_CLIENT_ID") == "" {
        t.Skip("NUMSPOT_CLIENT_ID not set")
    }
    // Run actual Packer build
    // Verify image is created
    // Cleanup resources
}
```

### Phase 4: Documentation (2-3 days)

- Packer registry documentation
- Usage examples
- README

## Example Usage

```hcl
packer {
  required_plugins {
    numspot = {
      version = ">= 1.0.0"
      source  = "github.com/numspot/numspot"
    }
  }
}

source "numspot-bsu" "ubuntu" {
  client_id     = var.numspot_client_id
  client_secret = var.numspot_client_secret
  space_id      = var.numspot_space_id
  numspot_host  = var.numspot_host
  
  source_image  = "img-12345678"
  image_name    = "my-custom-image-${formatdate("YYYY-MM-DD", timestamp())}"
  vm_type       = "ns-eco7-2c2r"
  
  ssh_username = "ubuntu"
}

build {
  sources = ["source.numspot-bsu.ubuntu"]
  
  provisioner "shell" {
    inline = [
      "sudo apt-get update",
      "sudo apt-get install -y nginx",
    ]
  }
}
```

## Effort Estimate

| Phase | Days | Risk |
|-------|------|------|
| SDK Generation | 2-3 | Low (oapi-codegen is mature) |
| Auth Layer | 2-3 | Low (copy from TF provider) |
| API Call Updates | 5-10 | Medium (mechanical changes) |
| Testing | 5-10 | Medium |
| Documentation | 2-3 | Low |
| **Total** | **16-29 days** | |

## Risks & Mitigations

| Risk | Mitigation |
|------|------------|
| OpenAPI spec incomplete | Validate against real API early |
| Token refresh race conditions | Use mutex in client |
| Field mapping errors | Comprehensive acceptance tests |
| Missing API endpoints | Check OpenAPI for all required operations |

## References

- Outscale Packer Plugin: https://github.com/outscale/packer-plugin-outscale
- Numspot Terraform Provider: https://github.com/numspot/terraform-provider-numspot
- Numspot OpenAPI Spec: `~/Numspot/eclused-compute/eclused-compute/api/bundled-eclused-compute.yaml`
- oapi-codegen: https://github.com/deepmap/oapi-codegen

## Consequences

### Positive
- Faster time to market vs. writing from scratch
- Proven architecture from Outscale plugin
- Consistent with Terraform provider authentication
- Leverages existing OpenAPI spec

### Negative
- Maintenance burden of fork
- Need to track upstream Outscale plugin changes
- Additional SDK dependency

### Neutral
- Requires Go 1.22+
- Requires Packer SDK v0.6+

## Postponed Features

### Additional Builders

The Outscale plugin includes 4 builders, but we only ported `bsu` for the initial release:

| Builder | Status | Purpose | Use Case |
|---------|--------|---------|----------|
| **bsu** | ✅ Implemented | Launch VM → provision → create image | Standard, most common workflow |
| **bsusurrogate** | ⏳ Postponed | Build image from volume using ephemeral instance | Advanced: custom images without full VM setup |
| **bsuvolume** | ⏳ Postponed | Build volumes only (no image) | Data volume creation, not bootable images |
| **chroot** | ⏳ Postponed | Mount volume locally, chroot, create image | Fast builds without launching instances |

**Rationale:** The `bsu` builder covers 95% of use cases. Specialized builders can be added later if customers request them.
