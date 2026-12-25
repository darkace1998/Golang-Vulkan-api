package vulkan

import (
	"errors"
	"fmt"
	"testing"
	"unsafe"
)

// rayGenSpirv is the SPIR-V (glslangValidator -V --target-env vulkan1.2,
// spirv-opt -O) for:
//
//	#version 460
//	#extension GL_EXT_ray_tracing : require
//	layout(binding = 0) uniform accelerationStructureEXT scene;
//	layout(binding = 1) buffer Out { uint hits[]; };
//	layout(location = 0) rayPayloadEXT uint payload;
//	void main() {
//	    traceRayEXT(scene, gl_RayFlagsNoneEXT, 0xff, 0, 0, 0, vec3(10.0 * gl_LaunchIDEXT.x, 0.0, -1.0), 0.0, vec3(0.0, 0.0, 1.0), 10.0, 0);
//	    hits[gl_LaunchIDEXT.x] = payload;
//	}
var rayGenSpirv = []uint32{
	0x07230203, 0x00010500, 0x0008000b, 0x0000002a, 0x00000000, 0x00020011, 0x0000117f, 0x0006000a,
	0x5f565053, 0x5f52484b, 0x5f796172, 0x63617274, 0x00676e69, 0x0006000b, 0x00000001, 0x4c534c47,
	0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0009000f, 0x000014c1,
	0x00000004, 0x6e69616d, 0x00000000, 0x00000008, 0x00000011, 0x00000020, 0x00000024, 0x00030003,
	0x00000002, 0x000001cc, 0x00060004, 0x455f4c47, 0x725f5458, 0x745f7961, 0x69636172, 0x0000676e,
	0x00040005, 0x00000004, 0x6e69616d, 0x00000000, 0x00040005, 0x00000008, 0x6e656373, 0x00000065,
	0x00060005, 0x00000011, 0x4c5f6c67, 0x636e7561, 0x45444968, 0x00005458, 0x00040005, 0x00000020,
	0x6c796170, 0x0064616f, 0x00030005, 0x00000022, 0x0074754f, 0x00050006, 0x00000022, 0x00000000,
	0x73746968, 0x00000000, 0x00030005, 0x00000024, 0x00000000, 0x00040047, 0x00000008, 0x00000021,
	0x00000000, 0x00040047, 0x00000008, 0x00000022, 0x00000000, 0x00040047, 0x00000011, 0x0000000b,
	0x000014c7, 0x00040047, 0x00000021, 0x00000006, 0x00000004, 0x00030047, 0x00000022, 0x00000002,
	0x00050048, 0x00000022, 0x00000000, 0x00000023, 0x00000000, 0x00040047, 0x00000024, 0x00000021,
	0x00000001, 0x00040047, 0x00000024, 0x00000022, 0x00000000, 0x00020013, 0x00000002, 0x00030021,
	0x00000003, 0x00000002, 0x000214dd, 0x00000006, 0x00040020, 0x00000007, 0x00000000, 0x00000006,
	0x0004003b, 0x00000007, 0x00000008, 0x00000000, 0x00040015, 0x0000000a, 0x00000020, 0x00000000,
	0x0004002b, 0x0000000a, 0x0000000b, 0x00000000, 0x0004002b, 0x0000000a, 0x0000000c, 0x000000ff,
	0x00030016, 0x0000000d, 0x00000020, 0x0004002b, 0x0000000d, 0x0000000e, 0x41200000, 0x00040017,
	0x0000000f, 0x0000000a, 0x00000003, 0x00040020, 0x00000010, 0x00000001, 0x0000000f, 0x0004003b,
	0x00000010, 0x00000011, 0x00000001, 0x00040020, 0x00000012, 0x00000001, 0x0000000a, 0x0004002b,
	0x0000000d, 0x00000017, 0x00000000, 0x0004002b, 0x0000000d, 0x00000018, 0xbf800000, 0x00040017,
	0x00000019, 0x0000000d, 0x00000003, 0x0004002b, 0x0000000d, 0x0000001b, 0x3f800000, 0x0006002c,
	0x00000019, 0x0000001c, 0x00000017, 0x00000017, 0x0000001b, 0x00040015, 0x0000001d, 0x00000020,
	0x00000001, 0x0004002b, 0x0000001d, 0x0000001e, 0x00000000, 0x00040020, 0x0000001f, 0x000014da,
	0x0000000a, 0x0004003b, 0x0000001f, 0x00000020, 0x000014da, 0x0003001d, 0x00000021, 0x0000000a,
	0x0003001e, 0x00000022, 0x00000021, 0x00040020, 0x00000023, 0x0000000c, 0x00000022, 0x0004003b,
	0x00000023, 0x00000024, 0x0000000c, 0x00040020, 0x00000028, 0x0000000c, 0x0000000a, 0x00050036,
	0x00000002, 0x00000004, 0x00000000, 0x00000003, 0x000200f8, 0x00000005, 0x0004003d, 0x00000006,
	0x00000009, 0x00000008, 0x00050041, 0x00000012, 0x00000013, 0x00000011, 0x0000000b, 0x0004003d,
	0x0000000a, 0x00000014, 0x00000013, 0x00040070, 0x0000000d, 0x00000015, 0x00000014, 0x00050085,
	0x0000000d, 0x00000016, 0x0000000e, 0x00000015, 0x00060050, 0x00000019, 0x0000001a, 0x00000016,
	0x00000017, 0x00000018, 0x000c115d, 0x00000009, 0x0000000b, 0x0000000c, 0x0000000b, 0x0000000b,
	0x0000000b, 0x0000001a, 0x00000017, 0x0000001c, 0x0000000e, 0x00000020, 0x0004003d, 0x0000000a,
	0x00000027, 0x00000020, 0x00060041, 0x00000028, 0x00000029, 0x00000024, 0x0000001e, 0x00000014,
	0x0003003e, 0x00000029, 0x00000027, 0x000100fd, 0x00010038,
}

