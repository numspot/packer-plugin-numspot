package bsu

import (
	"testing"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

const (
	testClientID     = "af727e6f-a900-41f0-b83e-b5614f9ac00a"
	testClientSecret = "test-secret"
	testSpaceID      = "0b916605-fee3-4aa4-9da1-851604a5f215"
	testSourceImage  = "foo"
	testVMType       = "foo"
	testSSHUsername  = "root"
	testImageName    = "foo"

	keyClientID     = "client_id"
	keyClientSecret = "client_secret"
	keySpaceID      = "space_id"
	keySourceImage  = "source_image"
	keyVMType       = "vm_type"
	keySSHUsername  = "ssh_username"
	keyImageName    = "image_name"
)

func testConfig() map[string]interface{} {
	return map[string]interface{}{
		keyClientID:     testClientID,
		keyClientSecret: testClientSecret,
		keySpaceID:      testSpaceID,
		keySourceImage:  testSourceImage,
		keyVMType:       testVMType,
		keySSHUsername:  testSSHUsername,
		keyImageName:    testImageName,
	}
}

func TestBuilder_ImplementsBuilder(t *testing.T) {
	var raw interface{} = &Builder{}
	if _, ok := raw.(packersdk.Builder); !ok {
		t.Fatalf("Builder should be a builder")
	}
}

func TestBuilder_Prepare_BadType(t *testing.T) {
	b := &Builder{}
	c := map[string]interface{}{
		keyClientID: []string{},
	}

	_, warnings, err := b.Prepare(c)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err == nil {
		t.Fatalf("prepare should fail")
	}
}

func TestBuilderPrepare_ImageName(t *testing.T) {
	var b Builder
	config := testConfig()

	config[keyImageName] = testImageName
	_, warnings, err := b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err != nil {
		t.Fatalf("should not have error: %s", err)
	}

	config[keyImageName] = "foo {{"
	b = Builder{}
	_, warnings, err = b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err == nil {
		t.Fatal("should have error")
	}

	delete(config, keyImageName)
	b = Builder{}
	_, warnings, err = b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err == nil {
		t.Fatal("should have error")
	}
}

func TestBuilderPrepare_InvalidKey(t *testing.T) {
	var b Builder
	config := testConfig()

	config["i_should_not_be_valid"] = true
	_, warnings, err := b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err == nil {
		t.Fatal("should have error")
	}
}

func TestBuilderPrepare_InvalidShutdownBehavior(t *testing.T) {
	var b Builder
	config := testConfig()

	config["shutdown_behavior"] = "terminate"
	_, warnings, err := b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err != nil {
		t.Fatalf("should not have error: %s", err)
	}

	config["shutdown_behavior"] = "stop"
	_, warnings, err = b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err != nil {
		t.Fatalf("should not have error: %s", err)
	}

	config["shutdown_behavior"] = "foobar"
	_, warnings, err = b.Prepare(config)
	if len(warnings) > 0 {
		t.Fatalf("bad: %#v", warnings)
	}
	if err == nil {
		t.Fatal("should have error")
	}
}
