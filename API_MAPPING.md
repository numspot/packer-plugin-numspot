# API Mapping Reference

This document provides a quick reference for mapping Outscale API calls to Numspot REST API, based on actual implementation experience.

## Authentication

### Outscale
```go
type AccessConfig struct {
    AccessKey  string  // OSC_ACCESS_KEY
    SecretKey  string  // OSC_SECRET_KEY
    Region     string  // OSC_REGION
}

// Uses AWS Signature V4 signing
```

### Numspot
```go
type AccessConfig struct {
    ClientId     string  // NUMSPOT_CLIENT_ID (UUID)
    ClientSecret string  // NUMSPOT_CLIENT_SECRET
    SpaceId      string  // NUMSPOT_SPACE_ID (UUID)
    Host         string  // NUMSPOT_HOST
}

// Uses OAuth2 client credentials flow
// Bearer token in Authorization header
// Token refresh handled automatically
```

## SpaceId Handling

**Important**: `SpaceId` is `openapi_types.UUID`, not a plain string. Must parse before use:

```go
import openapi_types "github.com/oapi-codegen/runtime/types"

var spaceUuid openapi_types.UUID
if err := spaceUuid.UnmarshalText([]byte(spaceId)); err != nil {
    return fmt.Errorf("invalid space_id: %w", err)
}
```

## VM Operations

### Create VM

**Numspot (actual implementation):**
```go
createVmReq := numspot.CreateVms{
    ImageId:             s.SourceImage,     // Required string
    Type:                s.VmType,           // Required string (was VmType)
    BootOnCreation:      ptrBool(true),
    BlockDeviceMappings: &blockDevice,
    UserData:            &userData,
    KeypairName:         &s.Comm.SSHKeyPairName,
    SubnetId:            subnetID,           // Required string (not pointer!)
    SecurityGroupIds:    &securityGroupIds,
    VmInitiatedShutdownBehavior: &s.VmInitiatedShutdownBehavior,
}

runResp, err := apiClient.CreateVmsWithResponse(ctx, spaceUuid, createVmReq)

// Response is a single Vm, not an array:
vm := runResp.JSON201
if vm.Id == nil {
    return errors.New("VM ID is nil")
}
vmId := *vm.Id
```

**Key differences from Outscale:**
- `VmType` → `Type` (required string, not pointer)
- `SubnetId` is required string (not pointer)
- No `BootMode` field
- `InitiatedShutdownBehavior` → `VmInitiatedShutdownBehavior`
- Response is single VM, not array

### Get VM

**Numspot:**
```go
resp, err := apiClient.ReadVmsByIdWithResponse(ctx, spaceUuid, vmId)
if err != nil || resp.JSON200 == nil {
    return errors.New("error finding VM")
}
vm := resp.JSON200
```

### Delete VM

**Numspot:**
```go
_, err = apiClient.DeleteVmsWithResponse(ctx, spaceUuid, vmId)  // Note: plural "Vms"
```

### Stop VM

**Numspot:**
```go
_, err = apiClient.StopVmWithResponse(ctx, spaceUuid, *vm.Id, numspot.StopVm{})
```

## Image Operations

### Create Image

**Numspot:**
```go
createOpts := numspot.CreateImage{
    Name:              &imageName,       // Optional
    Description:       &description,     // Optional
    VmId:              vm.Id,            // Optional - create from VM
    BlockDeviceMappings: &blockDevice,   // Optional - or from snapshot
    RootDeviceName:    &rootDName,       // Required if using BlockDeviceMappings
    ProductCodes:      &productCodes,    // Optional
}

resp, err := apiClient.CreateImageWithResponse(ctx, spaceUuid, createOpts)
image := resp.JSON201
```

### List/Get Images

**Numspot:**
```go
// List with filters
resp, err := apiClient.ReadImagesWithResponse(ctx, spaceUuid, &numspot.ReadImagesParams{
    Ids:            &[]string{imageId},
    AccountAliases: &owners,  // No AccountIds field
})

// Get single image
resp, err := apiClient.ReadImagesByIdWithResponse(ctx, spaceUuid, imageId)
```

### Delete Image

**Numspot:**
```go
_, err := apiClient.DeleteImageWithResponse(ctx, spaceUuid, imageId)
```

## Tag Operations

### Create Tags

**Numspot:**
```go
// ResourceTag has string fields (not pointers)
resourceTags := make([]numspot.ResourceTag, len(tags))
for i, t := range tags {
    if t.Key != nil && t.Value != nil {
        resourceTags[i] = numspot.ResourceTag{
            Key:   *t.Key,    // string
            Value: *t.Value,  // string
        }
    }
}

tagReq := numspot.CreateTags{
    ResourceIds: []string{resourceId},
    Tags:        resourceTags,
}

_, err := client.CreateTagsWithResponse(ctx, spaceUuid, tagReq)
```

