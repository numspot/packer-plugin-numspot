# ADR-0003: Network Infrastructure Configuration Strategy

## Status

**Accepted** - Phase 1 Implemented, Phase 2 Planned

## Context

Numspot Packer plugin requires specific network infrastructure to build machine images with public IP access. Unlike simple cloud resources, the plugin must:

1. Launch a VM from a source image
2. Associate a public IP to enable SSH access
3. Provision the VM via SSH
4. Create an image from the stopped VM

This workflow requires a properly configured network stack:
- **VPC** with Internet Gateway attached
- **Subnet** in that VPC
- **Route Table** associated with subnet, routing `0.0.0.0/0` to IGW
- **Security Group** allowing SSH access

### Problem Statement

During initial testing, builds would:
- Create VM successfully
- Allocate public IP
- Fail to link public IP to VM (409 Conflict error)
- Hang indefinitely waiting for SSH connection
- Give unclear error messages

**Root Cause**: Production VPC `vpc-7293465a` had no Internet Gateway attached (`internetGatewayId: null`). Without IGW, public IPs cannot be associated with VMs.

### Current Implementation

Plugin auto-discovers subnet if:
- Only one subnet exists in space
- No `subnet_id` specified in configuration
- Reads subnet to get VPC ID
- Creates security group in that VPC
- Assumes network is properly configured

**Issues with auto-discovery:**
- Selects subnet without validating IGW exists
- No early validation of network setup
- Errors occur deep in build process (SSH timeout)
- Unclear error messages (409 Conflict, not "missing IGW")

## Decision

We adopt a **two-phase approach**:

### Phase 1 (Immediate): Explicit Configuration with Clear Validation

Users must specify network configuration explicitly:
- `subnet_id` strongly recommended (not optional)
- Clear documentation of IGW + route table requirements
- Verification steps before running Packer
- No automatic resource creation

### Phase 2 (Future): Optional Auto-Creation Mode

Add opt-in parameter to create temporary network infrastructure:
- `create_network_automatically = true` (default: false)
- Creates VPC, IGW, Subnet, Route Table
- Automatic cleanup after build
- Clear documentation of costs and risks

## Phase 1 Implementation (Current)

### Configuration Requirements

Users must:

1. **Verify network setup before running Packer**:
   ```bash
   # 1. Check subnet VPC
   curl -H "Authorization: Bearer $TOKEN" \
     "${NUMSPOT_HOST}/compute/spaces/${SPACE_ID}/subnets/${SUBNET_ID}" \
     | jq '{vpcId, availabilityZoneName}'
   
   # 2. Verify VPC has Internet Gateway
   curl -H "Authorization: Bearer $TOKEN" \
     "${NUMSPOT_HOST}/compute/spaces/${SPACE_ID}/vpcs/${VPC_ID}" \
     | jq '.internetGatewayId'
   
   # 3. Check route table association
   curl -H "Authorization: Bearer $TOKEN" \
     "${NUMSPOT_HOST}/compute/spaces/${SPACE_ID}/routeTables" \
     | jq '.items[] | select(.subnetId == "'${SUBNET_ID}'")'
   ```

2. **Specify subnet explicitly in Packer template**:
   ```hcl
   source "numspot-bsu" "example" {
     client_id     = var.client_id
     client_secret = var.client_secret
     space_id      = var.space_id
     subnet_id     = var.subnet_id  # Required for reliable builds
     
     source_image = "ami-54a37c4a"
     image_name   = "my-app-${timestamp()}"
     vm_type      = "ns-eco7-2c2r"
   }
   ```

### Error Handling

Plugin provides clear errors for common issues:

| Scenario | Error Message | User Action |
|----------|---------------|-------------|
| VPC has no IGW | `409 Conflict: Resource conflict` when linking public IP | Attach IGW to VPC |
| Multiple subnets, none specified | Error: specify `subnet_id` | Add subnet_id to config |
| Route table not associated | SSH timeout | Associate route table with subnet |
| Route `0.0.0.0/0` missing | SSH timeout | Add route to IGW |

### Documentation Updates

**README.md changes:**
- Added `subnet_id` to Required Configuration
- Emphasized IGW requirement
- Added verification commands
- Explained auto-discovery risks

**Examples updates:**
- All examples now require `subnet_id`
- Removed default empty string
- Added comments explaining requirements

## Phase 2 Implementation (Future)

Planned for **v1.1.0** release (after core plugin stabilization).

### New Parameters