// rayMissSpirv is the SPIR-V (glslangValidator -V --target-env vulkan1.2,
// spirv-opt -O) for:
//
//	#version 460
//	#extension GL_EXT_ray_tracing : require
//	layout(location = 0) rayPayloadInEXT uint payload;
//	void main() { payload = 0xffff; }
var rayMissSpirv = []uint32{
	0x07230203, 0x00010500, 0x0008000b, 0x0000000a, 0x00000000, 0x00020011, 0x0000117f, 0x0006000a,
	0x5f565053, 0x5f52484b, 0x5f796172, 0x63617274, 0x00676e69, 0x0006000b, 0x00000001, 0x4c534c47,
	0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0006000f, 0x000014c5,
	0x00000004, 0x6e69616d, 0x00000000, 0x00000008, 0x00030003, 0x00000002, 0x000001cc, 0x00060004,
	0x455f4c47, 0x725f5458, 0x745f7961, 0x69636172, 0x0000676e, 0x00040005, 0x00000004, 0x6e69616d,
	0x00000000, 0x00040005, 0x00000008, 0x6c796170, 0x0064616f, 0x00020013, 0x00000002, 0x00030021,
	0x00000003, 0x00000002, 0x00040015, 0x00000006, 0x00000020, 0x00000000, 0x00040020, 0x00000007,
	0x000014de, 0x00000006, 0x0004003b, 0x00000007, 0x00000008, 0x000014de, 0x0004002b, 0x00000006,
	0x00000009, 0x0000ffff, 0x00050036, 0x00000002, 0x00000004, 0x00000000, 0x00000003, 0x000200f8,
	0x00000005, 0x0003003e, 0x00000008, 0x00000009, 0x000100fd, 0x00010038,
}

// rayTriangleHitSpirv is the SPIR-V (glslangValidator -V --target-env vulkan1.2,
// spirv-opt -O) for:
//
//	#version 460
//	#extension GL_EXT_ray_tracing : require
//	layout(location = 0) rayPayloadInEXT uint payload;
//	void main() { payload = 100 + gl_InstanceCustomIndexEXT; }
var rayTriangleHitSpirv = []uint32{
	0x07230203, 0x00010500, 0x0008000b, 0x00000010, 0x00000000, 0x00020011, 0x0000117f, 0x0006000a,
	0x5f565053, 0x5f52484b, 0x5f796172, 0x63617274, 0x00676e69, 0x0006000b, 0x00000001, 0x4c534c47,
	0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0007000f, 0x000014c4,
	0x00000004, 0x6e69616d, 0x00000000, 0x00000008, 0x0000000c, 0x00030003, 0x00000002, 0x000001cc,
	0x00060004, 0x455f4c47, 0x725f5458, 0x745f7961, 0x69636172, 0x0000676e, 0x00040005, 0x00000004,
	0x6e69616d, 0x00000000, 0x00040005, 0x00000008, 0x6c796170, 0x0064616f, 0x00090005, 0x0000000c,
	0x495f6c67, 0x6174736e, 0x4365636e, 0x6f747375, 0x646e496d, 0x58457865, 0x00000054, 0x00040047,
	0x0000000c, 0x0000000b, 0x000014cf, 0x00020013, 0x00000002, 0x00030021, 0x00000003, 0x00000002,
	0x00040015, 0x00000006, 0x00000020, 0x00000000, 0x00040020, 0x00000007, 0x000014de, 0x00000006,
	0x0004003b, 0x00000007, 0x00000008, 0x000014de, 0x00040015, 0x00000009, 0x00000020, 0x00000001,
	0x0004002b, 0x00000009, 0x0000000a, 0x00000064, 0x00040020, 0x0000000b, 0x00000001, 0x00000009,
	0x0004003b, 0x0000000b, 0x0000000c, 0x00000001, 0x00050036, 0x00000002, 0x00000004, 0x00000000,
	0x00000003, 0x000200f8, 0x00000005, 0x0004003d, 0x00000009, 0x0000000d, 0x0000000c, 0x00050080,
	0x00000009, 0x0000000e, 0x0000000a, 0x0000000d, 0x0004007c, 0x00000006, 0x0000000f, 0x0000000e,
	0x0003003e, 0x00000008, 0x0000000f, 0x000100fd, 0x00010038,
}

