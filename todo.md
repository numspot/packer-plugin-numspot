# Numspot Packer Plugin - Progress Tracker

## Overview

Creating a Packer plugin for Numspot cloud provider by adapting the Outscale Packer plugin.
Uses Numspot SDK generated from OpenAPI spec with OAuth2 authentication.

**OAuth2 Token Endpoint**: `POST {{numspot_host}}/iam/token`
- Content-Type: `application/x-www-form-urlencoded`
- Authorization: `Basic client_id:client_secret` (base64 encoded)
- Body: `grant_type=client_credentials`
- Response: `{ "access_token": "...", "expires_in": 3600 }`

**Key Mappings**:
- `oscgo.Image` → `numspot.Image`
- `oscgo.Vm` → `numspot.Vm`
- `OscClient` → `numspot.NumspotClient`
- State keys: `"osc"` → `"client"`, `"source_image"`, `"space_id"`
- `SpaceId` is `openapi_types.UUID` (parse from string using `UnmarshalText`)

**References**:
- OpenAPI spec: `~/Numspot/eclused-compute/eclused-compute/api/bundled-eclused-compute.yaml`
- Outscale plugin: `~/Numspot/packer-plugin-outscale/`

---

## Phase 1: SDK Generation - COMPLETE ✅

### 1.1 Generate Types
- [x] Run oapi-codegen to generate `types.gen.go`
- [x] Remove warning comment from generated file

### 1.2 Generate API Client
- [x] Run oapi-codegen to generate `api.gen.go`
- [x] Remove warning comment from generated file

### 1.3 OAuth2 Client Layer
- [x] Create `client.go` with `NumspotClient` struct
- [x] Implement `NewNumspotClient()` with options pattern
- [x] Implement token acquisition (`authenticate()`)
- [x] Implement token refresh in `GetClient()`
- [x] Add thread-safe token access with mutex

### 1.4 Helper Functions
- [x] Create `helpers.go` with wait functions
- [x] `WaitUntilVmRunning()`
- [x] `WaitUntilVmStopped()`
- [x] `WaitUntilVmDeleted()`
- [x] `WaitUntilImageAvailable()`

### 1.5 Unit Tests (SDK)
- [x] `TestNewNumspotClient` - Client creation with mock server
- [x] `TestTokenRefresh` - Token refresh when expired
- [x] `TestInvalidClientID` - Validation of client_id format
- [x] `TestInvalidSpaceID` - Validation of space_id format
- [x] `TestAuthenticationFailure` - Handle 401 response

**Unit Test Status**: ✅ All passing (mock HTTP server)

### 1.6 Integration Tests (SDK) - COMPLETE ✅

- [x] `TestIntegration_Authentication` - ✅ PASS - Real token from Numspot preprod
- [x] `TestIntegration_ListImages` - ✅ PASS - Found 453 images
- [x] `TestIntegration_ListSubnets` - ✅ PASS - Found 2 subnets
- [x] `TestIntegration_CreateAndDeleteKeypair` - ✅ PASS - Created, verified and deleted

**Integration Test Status**: ✅ ALL PASSING

---

## Phase 2: Plugin Adaptation - COMPLETE ✅

### 2.1 Core Files
- [x] `go.mod` - Updated dependencies (removed outscale SDK)
- [x] `main.go` - Updated plugin registration
- [x] `version/version.go` - Updated version

### 2.2 Access Configuration (`builder/common/access_config.go`)
- [x] Replace AccessKey/SecretKey with ClientId/ClientSecret
- [x] Replace Region with SpaceId
- [x] Add Host configuration
- [x] Implement `NewNumspotClient()` method
- [x] Implement `GetSpaceId()` method

### 2.3 Artifact (`builder/common/artifact.go`)
- [x] Update for `numspot.Image` type
- [x] Fix SpaceId UUID conversion
- [x] Update `Destroy()` method

### 2.4 Image Configuration (`builder/common/image_config.go`)
- [x] Rename OMIConfig → ImageConfig
- [x] Rename fields (OMIName → ImageName, etc.)
- [x] Update validation
- [x] Update `Prepare()` method

### 2.5 Image Filter (`builder/common/image_filter.go`)
- [x] Rename OmiFilterOptions → ImageFilterOptions
- [x] Update `GetFilteredImage()` for Numspot API
- [x] Update `ReadImagesParams` usage (Ids, AccountAliases)

### 2.6 Run Configuration (`builder/common/run_config.go`)
- [x] Rename SourceOmi → SourceImage
- [x] Rename SourceOmiFilter → SourceImageFilter
- [x] Update field names and tags