```hcl
source "numspot-bsu" "example" {
  # Authentication (existing)
  client_id     = var.client_id
  client_secret = var.client_secret
  space_id      = var.space_id
  
  # NEW: Network auto-creation (opt-in)
  create_network_automatically = true  # Default: false
  vpc_cidr                     = "10.100.0.0/16"
  subnet_cidr                  = "10.100.1.0/24"
  availability_zone            = "eu-west-2a"
  
  # Build config
  source_image = "ami-54a37c4a"
  image_name   = "my-app-${timestamp()}"
  vm_type      = "ns-eco7-2c2r"
}
```

### New Steps

Plugin will implement new steps before `StepNetworkInfo`:

```go
steps := []multistep.Step{
    &numspotcommon.StepCreateVpc{
        CIDRBlock: b.config.VpcCIDR,
        Tags: map[string]string{
            "Name": "packer-temp-vpc",
            "ManagedBy": "packer",
            "Temporary": "true",
        },
    },
    &numspotcommon.StepCreateInternetGateway{
        VpcId: "${vpc_id}",
    },
    &numspotcommon.StepCreateSubnet{
        VpcId:      "${vpc_id}",
        CIDRBlock:  b.config.SubnetCIDR,
        AZ:         b.config.AvailabilityZone,
    },
    &numspotcommon.StepCreateRouteTable{
        VpcId:    "${vpc_id}",
        SubnetId: "${subnet_id}",
        IGWId:    "${igw_id}",
    },
    // Existing steps continue...
    &numspotcommon.StepNetworkInfo{...},
}
```

### Resource Lifecycle

**Creation order:**
1. VPC (tagged: `Temporary=true, ManagedBy=packer`)
2. Internet Gateway (attached to VPC)
3. Subnet (in VPC)
4. Route Table (associated with subnet, route to IGW)
5. Security Group (existing logic)

**Cleanup order (reverse):**
1. Delete VM (existing)
2. Delete Security Group (existing)
3. Disassociate Route Table
4. Delete Route Table
5. Delete Subnet
6. Detach IGW from VPC
7. Delete Internet Gateway
8. Delete VPC

**Cleanup guarantees:**
- All resources tagged with `Temporary=true`
- Cleanup runs even if build fails
- Retry logic for dependent resource deletion
- Warning logs if cleanup fails (manual intervention required)

### Cost Considerations

**Internet Gateway costs:**
- IGW charges hourly fee (even when idle)
- Data transfer costs additional
- Temporary VPC only exists during build (~5-15 minutes)
- Estimated cost: <$0.01 per build

**Stranded resource risks:**
- Cleanup fails → VPC/IGW continue costing money
- Mitigation: Resources tagged for identification
- Manual cleanup guide if automation fails

### Configuration Schema

```go
type NetworkAutoConfig struct {
    CreateNetworkAutomatically bool   `mapstructure:"create_network_automatically"`
    VpcCIDR                    string `mapstructure:"vpc_cidr"`
    SubnetCIDR                 string `mapstructure:"subnet_cidr"`
    AvailabilityZone           string `mapstructure:"availability_zone"`
    SkipCleanup               bool   `mapstructure:"skip_network_cleanup"`
}
```

**Defaults:**
```go
VpcCIDR:          "10.100.0.0/16",     // Non-standard to avoid conflicts
SubnetCIDR:       "10.100.1.0/24",     // First /24 in VPC
AvailabilityZone: "",                   // Use default zone
SkipCleanup:      false,                // Always cleanup
```

### Interaction with Existing Parameters

| Config | Behavior |
|--------|----------|
| `subnet_id` + `create_network_automatically=false` | Use existing subnet (Phase 1) |
| `subnet_id=""` + `create_network_automatically=true` | Create new VPC + subnet |
| `subnet_id` + `create_network_automatically=true` | Error: mutually exclusive |
| Neither specified | Error: must specify one |

### Error Scenarios

**CIDR conflict:**
```
Error: VPC CIDR 10.100.0.0/16 conflicts with existing VPC vpc-abc123
Either specify a different vpc_cidr or use existing subnet_id
```

**Cleanup failure:**
```
Warning: Failed to delete temporary VPC vpc-temp-123
Reason: VPC has dependent resources
Action: Manual cleanup required:
  1. Delete all VMs in vpc-temp-123
  2. Delete route tables
  3. Detach and delete IGW
  4. Delete VPC
  
Resources tagged: Temporary=true, ManagedBy=packer
```

## Alternatives Considered

### Option A: Always Auto-Create (Like AWS Default VPC)

**Approach:** Plugin automatically creates VPC if not specified

```hcl
source "numspot-bsu" "example" {
  # No subnet_id required
  # Plugin creates VPC behind scenes
}
```

**Pros:**
- Zero configuration for testing
- Works out of the box
- Matches AWS Packer plugin pattern