// rayBoxHitSpirv is the SPIR-V (glslangValidator -V --target-env vulkan1.2,
// spirv-opt -O) for:
//
//	#version 460
//	#extension GL_EXT_ray_tracing : require
//	layout(location = 0) rayPayloadInEXT uint payload;
//	void main() { payload = 1000 + gl_InstanceCustomIndexEXT; }
var rayBoxHitSpirv = []uint32{
	0x07230203, 0x00010500, 0x0008000b, 0x00000010, 0x00000000, 0x00020011, 0x0000117f, 0x0006000a,
	0x5f565053, 0x5f52484b, 0x5f796172, 0x63617274, 0x00676e69, 0x0006000b, 0x00000001, 0x4c534c47,
	0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0007000f, 0x000014c4,
	0x00000004, 0x6e69616d, 0x00000000, 0x00000008, 0x0000000c, 0x00030003, 0x00000002, 0x000001cc,
	0x00060004, 0x455f4c47, 0x725f5458, 0x745f7961, 0x69636172, 0x0000676e, 0x00040005, 0x00000004,
	0x6e69616d, 0x00000000, 0x00040005, 0x00000008, 0x6c796170, 0x0064616f, 0x00090005, 0x0000000c,
	0x495f6c67, 0x6174736e, 0x4365636e, 0x6f747375, 0x646e496d, 0x58457865, 0x00000054, 0x00040047,
	0x0000000c, 0x0000000b, 0x000014cf, 0x00020013, 0x00000002, 0x00030021, 0x00000003, 0x00000002,
	0x00040015, 0x00000006, 0x00000020, 0x00000000, 0x00040020, 0x00000007, 0x000014de, 0x00000006,
	0x0004003b, 0x00000007, 0x00000008, 0x000014de, 0x00040015, 0x00000009, 0x00000020, 0x00000001,
	0x0004002b, 0x00000009, 0x0000000a, 0x000003e8, 0x00040020, 0x0000000b, 0x00000001, 0x00000009,
	0x0004003b, 0x0000000b, 0x0000000c, 0x00000001, 0x00050036, 0x00000002, 0x00000004, 0x00000000,
	0x00000003, 0x000200f8, 0x00000005, 0x0004003d, 0x00000009, 0x0000000d, 0x0000000c, 0x00050080,
	0x00000009, 0x0000000e, 0x0000000a, 0x0000000d, 0x0004007c, 0x00000006, 0x0000000f, 0x0000000e,
	0x0003003e, 0x00000008, 0x0000000f, 0x000100fd, 0x00010038,
}

// rayBoxIntersectionSpirv is the SPIR-V (glslangValidator -V --target-env vulkan1.2,
// spirv-opt -O) for:
//
//	#version 460
//	#extension GL_EXT_ray_tracing : require
//	void main() { reportIntersectionEXT(1.0, 0); }
var rayBoxIntersectionSpirv = []uint32{
	0x07230203, 0x00010500, 0x0008000b, 0x0000000c, 0x00000000, 0x00020011, 0x0000117f, 0x0006000a,
	0x5f565053, 0x5f52484b, 0x5f796172, 0x63617274, 0x00676e69, 0x0006000b, 0x00000001, 0x4c534c47,
	0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0005000f, 0x000014c2,
	0x00000004, 0x6e69616d, 0x00000000, 0x00030003, 0x00000002, 0x000001cc, 0x00060004, 0x455f4c47,
	0x725f5458, 0x745f7961, 0x69636172, 0x0000676e, 0x00040005, 0x00000004, 0x6e69616d, 0x00000000,
	0x00020013, 0x00000002, 0x00030021, 0x00000003, 0x00000002, 0x00030016, 0x00000006, 0x00000020,
	0x0004002b, 0x00000006, 0x00000007, 0x3f800000, 0x00040015, 0x00000008, 0x00000020, 0x00000000,
	0x0004002b, 0x00000008, 0x00000009, 0x00000000, 0x00020014, 0x0000000a, 0x00050036, 0x00000002,
	0x00000004, 0x00000000, 0x00000003, 0x000200f8, 0x00000005, 0x000514d6, 0x0000000a, 0x0000000b,
	0x00000007, 0x00000009, 0x000100fd, 0x00010038,
}