### 2.7 Block Devices (`builder/common/block_device.go`)
- [x] Update for `BlockDeviceMappingVmCreation`
- [x] Update for `BlockDeviceMappingImage`
- [x] Implement `BuildNumspotLaunchDevices()`
- [x] Implement `BuildNumspotImageDevices()`

### 2.8 Tags (`builder/common/tags.go`)
- [x] Update `ToNumspotTags()` method
- [x] Use `ResourceTag` struct (string fields, not pointers)

### 2.9 State & Wait Functions (`builder/common/state.go`)
- [x] Add `parseSpaceId()` helper
- [x] Update `waitUntilVmStateFunc()`
- [x] Update image wait functions

### 2.10 SSH Host (`builder/common/ssh.go`)
- [x] Update `SSHHost()` for Numspot client

### 2.11 Step: Pre Validate (`builder/common/step_pre_validate.go`)
- [x] Update for Numspot API
- [x] Update field names (DestOmiName → DestImageName)

### 2.12 Step: Source Image Info (`builder/common/step_source_image_info.go`)
- [x] Rename from step_source_omi_info.go
- [x] Update for Numspot API
- [x] Use `ReadImagesParams` with Ids/AccountAliases

### 2.13 Step: Network Info (`builder/common/step_network_info.go`)
- [x] Update for Numspot API
- [x] Update `ReadSubnetsParams`
- [x] Update `ReadNetsParams`

### 2.14 Step: Key Pair (`builder/common/step_key_pair.go`)
- [x] Update for Numspot API
- [x] Update `CreateKeypairRequestSchema`

### 2.15 Step: Public IP (`builder/common/step_public_ip.go`)
- [x] Update for Numspot API
- [x] Update `CreatePublicIp` request

### 2.16 Step: Security Group (`builder/common/step_security_group.go`)
- [x] Update for Numspot API
- [x] Fix `ReadSecurityGroupsParams` (SecurityGroupIds, SecurityGroupNames)
- [x] Update `CreateSecurityGroup` request
- [x] Update `CreateSecurityGroupRule` request

### 2.17 Step: Cleanup Volumes (`builder/common/step_cleanup_volumes.go`)
- [x] Update for Numspot API

### 2.18 Step: Run Source VM (`builder/common/step_run_source_vm.go`)
- [x] Update for Numspot API
- [x] Fix `CreateVms` struct (Type, SubnetId required strings)
- [x] Fix response handling (single VM, not array)
- [x] Update `LinkPublicIp` API call
- [x] Update `DeleteVms` call (plural)

### 2.19 Step: Get Password (`builder/common/step_get_password.go`)
- [x] Update for Numspot API

### 2.20 Step: Stop BSU Backed VM (`builder/common/step_stop_bsu_backed_vm.go`)
- [x] Update for Numspot API
- [x] Use `StopVmWithResponse`

### 2.21 Step: Update BSU VM (`builder/common/step_update_bsu_vm.go`)
- [x] Update for Numspot API

### 2.22 Step: Deregister Image (`builder/common/step_deregister_image.go`)
- [x] Rename from step_deregister_omi.go
- [x] Update for Numspot API

### 2.23 Step: Create Tags (`builder/common/step_create_tags.go`)
- [x] Update for Numspot API
- [x] Use `ResourceTag` struct

### 2.24 Step: Update Image (`builder/common/step_update_image.go`)
- [x] Rename from step_update_omi.go
- [x] Update to use `AccessCreation` with `IsPublic`
- [x] Remove snapshot permission update (API not available)

### 2.25 Interpolate Build Info (`builder/common/interpolate_build_info.go`)
- [x] Update for `numspot.Image` type
- [x] Fix tag field access (tag.Key, tag.Value are strings)

### 2.26 BSU Builder (`builder/bsu/builder.go`)
- [x] Complete rewrite for Numspot SDK
- [x] Update all step configurations
- [x] Use `numspotcommon` import alias

### 2.27 Step: Create Image (`builder/bsu/step_create_image.go`)
- [x] New file (replaces step_create_omi.go)
- [x] Implement `CreateImage` API call
- [x] Wait for image to be available
- [x] Extract snapshot IDs

### 2.28 Cleanup Removed Files
- [x] Remove `builder/chroot/`
- [x] Remove `builder/bsusurrogate/`
- [x] Remove `builder/bsuvolume/`
- [x] Remove `datasource/image/` (to be reimplemented)
- [x] Fix outdated test files (run_config_test.go, artifact_test.go, block_device_test.go, interpolate_build_info_test.go)