**Cons:**
- ❌ Hidden costs (IGW charges)
- ❌ No production safety checks
- ❌ Stranded resources if cleanup fails
- ❌ No control over network segmentation
- ❌ Surprise resource creation

**Decision:** Rejected - violates "explicit is better than implicit" principle, creates production risk.

### Option B: Terraform Integration

**Approach:** Use Terraform for infra, Packer for images

```hcl
# terraform/main.tf
resource "numspot_vpc" "packer" {
  cidr_block = "10.100.0.0/16"
}

# packer/template.pkr.hcl
# References Terraform outputs
```

**Pros:**
- ✅ Infrastructure as code
- ✅ State management
- ✅ Reproducible
- ✅ Version controlled

**Cons:**
- Requires two tools
- Multi-step workflow
- Higher learning curve

**Decision:** Recommended for production, but plugin should support standalone workflow.

### Option C: Hybrid (Auto-Create If Missing)

**Approach:** Check if subnet exists, create if missing

```hcl
subnet_id = ""  # Empty = create temporary
create_network_automatically = true  # Explicit opt-in
```

**Pros:**
- Flexible
- Handles both use cases

**Cons:**
- Complex logic
- Ambiguous intent
- Harder to debug

**Decision:** Accepted as Phase 2 implementation (explicit opt-in).

## Consequences

### Positive

**Phase 1 (Immediate):**
- ✅ Production safety: No hidden resource creation
- ✅ Explicit configuration: Users understand network requirements
- ✅ Reproducible builds: Same config works reliably
- ✅ Clear errors: Early validation prevents mysterious failures
- ✅ Cost control: No surprise IGW charges
- ✅ Security: Users control network access policies

**Phase 2 (Future):**
- ✅ Quick start: Zero-config testing/CI workflows
- ✅ Flexibility: Both use cases supported
- ✅ Opt-in safety: Production users unaffected
- ✅ Clear intent: `create_network_automatically` is explicit

### Negative

**Phase 1:**
- ❌ Higher initial setup: Users must configure network
- ❌ Infrastructure knowledge required: IGW, route tables
- ❌ Not "zero-config": Barriers to quick testing
- ❌ Manual verification: Users must check network before building

**Phase 2:**
- ❌ Implementation complexity: 7+ new steps
- ❌ Cleanup logic: Risk of stranded resources
- ❌ Cost documentation: IGW charges must be clear
- ❌ Testing burden: More edge cases to handle

### Neutral

- Documentation must be comprehensive and clear
- Error messages must guide users to solutions
- Future auto-creation must remain opt-in (never default)
- Migration path from Phase 1 to Phase 2 should be seamless

## Implementation Timeline

### Phase 1: Complete (v1.0.0)

- [x] README.md updated with network requirements
- [x] Verification steps documented
- [x] All examples updated to require `subnet_id`
- [x] Error messages clarified for common issues
- [x] Debug logging added then removed

### Phase 2: Planned (v1.1.0)

**Prerequisites:**
- Core plugin stable and well-tested
- Error handling proven in production
- Cleanup logic reliable

**Implementation:**
- [ ] Design configuration schema
- [ ] Implement `StepCreateVpc`
- [ ] Implement `StepCreateInternetGateway`
- [ ] Implement `StepCreateSubnet`
- [ ] Implement `StepCreateRouteTable`
- [ ] Implement cleanup logic with retries
- [ ] Add resource tagging (`Temporary=true`)
- [ ] Document costs and risks
- [ ] Add integration tests
- [ ] Update examples with Phase 2 usage

**Estimated effort:** 2-3 weeks development + testing

## Success Metrics

**Phase 1:**
- Reduction in "SSH timeout" support requests
- Clear error messages before 10-minute hangs
- Users can verify network setup independently

**Phase 2:**
- Time to first successful build: <5 minutes (from clone)
- Zero-config CI workflows working
- No stranded resources in production (cleanup success rate >99.9%)

## Security Considerations

**Phase 1:**
- Users control network access policies
- Security groups still auto-created with SSH rules
- User responsibility to restrict `0.0.0.0/0` if needed

**Phase 2:**
- Temporary VPC uses non-standard CIDR (reduce conflicts)
- All temporary resources tagged for identification
- Automatic cleanup reduces attack surface
- Users can use `skip_network_cleanup=false` for debugging

## References

- [AWS Packer Plugin Default VPC Behavior](https://developer.hashicorp.com/packer/plugins/builders/amazon)
- [Numspot Terraform Provider Network Resources](https://registry.terraform.io/providers/numspot/numspot/latest/docs)
- Phase 1 debugging session: SSH timeout due to missing IGW (2026-04-02)
- Production incident: VPC `vpc-7293465a` without IGW caused 409 Conflict