// setupRayTracingDevice is like setupIntegrationDevice, but enables the ray
// tracing extensions and features, or skips the test if they are missing.
func setupRayTracingDevice(t *testing.T) *integrationDevice {
	t.Helper()
	env := setupIntegrationDevice(t)
	extensions := []string{
		"VK_KHR_acceleration_structure", "VK_KHR_deferred_host_operations",
		"VK_KHR_ray_tracing_pipeline", "VK_KHR_pipeline_library",
	}
	available, err := EnumerateDeviceExtensionProperties(env.physicalDevice, "")
	if err != nil {
		t.Fatalf("EnumerateDeviceExtensionProperties failed: %v", err)
	}
	for _, name := range extensions {
		if !IsExtensionSupported(name, available) {
			t.Skipf("%s is not supported", name)
		}
	}
	device, err := CreateDevice(env.physicalDevice, &DeviceCreateInfo{
		QueueCreateInfos:            []DeviceQueueCreateInfo{{QueueFamilyIndex: 0, QueuePriorities: []float32{1.0}}},
		EnabledExtensionNames:       extensions,
		EnabledVulkan12Features:     &PhysicalDeviceVulkan12Features{BufferDeviceAddress: true},
		EnableAccelerationStructure: true,
		EnableRayTracingPipeline:    true,
	})
	if err != nil {
		t.Fatalf("CreateDevice failed: %v", err)
	}
	t.Cleanup(func() { DestroyDevice(device) })
	env.device = device
	env.queue = GetDeviceQueue(device, 0, 0)
	return env
}

// createAddressBuffer creates a host-visible buffer with a device address and
// copies data to its start. The returned address is aligned to 256 bytes.
func (env *integrationDevice) createAddressBuffer(t *testing.T, size DeviceSize, usage BufferUsageFlags, data []byte) (Buffer, DeviceMemory, DeviceAddress) {
	t.Helper()
	const alignment = 256
	buffer, err := CreateBuffer(env.device, &BufferCreateInfo{Size: size, Usage: usage | BufferUsageShaderDeviceAddressBit})
	if err != nil {
		t.Fatalf("CreateBuffer failed: %v", err)
	}
	t.Cleanup(func() { DestroyBuffer(env.device, buffer) })
	reqs := GetBufferMemoryRequirements(env.device, buffer)
	index, found := FindMemoryType(env.memProps, reqs.MemoryTypeBits, MemoryPropertyHostVisibleBit|MemoryPropertyHostCoherentBit)
	if !found {
		t.Fatal("no host-visible memory type")
	}
	memory, err := AllocateMemory(env.device, &MemoryAllocateInfo{
		AllocationSize: reqs.Size + alignment, MemoryTypeIndex: index, Flags: MemoryAllocateDeviceAddressBit,
	})
	if err != nil {
		t.Fatalf("AllocateMemory failed: %v", err)
	}
	t.Cleanup(func() { FreeMemory(env.device, memory) })
	if err := BindBufferMemory(env.device, buffer, memory, 0); err != nil {
		t.Fatalf("BindBufferMemory failed: %v", err)
	}
	address := GetBufferDeviceAddress(env.device, buffer)
	if address == 0 || address%alignment != 0 {
		t.Skipf("buffer address %#x is not aligned to %d", address, alignment)
	}
	if len(data) > 0 {
		ptr, err := MapMemory(env.device, memory, 0, size, 0)
		if err != nil {
			t.Fatalf("MapMemory failed: %v", err)
		}
		copy(unsafe.Slice((*byte)(ptr), int(size)), data)
		UnmapMemory(env.device, memory)
	}
	return buffer, memory, address
}

func bytesOf[T any](values []T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&values[0])), len(values)*int(unsafe.Sizeof(values[0])))
}

// buildAccelerationStructure creates the structure described by info, builds
// it, and returns it with its address.
func (env *integrationDevice) buildAccelerationStructure(t *testing.T, info AccelerationStructureBuildGeometryInfoKHR) (AccelerationStructureKHR, DeviceAddress) {
	t.Helper()
	sizes, err := GetAccelerationStructureBuildSizesKHR(env.device, &info, nil)
	if err != nil {
		t.Fatalf("GetAccelerationStructureBuildSizesKHR failed: %v", err)
	}
	if sizes.AccelerationStructureSize == 0 || sizes.BuildScratchSize == 0 {
		t.Fatalf("implausible build sizes %+v", sizes)
	}
	storage, _, _ := env.createAddressBuffer(t, sizes.AccelerationStructureSize, BufferUsageAccelerationStructureStorageBitKHR, nil)
	_, _, info.ScratchData = env.createAddressBuffer(t, sizes.BuildScratchSize, BufferUsageStorageBufferBit, nil)

	info.DstAccelerationStructure, err = CreateAccelerationStructureKHR(env.device, &AccelerationStructureCreateInfoKHR{
		Buffer: storage, Size: sizes.AccelerationStructureSize, Type: info.Type,
	})
	if err != nil {
		t.Fatalf("CreateAccelerationStructureKHR failed: %v", err)
	}
	t.Cleanup(func() { DestroyAccelerationStructureKHR(env.device, info.DstAccelerationStructure) })

	funcs, err := LoadAccelerationStructureFunctions(env.device)
	if err != nil {
		t.Fatalf("LoadAccelerationStructureFunctions failed: %v", err)
	}
	env.recordAndSubmit(t, func(cb CommandBuffer) {
		if err := funcs.CmdBuildAccelerationStructuresKHR(cb, []AccelerationStructureBuildGeometryInfoKHR{info}); err != nil {
			t.Fatalf("CmdBuildAccelerationStructuresKHR failed: %v", err)
		}
	})
	address := GetAccelerationStructureDeviceAddressKHR(env.device, info.DstAccelerationStructure)
	if address == 0 {
		t.Fatal("GetAccelerationStructureDeviceAddressKHR returned 0")
	}
	return info.DstAccelerationStructure, address
}