---

## Phase 3: HCL Generation - COMPLETE ✅

### 3.1 Generate HCL Specs
- [x] Run `packer-sdc mapstructure-to-hcl2` for `builder/common/run_config.go`
- [x] Run `packer-sdc mapstructure-to-hcl2` for `builder/bsu/builder.go`
- [x] Generated files: `builder/common/run_config.hcl2spec.go`, `builder/bsu/builder.hcl2spec.go`

### 3.2 Generate Struct Markdown
- [x] SKIPPED - `packer-sdc struct-markdown` hangs on structs with `mapstructure:",squash"` (known limitation)

### 3.3 Example Template
- [x] Created `examples/basic.pkr.hcl` - Basic Ubuntu build example

### 3.4 Field Naming (verified)
- [x] `source_image` (not `source_omi`)
- [x] `availability_zone` (not `subregion_name`)
- [x] `image_name`, `image_description` (not `omi_*`)

---

## Phase 4: Integration Testing - COMPLETE ✅

### 4.1 Test Environment Setup
- [x] Create `.env` file with credentials (gitignored)
- [x] Update `.gitignore` to prevent credential leaks
- [x] Create `numspot/integration_test.go` with basic tests

### 4.2 SDK Integration Tests (`numspot/integration_test.go`)
- [x] `TestIntegration_Authentication` - ✅ PASS
- [x] `TestIntegration_ListImages` - ✅ PASS (permissions granted)
- [x] `TestIntegration_ListSubnets` - ✅ PASS (permissions granted)
- [x] `TestIntegration_CreateAndDeleteKeypair` - ✅ PASS (permissions granted)

### 4.3 Acceptance Tests (`builder/bsu/builder_acc_test.go`)
- [x] Create acceptance test file
- [x] `TestAccBuilder_basic` - ✅ PASS - Creates image `packer-test-acc`
- [x] `TestAccBuilder_GoodProductCode` - ✅ PASS - Creates image `packer-test-acc-product`
- [x] Test against real Numspot environment
- [x] Verify image boots correctly
- [x] Verify SSH connectivity
- [x] Cleanup all resources

### 4.4 Bugs Fixed
- [x] VM type: Changed `tinav5.c1r1p1` → `ns-eco7-2c2r` (Outscale types invalid on Numspot)
- [x] SSH username: Changed `debian` → `outscale` for Rancher Debian images
- [x] ProductCodes bug: Fixed `builder/bsu/builder.go:217` (`ImageBootModes` → `ProductCodes`)
- [x] Network: Security Group attached to VM, IGW route configured

### 4.5 Bug Created
- [x] CLOS-2688: API accepts Outscale VM types on Numspot (should validate)

---

## Phase 5: Documentation & Examples - NOT STARTED ⏳

### 5.1 Documentation
- [ ] Write plugin documentation for Packer registry
- [ ] Document all configuration options
- [ ] Document required permissions
- [ ] Document troubleshooting guide

### 5.2 Examples
- [ ] Create `examples/basic/` - Basic Ubuntu build
- [ ] Create `examples/custom-vm/` - Custom VM type
- [ ] Create `examples/secure/` - Security hardened build
- [ ] Create `examples/user-data/` - User data example

---

## Test Environment Variables

Credentials stored in `.env` file (gitignored):
```
NUMSPOT_CLIENT_ID=<your-client-id>
NUMSPOT_CLIENT_SECRET=<your-client-secret>
NUMSPOT_SPACE_ID=<your-space-id>
NUMSPOT_REGION=eu-west-2
```

---

## Test Execution

```bash
# Load credentials
source .env

# Unit tests (mock HTTP)
go test ./... -v

# Integration tests (requires real credentials)
go test -tags=integration ./numspot/... -v

# Run specific integration test
go test -tags=integration -run TestIntegration_Authentication ./numspot/... -v
```

---

## Key API Differences (Outscale → Numspot)

### CreateVms struct
- `VmType` → `Type` (required string, not pointer)
- `SubnetId` is required string (not pointer)
- No `BootMode` field
- `InitiatedShutdownBehavior` → `VmInitiatedShutdownBehavior`
- Response is single `Vm`, not array

### ReadSecurityGroupsParams
- `Ids` → `SecurityGroupIds`
- `Names` → `SecurityGroupNames`

### LinkPublicIp API
- Signature: `LinkPublicIpWithResponse(ctx, spaceId, publicIpId, body)`
- Body uses `LinkPublicIpJSONBody` struct with `VmId` field