**Important**: Use `ResourceTag` for creating tags (string fields), not `Tag` (pointer fields).

## Security Group Operations

### List Security Groups

**Numspot:**
```go
resp, err := apiClient.ReadSecurityGroupsWithResponse(ctx, spaceUuid, &numspot.ReadSecurityGroupsParams{
    SecurityGroupIds:   &sgIds,      // Not "Ids"
    SecurityGroupNames: &sgNames,    // Not "Names"
})
```

### Create Security Group

**Numspot:**
```go
createSGReq := numspot.CreateSecurityGroup{
    Name:        groupName,     // Required string
    Description: "Description", // Required string
    VpcId:       netID,         // Optional string
}
```

### Create Security Group Rule

**Numspot:**
```go
createSGRReq := numspot.CreateSecurityGroupRule{
    Flow:          "Inbound",              // Required string
    IpProtocol:    &ipProtocol,            // Optional *string
    FromPortRange: &port,                  // Optional *int
    ToPortRange:   &port,                  // Optional *int
    IpRange:       &s.TemporarySGSourceCidr, // Optional *string
}

_, err = apiClient.CreateSecurityGroupRuleWithResponse(ctx, spaceUuid, sgId, createSGRReq)
```

## Public IP Operations

### Link Public IP

**Numspot:**
```go
// Use LinkPublicIpJSONBody for the request body
linkReq := numspot.LinkPublicIpJSONBody{
    VmId: &vmId,
}

_, err := apiClient.LinkPublicIpWithResponse(
    ctx, 
    spaceUuid, 
    publicipId,  // The public IP ID, not in body
    numspot.LinkPublicIpJSONRequestBody(linkReq),
)
```

## Keypair Operations

### Create Keypair

**Numspot:**
```go
resp, err := apiClient.CreateKeypairWithResponse(ctx, spaceUuid, numspot.CreateKeypairRequestSchema{
    Name: &keypairName,
})
```

## Wait Helpers

The SDK includes wait helpers for async operations:

```go
// Wait for VM to be running
err := numspot.WaitUntilVmRunning(ctx, apiClient, spaceId, vmId)

// Wait for VM to be stopped
err := numspot.WaitUntilVmStopped(ctx, apiClient, spaceId, vmId)

// Wait for VM to be deleted
err := numspot.WaitUntilVmDeleted(ctx, apiClient, spaceId, vmId)

// Wait for image to be available
err := numspot.WaitUntilImageAvailable(ctx, apiClient, spaceId, imageId)
```

## Response Structure Patterns

### List endpoints return Items

```go
resp, err := apiClient.ReadImagesWithResponse(ctx, spaceUuid, params)
if resp.JSON200 != nil && resp.JSON200.Items != nil {
    for _, image := range *resp.JSON200.Items {
        // Process image
    }
}
```

### Pointer fields in responses

Most response fields are pointers:

```go
if image.Id != nil {
    imageId := *image.Id
}
if image.State != nil && *image.State == "available" {
    // Ready
}
```

## Error Handling

```go
resp, err := apiClient.CreateVmsWithResponse(ctx, spaceUuid, createVmReq)
if err != nil {
    return fmt.Errorf("API error: %w", err)
}

// Check for error responses
if resp.JSON400 != nil {
    return fmt.Errorf("bad request: %s", resp.JSON400.Detail)
}
if resp.JSON401 != nil {
    return fmt.Errorf("unauthorized: %s", resp.JSON401.Detail)
}
if resp.JSON403 != nil {
    return fmt.Errorf("forbidden: %s", resp.JSON403.Detail)
}
```

## Field Mapping Reference

### CreateVms struct
| Outscale | Numspot | Type |
|----------|---------|------|
| `VmType` | `Type` | `string` (required) |
| `SubnetId` | `SubnetId` | `string` (required, not pointer) |
| `BootMode` | - | Not present |
| `InitiatedShutdownBehavior` | `VmInitiatedShutdownBehavior` | `*string` |

### ReadSecurityGroupsParams
| Outscale | Numspot |
|----------|---------|
| `Ids` | `SecurityGroupIds` |
| `Names` | `SecurityGroupNames` |

### ReadImagesParams
| Outscale | Numspot |
|----------|---------|
| `ImageIds` | `Ids` |
| `AccountIds` | `AccountAliases` |