// TestIntegrationRayTracing builds bottom-level structures from triangles and
// from boxes and a top-level structure from instances of them. It traces rays
// with a pipeline whose miss and hit shaders come from a pipeline library, and
// checks what every ray hit.
func TestIntegrationRayTracing(t *testing.T) {
	env := setupRayTracingDevice(t)
	const inputUsage = BufferUsageAccelerationStructureBuildInputReadOnlyBitKHR

	_, _, vertices := env.createAddressBuffer(t, 48, inputUsage,
		bytesOf([]float32{9, 9, 9 /* unused */, -1, -1, 0, 1, -1, 0, 0, 1, 0}))
	_, _, indices := env.createAddressBuffer(t, 12, inputUsage, bytesOf([]uint32{0, 1, 2}))
	_, triangle := env.buildAccelerationStructure(t, AccelerationStructureBuildGeometryInfoKHR{
		Type:  AccelerationStructureTypeBottomLevelKHR,
		Flags: BuildAccelerationStructurePreferFastTraceBitKHR,
		Geometries: []AccelerationStructureGeometryKHR{{
			Flags: GeometryOpaqueBitKHR,
			Triangles: &AccelerationStructureGeometryTrianglesDataKHR{
				VertexFormat: FormatR32G32B32Sfloat, VertexData: vertices, VertexStride: 12, MaxVertex: 3,
				IndexType: IndexTypeUint32, IndexData: indices,
			},
		}},
		Ranges: []AccelerationStructureBuildRangeInfoKHR{{PrimitiveCount: 1, FirstVertex: 1}},
	})

	_, _, boxes := env.createAddressBuffer(t, 24, inputUsage,
		bytesOf([]AabbPositionsKHR{{MinX: -1, MinY: -1, MinZ: -0.5, MaxX: 1, MaxY: 1, MaxZ: 0.5}}))
	_, box := env.buildAccelerationStructure(t, AccelerationStructureBuildGeometryInfoKHR{
		Type: AccelerationStructureTypeBottomLevelKHR,
		Geometries: []AccelerationStructureGeometryKHR{{
			Flags: GeometryOpaqueBitKHR,
			Aabbs: &AccelerationStructureGeometryAabbsDataKHR{Data: boxes, Stride: 24},
		}},
		Ranges: []AccelerationStructureBuildRangeInfoKHR{{PrimitiveCount: 1}},
	})

	// Rays start at x = 0, 10, 20 and 30; nothing is placed at 10.
	at := func(x float32) TransformMatrixKHR {
		transform := IdentityTransformKHR()
		transform[0][3] = x
		return transform
	}
	instances, err := EncodeAccelerationStructureInstancesKHR([]AccelerationStructureInstanceKHR{
		{Transform: at(0), InstanceCustomIndex: 5, Mask: 0xff, AccelerationStructureReference: triangle},
		{Transform: at(20), InstanceCustomIndex: 6, Mask: 0xff, AccelerationStructureReference: triangle,
			Flags: GeometryInstanceTriangleFacingCullDisableBitKHR},
		{Transform: at(30), InstanceCustomIndex: 7, Mask: 0xff, AccelerationStructureReference: box,
			InstanceShaderBindingTableRecordOffset: 1},
	})
	if err != nil {
		t.Fatalf("EncodeAccelerationStructureInstancesKHR failed: %v", err)
	}
	_, _, instanceData := env.createAddressBuffer(t, DeviceSize(len(instances)), inputUsage, instances)
	scene, _ := env.buildAccelerationStructure(t, AccelerationStructureBuildGeometryInfoKHR{
		Type: AccelerationStructureTypeTopLevelKHR,
		Geometries: []AccelerationStructureGeometryKHR{{
			Instances: &AccelerationStructureGeometryInstancesDataKHR{Data: instanceData},
		}},
		Ranges: []AccelerationStructureBuildRangeInfoKHR{{PrimitiveCount: 3}},
	})

	// Descriptors
	setLayout, err := CreateDescriptorSetLayout(env.device, &DescriptorSetLayoutCreateInfo{Bindings: []DescriptorSetLayoutBinding{
		{Binding: 0, DescriptorType: DescriptorTypeAccelerationStructureKHR, DescriptorCount: 1, StageFlags: ShaderStageRaygenBitKHR},
		{Binding: 1, DescriptorType: DescriptorTypeStorageBuffer, DescriptorCount: 1, StageFlags: ShaderStageRaygenBitKHR},
	}})
	if err != nil {
		t.Fatalf("CreateDescriptorSetLayout failed: %v", err)
	}
	defer DestroyDescriptorSetLayout(env.device, setLayout)
	pool, err := CreateDescriptorPool(env.device, &DescriptorPoolCreateInfo{MaxSets: 1, PoolSizes: []DescriptorPoolSize{
		{Type: DescriptorTypeAccelerationStructureKHR, DescriptorCount: 1}, {Type: DescriptorTypeStorageBuffer, DescriptorCount: 1},
	}})
	if err != nil {
		t.Fatalf("CreateDescriptorPool failed: %v", err)
	}
	defer DestroyDescriptorPool(env.device, pool)
	sets, err := AllocateDescriptorSets(env.device, &DescriptorSetAllocateInfo{DescriptorPool: pool, SetLayouts: []DescriptorSetLayout{setLayout}})
	if err != nil {
		t.Fatalf("AllocateDescriptorSets failed: %v", err)
	}
	const rayCount = 4
	output, outputMemory := env.createHostBuffer(t, rayCount*4, BufferUsageStorageBufferBit)
	UpdateDescriptorSets(env.device, []WriteDescriptorSet{
		{DstSet: sets[0], DstBinding: 0, DescriptorType: DescriptorTypeAccelerationStructureKHR, AccelerationStructures: []AccelerationStructureKHR{scene}},
		{DstSet: sets[0], DstBinding: 1, DescriptorType: DescriptorTypeStorageBuffer, BufferInfo: []DescriptorBufferInfo{{Buffer: output, Range: rayCount * 4}}},
	}, nil)

	// Pipelines
	layout, err := CreatePipelineLayout(env.device, &PipelineLayoutCreateInfo{SetLayouts: []DescriptorSetLayout{setLayout}})
	if err != nil {
		t.Fatalf("CreatePipelineLayout failed: %v", err)
	}
	defer DestroyPipelineLayout(env.device, layout)
	stage := func(flag ShaderStageFlags, code []uint32) PipelineShaderStageCreateInfo {
		module, err := CreateShaderModule(env.device, &ShaderModuleCreateInfo{Code: code})
		if err != nil {
			t.Fatalf("CreateShaderModule failed: %v", err)
		}
		t.Cleanup(func() { DestroyShaderModule(env.device, module) })
		return PipelineShaderStageCreateInfo{Stage: flag, Module: module, Name: "main"}
	}
	const unused = ShaderUnusedKHR
	payload := &RayTracingPipelineInterfaceCreateInfoKHR{MaxPipelineRayPayloadSize: 4, MaxPipelineRayHitAttributeSize: 8}
	libraries, err := CreateRayTracingPipelinesKHR(env.device, nil, []RayTracingPipelineCreateInfoKHR{{
		Flags: PipelineCreateLibraryBitKHR,
		Stages: []PipelineShaderStageCreateInfo{
			stage(ShaderStageMissBitKHR, rayMissSpirv),
			stage(ShaderStageClosestHitBitKHR, rayTriangleHitSpirv),
			stage(ShaderStageClosestHitBitKHR, rayBoxHitSpirv),
			stage(ShaderStageIntersectionBitKHR, rayBoxIntersectionSpirv),
		},
		Groups: []RayTracingShaderGroupCreateInfoKHR{
			{Type: RayTracingShaderGroupTypeGeneralKHR, GeneralShader: 0, ClosestHitShader: unused, AnyHitShader: unused, IntersectionShader: unused},
			{Type: RayTracingShaderGroupTypeTrianglesHitGroupKHR, GeneralShader: unused, ClosestHitShader: 1, AnyHitShader: unused, IntersectionShader: unused},
			{Type: RayTracingShaderGroupTypeProceduralHitGroupKHR, GeneralShader: unused, ClosestHitShader: 2, AnyHitShader: unused, IntersectionShader: 3},
		},
		MaxPipelineRayRecursionDepth: 1, LibraryInterface: payload, Layout: layout,
	}})
	if err != nil {
		t.Fatalf("creating the pipeline library failed: %v", err)
	}
	defer DestroyPipeline(env.device, libraries[0])
	pipelines, err := CreateRayTracingPipelinesKHR(env.device, nil, []RayTracingPipelineCreateInfoKHR{{
		Stages: []PipelineShaderStageCreateInfo{stage(ShaderStageRaygenBitKHR, rayGenSpirv)},
		Groups: []RayTracingShaderGroupCreateInfoKHR{
			{Type: RayTracingShaderGroupTypeGeneralKHR, GeneralShader: 0, ClosestHitShader: unused, AnyHitShader: unused, IntersectionShader: unused},
		},
		MaxPipelineRayRecursionDepth: 1, LibraryInterface: payload, Layout: layout,
		LibraryInfo: &PipelineLibraryCreateInfoKHR{Libraries: libraries},
	}})
	if err != nil {
		t.Fatalf("linking the pipeline library failed: %v", err)
	}
	defer DestroyPipeline(env.device, pipelines[0])

	// Shader binding table: raygen, miss, and two hit records.
	limits := GetPhysicalDeviceRayTracingPipelinePropertiesKHR(env.physicalDevice)
	handles, err := GetRayTracingShaderGroupHandlesKHR(env.device, pipelines[0], 0, 4, limits.ShaderGroupHandleSize)
	if err != nil {
		t.Fatalf("GetRayTracingShaderGroupHandlesKHR failed: %v", err)
	}
	alignUp := func(size, alignment uint32) uint32 { return (size + alignment - 1) / alignment * alignment }
	stride := alignUp(limits.ShaderGroupHandleSize, limits.ShaderGroupHandleAlignment)
	region := alignUp(2*stride, limits.ShaderGroupBaseAlignment)
	table := make([]byte, 3*region)
	for i, offset := range []uint32{0, region, 2 * region, 2*region + stride} {
		copy(table[offset:], handles[uint32(i)*limits.ShaderGroupHandleSize:][:limits.ShaderGroupHandleSize])
	}
	_, _, sbt := env.createAddressBuffer(t, DeviceSize(len(table)), BufferUsageShaderBindingTableBitKHR, table)
	record := func(index, count uint32) *StridedDeviceAddressRegionKHR {
		return &StridedDeviceAddressRegionKHR{
			DeviceAddress: sbt + DeviceAddress(index*region), Stride: DeviceSize(stride), Size: DeviceSize(count * stride),
		}
	}

	funcs, err := LoadRayTracingPipelineFunctions(env.device)
	if err != nil {
		t.Fatalf("LoadRayTracingPipelineFunctions failed: %v", err)
	}
	env.recordAndSubmit(t, func(cb CommandBuffer) {
		CmdBindPipeline(cb, PipelineBindPointRayTracingKHR, pipelines[0])
		CmdBindDescriptorSets(cb, PipelineBindPointRayTracingKHR, layout, 0, sets, nil)
		funcs.CmdTraceRaysKHR(cb, record(0, 1), record(1, 1), record(2, 2), nil, rayCount, 1, 1)
		CmdPipelineBarrierFull(cb, PipelineStageRayTracingShaderBitKHR, PipelineStageHostBit, 0,
			[]MemoryBarrier{{SrcAccessMask: AccessShaderWriteBit, DstAccessMask: AccessHostReadBit}}, nil, nil)
	})

	ptr, err := MapMemory(env.device, outputMemory, 0, rayCount*4, 0)
	if err != nil {
		t.Fatalf("MapMemory failed: %v", err)
	}
	defer UnmapMemory(env.device, outputMemory)
	got := *(*[rayCount]uint32)(ptr)
	if want := [rayCount]uint32{105, 0xffff, 106, 1007}; got != want {
		t.Errorf("hits = %v, want %v", got, want)
	}
}