### UpdateImage struct
- Uses `AccessCreation` with `Additions`/`Removals` of `Access{IsPublic: *bool}`
- No `PermissionsToLaunch` field
- No `UpdateSnapshot` API available

### ReadKeypairsParams
- `Names` → `KeypairNames`

---

## Notes & Discoveries

1. **SpaceId type**: `type SpaceId = openapi_types.UUID` - must parse string to UUID using `UnmarshalText`
2. **Tag structs**: 
   - `ResourceTag` has `Key` and `Value` as `string` (not pointers) - used in CreateTags
   - `Tag` has `*string` pointers - used in responses
3. **Image struct**: Fields like `Id`, `Name`, `State` are `*string` pointers
4. **Generated SDK location**: `numspot/` package with `types.gen.go`, `api.gen.go`, `client.go`, `helpers.go`
5. **WARNING in generated files**: OpenAPI 3.1.x spec generates a warning comment that must be removed with `sed`
6. **ClientWithResponses**: The generated client type, not `Client`
7. **SpaceId conversion pattern**:
   ```go
   var spaceUuid openapi_types.UUID
   err := spaceUuid.UnmarshalText([]byte(spaceId))
   ```
8. **CreateTags API**: Uses `ResourceTag` (with string fields), not `Tag` (with pointer fields)
9. **ReadImagesParams**: Uses `Ids` for image IDs, `AccountAliases` for owners (no `AccountIds`)
10. **CreateVms response**: `JSON201` is a single `Vm` (alias for `CreateVms201Response`), not an array
11. **DeleteVm API**: Named `DeleteVmsWithResponse` (plural)
12. **Numspot host**: Use `.com` not `.internal` for API calls (even for preprod)

---

## File Structure

```
numspot-packer-plugin/
├── numspot/                          # SDK package (Phase 1 complete)
│   ├── client.go                     # OAuth2 client with token management
│   ├── client_test.go                # Unit tests (all passing)
│   ├── helpers.go                    # Wait helpers
│   ├── integration_test.go           # Integration tests
│   ├── api.gen.go                    # Generated API client
│   └── types.gen.go                  # Generated types
├── builder/
│   ├── common/                       # Common builder code (complete)
│   │   ├── access_config.go          # OAuth2 config
│   │   ├── artifact.go               # Image artifact
│   │   ├── block_device.go           # Block device config
│   │   ├── image_config.go           # Image configuration
│   │   ├── image_filter.go           # Image lookup
│   │   ├── interpolate_build_info.go # Build info extraction
│   │   ├── run_config.go             # Run configuration
│   │   ├── ssh.go                    # SSH host helper
│   │   ├── state.go                  # Wait functions
│   │   ├── step_*.go                 # All step files
│   │   └── tags.go                   # Tag helpers
│   └── bsu/                          # BSU builder (complete)
│       ├── builder.go                # Main builder
│       └── step_create_image.go      # Image creation step
├── version/
│   └── version.go
├── main.go
├── go.mod
├── .env                              # Credentials (gitignored)
├── .gitignore
└── todo.md
```

---

## Build Status

**Current Status**: ✅ BUILD SUCCESSFUL

```
go build ./...                        → ✅ BUILD SUCCESS
go test ./... -short                  → ✅ All unit tests passing
go test -tags=integration ./numspot/... → ✅ Auth test passing, ❌ API calls 403
```

**Verified**:
- ✅ Code compiles
- ✅ Unit tests pass (mock HTTP server)
- ✅ OAuth2 authentication against real Numspot preprod API
- ✅ Token acquisition and expiration handling

**Blocked by permissions**:
- ❌ ReadImages - 403 Forbidden
- ❌ ReadSubnets - 403 Forbidden
- ❌ CreateKeypair - 403 Forbidden

---

## Future Work: Additional Builders

The Outscale plugin has 4 builders. We only ported `bsu` for the initial release.

| Builder | Status | Description |
|---------|--------|-------------|
| **bsu** | ✅ Done | Standard: Launch VM → provision → create image |
| **bsusurrogate** | ⏳ Future | Build image from volume using ephemeral instance |
| **bsuvolume** | ⏳ Future | Build volumes only (no bootable image) |
| **chroot** | ⏳ Future | Fast builds without launching instances |

These can be added later if customers need them.

---

## Next Steps

1. **Run full integration tests** (takes 15-20 min): `make test-integration`
2. **Test full Packer build** end-to-end
3. **Write documentation** (Phase 5)
