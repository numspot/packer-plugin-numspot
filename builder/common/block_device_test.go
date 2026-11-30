package common

import (
	"reflect"
	"testing"

	"github.com/numspot/numspot-plugin-packer/numspot"
)

func ptrTo[T any](t T) *T {
	return &t
}

const (
	testDeviceName = "/dev/sdb"
	testSnapshotID = "snap-1234"
	testVolumeSize = 8
	testIOPS       = 1000
)

func TestBlockDevice_LaunchDevices(t *testing.T) {
	cases := []struct {
		Config *BlockDevice
		Result numspot.BlockDeviceMappingVmCreation
	}{
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				SnapshotID:         testSnapshotID,
				VolumeType:         VolumeTypeStandard,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					SnapshotId:         ptrTo(testSnapshotID),
					VolumeType:         ptrTo(VolumeTypeStandard),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName: testDeviceName,
				VolumeSize: testVolumeSize,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(false),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeIo1,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
				IOPS:               testIOPS,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeIo1),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
					Iops:               ptrTo(testIOPS),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeGp2,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeGp2),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeGp2,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeGp2),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeStandard,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingVmCreation{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeStandard),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
	}

	for _, tc := range cases {

		launchBlockDevices := LaunchBlockDevices{
			LaunchMappings: []BlockDevice{*tc.Config},
		}

		expected := []numspot.BlockDeviceMappingVmCreation{tc.Result}

		launchResults := launchBlockDevices.BuildNumspotLaunchDevices()
		if !reflect.DeepEqual(expected, launchResults) {
			t.Fatalf("Bad block device, \nexpected: %#v\n\ngot: %#v",
				expected, launchResults)
		}
	}
}

func TestBlockDevice_Image(t *testing.T) {
	cases := []struct {
		Config *BlockDevice
		Result numspot.BlockDeviceMappingImage
	}{
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				SnapshotID:         testSnapshotID,
				VolumeType:         VolumeTypeStandard,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					SnapshotId:         ptrTo(testSnapshotID),
					VolumeType:         ptrTo(VolumeTypeStandard),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeIo1,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
				IOPS:               testIOPS,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeIo1),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
					Iops:               ptrTo(testIOPS),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeGp2,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeGp2),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeGp2,
				VolumeSize:         testVolumeSize,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeGp2),
					VolumeSize:         ptrTo(testVolumeSize),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
		{
			Config: &BlockDevice{
				DeviceName:         testDeviceName,
				VolumeType:         VolumeTypeStandard,
				DeleteOnVMDeletion: true,
			},

			Result: numspot.BlockDeviceMappingImage{
				DeviceName: ptrTo(testDeviceName),
				Bsu: &numspot.BsuToCreate{
					VolumeType:         ptrTo(VolumeTypeStandard),
					DeleteOnVmDeletion: ptrTo(true),
				},
			},
		},
	}

	for i, tc := range cases {
		imageBlockDevices := ImageBlockDevices{
			ImageMappings: []BlockDevice{*tc.Config},
		}

		expected := []numspot.BlockDeviceMappingImage{tc.Result}

		imageResults := imageBlockDevices.BuildNumspotImageDevices()
		if !reflect.DeepEqual(expected, imageResults) {
			t.Fatalf("%d - Bad block device, \nexpected: %+#v\n\ngot: %+#v",
				i, expected, imageResults)
		}
	}
}