// TestIntegrationAccelerationStructureUpdate builds an updatable structure and
// updates it in place.
func TestIntegrationAccelerationStructureUpdate(t *testing.T) {
	env := setupRayTracingDevice(t)
	_, _, vertices := env.createAddressBuffer(t, 36, BufferUsageAccelerationStructureBuildInputReadOnlyBitKHR,
		bytesOf([]float32{-1, -1, 0, 1, -1, 0, 0, 1, 0}))
	info := AccelerationStructureBuildGeometryInfoKHR{
		Type:  AccelerationStructureTypeBottomLevelKHR,
		Flags: BuildAccelerationStructureAllowUpdateBitKHR,
		Geometries: []AccelerationStructureGeometryKHR{{Triangles: &AccelerationStructureGeometryTrianglesDataKHR{
			VertexFormat: FormatR32G32B32Sfloat, VertexData: vertices, VertexStride: 12, MaxVertex: 2, IndexType: IndexTypeNoneKHR,
		}}},
		Ranges: []AccelerationStructureBuildRangeInfoKHR{{PrimitiveCount: 1}},
	}
	sizes, err := GetAccelerationStructureBuildSizesKHR(env.device, &info, []uint32{1})
	if err != nil {
		t.Fatalf("GetAccelerationStructureBuildSizesKHR failed: %v", err)
	}
	structure, _ := env.buildAccelerationStructure(t, info)

	info.Mode = BuildAccelerationStructureModeUpdateKHR
	info.SrcAccelerationStructure, info.DstAccelerationStructure = structure, structure
	_, _, info.ScratchData = env.createAddressBuffer(t, max(sizes.UpdateScratchSize, 256), BufferUsageStorageBufferBit, nil)
	env.recordAndSubmit(t, func(cb CommandBuffer) {
		// The functions were loaded for this device only, so the package-level
		// function must dispatch to it.
		if err := CmdBuildAccelerationStructuresKHR(cb, []AccelerationStructureBuildGeometryInfoKHR{info}); err != nil {
			t.Fatalf("CmdBuildAccelerationStructuresKHR failed: %v", err)
		}
	})
}

func TestAccelerationStructureBuildValidation(t *testing.T) {
	structure := AccelerationStructureKHR(unsafe.Pointer(fakeDevice()))
	triangles := []AccelerationStructureGeometryKHR{{Triangles: &AccelerationStructureGeometryTrianglesDataKHR{}}}
	ranges := []AccelerationStructureBuildRangeInfoKHR{{PrimitiveCount: 1}}
	tests := []struct {
		name  string
		info  AccelerationStructureBuildGeometryInfoKHR
		field string
	}{
		{"no destination", AccelerationStructureBuildGeometryInfoKHR{Geometries: triangles, Ranges: ranges}, "infos[0].DstAccelerationStructure"},
		{"update without source", AccelerationStructureBuildGeometryInfoKHR{
			Mode: BuildAccelerationStructureModeUpdateKHR, DstAccelerationStructure: structure, Geometries: triangles, Ranges: ranges,
		}, "infos[0].SrcAccelerationStructure"},
		{"no geometry", AccelerationStructureBuildGeometryInfoKHR{DstAccelerationStructure: structure}, "infos[0].Geometries"},
		{"range missing", AccelerationStructureBuildGeometryInfoKHR{DstAccelerationStructure: structure, Geometries: triangles}, "infos[0].Ranges"},
		{"empty geometry", AccelerationStructureBuildGeometryInfoKHR{
			DstAccelerationStructure: structure, Geometries: []AccelerationStructureGeometryKHR{{}}, Ranges: ranges,
		}, "infos[0].Geometries[0]"},
		{"ambiguous geometry", AccelerationStructureBuildGeometryInfoKHR{
			DstAccelerationStructure: structure, Ranges: ranges, Geometries: []AccelerationStructureGeometryKHR{{
				Triangles: &AccelerationStructureGeometryTrianglesDataKHR{}, Aabbs: &AccelerationStructureGeometryAabbsDataKHR{},
			}},
		}, "infos[0].Geometries[0]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CmdBuildAccelerationStructuresKHR(fakeCommandBuffer(), []AccelerationStructureBuildGeometryInfoKHR{tt.info})
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tt.field {
				t.Errorf("err = %v, want ValidationError for %s", err, tt.field)
			}
		})
	}

	valid := AccelerationStructureBuildGeometryInfoKHR{DstAccelerationStructure: structure, Geometries: triangles, Ranges: ranges}
	err := (*AccelerationStructureFunctions)(nil).CmdBuildAccelerationStructuresKHR(fakeCommandBuffer(), []AccelerationStructureBuildGeometryInfoKHR{valid})
	if !errors.Is(err, ErrorExtensionNotPresent) {
		t.Errorf("err = %v, want ErrorExtensionNotPresent when nothing is loaded", err)
	}
}

func TestEncodeAccelerationStructureInstances(t *testing.T) {
	data, err := EncodeAccelerationStructureInstancesKHR([]AccelerationStructureInstanceKHR{{}, {
		Transform:           TransformMatrixKHR{{0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 1}},
		InstanceCustomIndex: 0x123456, Mask: 0xab,
		InstanceShaderBindingTableRecordOffset: 0x654321, Flags: 0x4,
		AccelerationStructureReference: 0x1122334455667788,
	}})
	if err != nil || len(data) != 2*AccelerationStructureInstanceSizeKHR {
		t.Fatalf("got %d bytes, %v; want %d", len(data), err, 2*AccelerationStructureInstanceSizeKHR)
	}
	if got, want := fmt.Sprintf("%x", data[64+44:]), "0000803f"+"563412ab"+"21436504"+"8877665544332211"; got != want {
		t.Errorf("encoded instance ends with %s, want %s", got, want)
	}
	if _, err := EncodeAccelerationStructureInstancesKHR([]AccelerationStructureInstanceKHR{{InstanceCustomIndex: 1 << 24}}); err == nil {
		t.Error("expected an error for a custom index above 24 bits")
	}
}
