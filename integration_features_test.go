package vulkan

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"unsafe"
)

// This file contains GPU integration tests for optional device features and
// for the parts of the API that are easy to get wrong without a driver:
// feature structs, dynamic rendering, resource lifetimes, and pool reuse.

// fullscreenVertSpirv is the SPIR-V (glslangValidator -V, spirv-opt -O) for:
//
//	#version 450
//	void main() {
//	    gl_Position = vec4(gl_VertexIndex == 1 ? 3.0 : -1.0, gl_VertexIndex == 2 ? 3.0 : -1.0, 0.0, 1.0);
//	}
var fullscreenVertSpirv = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x00000022, 0x00000000, 0x00020011, 0x00000001, 0x0006000b,
	0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001,
	0x0007000f, 0x00000000, 0x00000004, 0x6e69616d, 0x00000000, 0x0000000d, 0x00000011, 0x00030047,
	0x0000000b, 0x00000002, 0x00050048, 0x0000000b, 0x00000000, 0x0000000b, 0x00000000, 0x00050048,
	0x0000000b, 0x00000001, 0x0000000b, 0x00000001, 0x00050048, 0x0000000b, 0x00000002, 0x0000000b,
	0x00000003, 0x00050048, 0x0000000b, 0x00000003, 0x0000000b, 0x00000004, 0x00040047, 0x00000011,
	0x0000000b, 0x0000002a, 0x00020013, 0x00000002, 0x00030021, 0x00000003, 0x00000002, 0x00030016,
	0x00000006, 0x00000020, 0x00040017, 0x00000007, 0x00000006, 0x00000004, 0x00040015, 0x00000008,
	0x00000020, 0x00000000, 0x0004002b, 0x00000008, 0x00000009, 0x00000001, 0x0004001c, 0x0000000a,
	0x00000006, 0x00000009, 0x0006001e, 0x0000000b, 0x00000007, 0x00000006, 0x0000000a, 0x0000000a,
	0x00040020, 0x0000000c, 0x00000003, 0x0000000b, 0x0004003b, 0x0000000c, 0x0000000d, 0x00000003,
	0x00040015, 0x0000000e, 0x00000020, 0x00000001, 0x0004002b, 0x0000000e, 0x0000000f, 0x00000000,
	0x00040020, 0x00000010, 0x00000001, 0x0000000e, 0x0004003b, 0x00000010, 0x00000011, 0x00000001,
	0x0004002b, 0x0000000e, 0x00000013, 0x00000001, 0x00020014, 0x00000014, 0x0004002b, 0x00000006,
	0x00000016, 0x40400000, 0x0004002b, 0x00000006, 0x00000017, 0xbf800000, 0x0004002b, 0x0000000e,
	0x0000001a, 0x00000002, 0x0004002b, 0x00000006, 0x0000001d, 0x00000000, 0x0004002b, 0x00000006,
	0x0000001e, 0x3f800000, 0x00040020, 0x00000020, 0x00000003, 0x00000007, 0x00050036, 0x00000002,
	0x00000004, 0x00000000, 0x00000003, 0x000200f8, 0x00000005, 0x0004003d, 0x0000000e, 0x00000012,
	0x00000011, 0x000500aa, 0x00000014, 0x00000015, 0x00000012, 0x00000013, 0x000600a9, 0x00000006,
	0x00000018, 0x00000015, 0x00000016, 0x00000017, 0x000500aa, 0x00000014, 0x0000001b, 0x00000012,
	0x0000001a, 0x000600a9, 0x00000006, 0x0000001c, 0x0000001b, 0x00000016, 0x00000017, 0x00070050,
	0x00000007, 0x0000001f, 0x00000018, 0x0000001c, 0x0000001d, 0x0000001e, 0x00050041, 0x00000020,
	0x00000021, 0x0000000d, 0x0000000f, 0x0003003e, 0x00000021, 0x0000001f, 0x000100fd, 0x00010038,
}

// greenFragSpirv is the SPIR-V (glslangValidator -V, spirv-opt -O) for:
//
//	#version 450
//	layout(location = 0) out vec4 color;
//	void main() { color = vec4(0.0, 1.0, 0.0, 1.0); }
var greenFragSpirv = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x0000000d, 0x00000000, 0x00020011, 0x00000001, 0x0006000b,
	0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001,
	0x0006000f, 0x00000004, 0x00000004, 0x6e69616d, 0x00000000, 0x00000009, 0x00030010, 0x00000004,
	0x00000007, 0x00040047, 0x00000009, 0x0000001e, 0x00000000, 0x00020013, 0x00000002, 0x00030021,
	0x00000003, 0x00000002, 0x00030016, 0x00000006, 0x00000020, 0x00040017, 0x00000007, 0x00000006,
	0x00000004, 0x00040020, 0x00000008, 0x00000003, 0x00000007, 0x0004003b, 0x00000008, 0x00000009,
	0x00000003, 0x0004002b, 0x00000006, 0x0000000a, 0x00000000, 0x0004002b, 0x00000006, 0x0000000b,
	0x3f800000, 0x0007002c, 0x00000007, 0x0000000c, 0x0000000a, 0x0000000b, 0x0000000a, 0x0000000b,
	0x00050036, 0x00000002, 0x00000004, 0x00000000, 0x00000003, 0x000200f8, 0x00000005, 0x0003003e,
	0x00000009, 0x0000000c, 0x000100fd, 0x00010038,
}

// setupFeatureDevice is like setupIntegrationDevice, but enables the Vulkan
// 1.2/1.3 features the tests in this file exercise.
func setupFeatureDevice(t *testing.T) *integrationDevice {
	t.Helper()
	env := setupIntegrationDevice(t)

	supported, err := GetPhysicalDeviceVulkanFeatures(env.physicalDevice)
	if err != nil {
		t.Fatalf("GetPhysicalDeviceVulkanFeatures failed: %v", err)
	}
	if !supported.Vulkan12.TimelineSemaphore || !supported.Vulkan12.BufferDeviceAddress ||
		!supported.Vulkan13.DynamicRendering || !supported.Vulkan13.Synchronization2 ||
		!supported.Vulkan13.PrivateData || !supported.Vulkan13.Maintenance4 {
		t.Skipf("device lacks required features: %+v", supported)
	}

	device, err := CreateDevice(env.physicalDevice, &DeviceCreateInfo{
		QueueCreateInfos:         []DeviceQueueCreateInfo{{QueueFamilyIndex: 0, QueuePriorities: []float32{1.0}}},
		EnableTimelineSemaphores: true, // merged into the Vulkan 1.2 struct
		EnabledVulkan11Features:  &PhysicalDeviceVulkan11Features{},
		EnabledVulkan12Features:  &PhysicalDeviceVulkan12Features{BufferDeviceAddress: true},
		EnabledVulkan13Features: &PhysicalDeviceVulkan13Features{
			DynamicRendering: true,
			Synchronization2: true,
			PrivateData:      true,
			Maintenance4:     true,
		},
	})
	if err != nil {
		t.Fatalf("CreateDevice failed: %v", err)
	}
	t.Cleanup(func() { DestroyDevice(device) })
	env.device = device
	env.queue = GetDeviceQueue(device, 0, 0)
	return env
}

func TestIntegrationInstanceVersion(t *testing.T) {
	setupIntegrationDevice(t)
	version, err := EnumerateInstanceVersion()
	if err != nil {
		t.Fatalf("EnumerateInstanceVersion failed: %v", err)
	}
	if version < Version13 {
		t.Errorf("instance version = %v, want at least 1.3", version)
	}
	if got := GetAPIVersion(); got != version {
		t.Errorf("GetAPIVersion() = %v, want %v", got, version)
	}
}

func TestIntegrationTimelineWithVulkan12Features(t *testing.T) {
	env := setupFeatureDevice(t)
	semaphore, err := CreateTimelineSemaphore(env.device, 7)
	if err != nil {
		t.Fatalf("CreateTimelineSemaphore failed: %v", err)
	}
	defer DestroySemaphore(env.device, semaphore)
	value, err := GetSemaphoreCounterValue(env.device, semaphore)
	if err != nil || value != 7 {
		t.Errorf("GetSemaphoreCounterValue = %d, %v; want 7", value, err)
	}
}

func TestIntegrationBufferDeviceAddress(t *testing.T) {
	env := setupFeatureDevice(t)
	buffer, err := CreateBuffer(env.device, &BufferCreateInfo{
		Size: 256, Usage: BufferUsageStorageBufferBit | BufferUsageShaderDeviceAddressBit,
	})
	if err != nil {
		t.Fatalf("CreateBuffer failed: %v", err)
	}
	defer DestroyBuffer(env.device, buffer)
	reqs := GetBufferMemoryRequirements(env.device, buffer)
	index, _ := FindMemoryType(env.memProps, reqs.MemoryTypeBits, 0)
	memory, err := AllocateMemory(env.device, &MemoryAllocateInfo{
		AllocationSize: reqs.Size, MemoryTypeIndex: index, Flags: MemoryAllocateDeviceAddressBit,
	})
	if err != nil {
		t.Fatalf("AllocateMemory failed: %v", err)
	}
	defer FreeMemory(env.device, memory)
	if err := BindBufferMemory(env.device, buffer, memory, 0); err != nil {
		t.Fatalf("BindBufferMemory failed: %v", err)
	}
	if GetBufferDeviceAddress(env.device, buffer) == 0 {
		t.Error("GetBufferDeviceAddress returned 0")
	}
}

func TestIntegrationPrivateData(t *testing.T) {
	env := setupFeatureDevice(t)
	slot, err := CreatePrivateDataSlot(env.device, &PrivateDataSlotCreateInfo{})
	if err != nil {
		t.Fatalf("CreatePrivateDataSlot failed: %v", err)
	}
	defer DestroyPrivateDataSlot(env.device, slot)

	handle := uint64(uintptr(unsafe.Pointer(env.device)))
	if err := SetPrivateData(env.device, ObjectTypeDevice, handle, slot, 0xabcdef); err != nil {
		t.Fatalf("SetPrivateData failed: %v", err)
	}
	if got := GetPrivateData(env.device, ObjectTypeDevice, handle, slot); got != 0xabcdef {
		t.Errorf("GetPrivateData = %#x, want 0xabcdef", got)
	}
}

func TestIntegrationMaintenance4Requirements(t *testing.T) {
	env := setupFeatureDevice(t)
	info := &BufferCreateInfo{Size: 1000, Usage: BufferUsageStorageBufferBit}
	buffer, err := CreateBuffer(env.device, info)
	if err != nil {
		t.Fatalf("CreateBuffer failed: %v", err)
	}
	defer DestroyBuffer(env.device, buffer)
	want := GetBufferMemoryRequirements(env.device, buffer)
	if got := GetDeviceBufferMemoryRequirements(env.device, info); got != want {
		t.Errorf("GetDeviceBufferMemoryRequirements = %+v, want %+v", got, want)
	}
}

// TestIntegrationDynamicRendering draws a full-screen triangle with a pipeline
// created for dynamic rendering (no render pass) and dynamic viewport/scissor
// counts, submits it with QueueSubmit2, and verifies the pixels.
func TestIntegrationDynamicRendering(t *testing.T) {
	env := setupFeatureDevice(t)

	const width, height = 4, 4
	const bufSize = DeviceSize(width * height * 4)
	colorRange := ImageSubresourceRange{AspectMask: ImageAspectColorBit, LevelCount: 1, LayerCount: 1}

	image, err := CreateImage(env.device, &ImageCreateInfo{
		ImageType: ImageType2D, Format: FormatR8G8B8A8Unorm,
		Extent:    Extent3D{Width: width, Height: height, Depth: 1},
		MipLevels: 1, ArrayLayers: 1, Samples: SampleCount1Bit, Tiling: ImageTilingOptimal,
		Usage: ImageUsageColorAttachmentBit | ImageUsageTransferSrcBit,
	})
	if err != nil {
		t.Fatalf("CreateImage failed: %v", err)
	}
	defer DestroyImage(env.device, image)
	reqs := GetImageMemoryRequirements(env.device, image)
	index, _ := FindMemoryType(env.memProps, reqs.MemoryTypeBits, 0)
	memory, err := AllocateMemory(env.device, &MemoryAllocateInfo{AllocationSize: reqs.Size, MemoryTypeIndex: index})
	if err != nil {
		t.Fatalf("AllocateMemory failed: %v", err)
	}
	defer FreeMemory(env.device, memory)
	if err := BindImageMemory(env.device, image, memory, 0); err != nil {
		t.Fatalf("BindImageMemory failed: %v", err)
	}
	view, err := CreateImageView(env.device, &ImageViewCreateInfo{
		Image: image, ViewType: ImageViewType2D, Format: FormatR8G8B8A8Unorm, SubresourceRange: colorRange,
	})
	if err != nil {
		t.Fatalf("CreateImageView failed: %v", err)
	}
	defer DestroyImageView(env.device, view)

	layout, err := CreatePipelineLayout(env.device, &PipelineLayoutCreateInfo{})
	if err != nil {
		t.Fatalf("CreatePipelineLayout failed: %v", err)
	}
	defer DestroyPipelineLayout(env.device, layout)

	// CodeSize is left zero on purpose: it is derived from Code.
	vert, err := CreateShaderModule(env.device, &ShaderModuleCreateInfo{Code: fullscreenVertSpirv})
	if err != nil {
		t.Fatalf("CreateShaderModule(vert) failed: %v", err)
	}
	defer DestroyShaderModule(env.device, vert)
	frag, err := CreateShaderModule(env.device, &ShaderModuleCreateInfo{Code: greenFragSpirv})
	if err != nil {
		t.Fatalf("CreateShaderModule(frag) failed: %v", err)
	}
	defer DestroyShaderModule(env.device, frag)

	pipelines, err := CreateGraphicsPipelines(env.device, nil, []GraphicsPipelineCreateInfo{{
		Stages: []PipelineShaderStageCreateInfo{
			{Stage: ShaderStageVertexBit, Module: vert, Name: "main"},
			{Stage: ShaderStageFragmentBit, Module: frag, Name: "main"},
		},
		VertexInputState:   &PipelineVertexInputStateCreateInfo{},
		InputAssemblyState: &PipelineInputAssemblyStateCreateInfo{Topology: PrimitiveTopologyTriangleList},
		ViewportState:      &PipelineViewportStateCreateInfo{},
		RasterizationState: &PipelineRasterizationStateCreateInfo{LineWidth: 1},
		// A sample mask shorter than required must be padded, not read past.
		MultisampleState: &PipelineMultisampleStateCreateInfo{RasterizationSamples: SampleCount1Bit},
		DynamicState: &PipelineDynamicStateCreateInfo{
			DynamicStates: []DynamicState{DynamicStateViewportWithCount, DynamicStateScissorWithCount},
		},
		Layout:        layout,
		RenderingInfo: &PipelineRenderingCreateInfo{ColorAttachmentFormats: []Format{FormatR8G8B8A8Unorm}},
	}})
	if err != nil {
		t.Fatalf("CreateGraphicsPipelines failed: %v", err)
	}
	defer DestroyPipeline(env.device, pipelines[0])

	readback, readbackMemory := env.createHostBuffer(t, bufSize, BufferUsageTransferDstBit)

	pool, err := CreateThreadLocalCommandPool(env.device, 0)
	if err != nil {
		t.Fatalf("CreateThreadLocalCommandPool failed: %v", err)
	}
	defer pool.Destroy()
	cb, err := pool.AllocatePrimaryCommandBuffer()
	if err != nil {
		t.Fatalf("AllocatePrimaryCommandBuffer failed: %v", err)
	}
	if err := BeginCommandBuffer(cb, &CommandBufferBeginInfo{Flags: CommandBufferUsageOneTimeSubmitBit}); err != nil {
		t.Fatalf("BeginCommandBuffer failed: %v", err)
	}
	area := Rect2D{Extent: Extent2D{Width: width, Height: height}}
	TransitionImageLayout(cb, image, FormatR8G8B8A8Unorm, ImageLayoutUndefined, ImageLayoutColorAttachmentOptimal, colorRange)
	CmdBeginRendering(cb, &RenderingInfo{
		RenderArea: area, LayerCount: 1,
		ColorAttachments: []RenderingAttachmentInfo{{
			ImageView: view, ImageLayout: ImageLayoutColorAttachmentOptimal,
			LoadOp: AttachmentLoadOpClear, StoreOp: AttachmentStoreOpStore,
			ClearValue: ClearValue{Color: ClearColorValue{Float32: [4]float32{1, 0, 0, 1}}},
		}},
	})
	CmdBindPipeline(cb, PipelineBindPointGraphics, pipelines[0])
	CmdSetViewportWithCount(cb, []Viewport{{Width: width, Height: height, MaxDepth: 1}})
	CmdSetScissorWithCount(cb, []Rect2D{area})
	CmdDraw(cb, 3, 1, 0, 0)
	CmdEndRendering(cb)
	TransitionImageLayout(cb, image, FormatR8G8B8A8Unorm, ImageLayoutColorAttachmentOptimal, ImageLayoutTransferSrcOptimal, colorRange)
	CmdCopyImageToBuffer(cb, image, ImageLayoutTransferSrcOptimal, readback, []BufferImageCopy{{
		ImageSubresource: ImageSubresourceLayers{AspectMask: ImageAspectColorBit, LayerCount: 1},
		ImageExtent:      Extent3D{Width: width, Height: height, Depth: 1},
	}})
	CmdPipelineBarrierFull(cb, PipelineStageTransferBit, PipelineStageHostBit, 0, nil, []BufferMemoryBarrier{{
		SrcAccessMask: AccessTransferWriteBit, DstAccessMask: AccessHostReadBit,
		SrcQueueFamilyIndex: QueueFamilyIgnored, DstQueueFamilyIndex: QueueFamilyIgnored,
		Buffer: readback, Size: uint64(bufSize),
	}}, nil)
	if err := EndCommandBuffer(cb); err != nil {
		t.Fatalf("EndCommandBuffer failed: %v", err)
	}

	fence, err := CreateFence(env.device, &FenceCreateInfo{})
	if err != nil {
		t.Fatalf("CreateFence failed: %v", err)
	}
	defer DestroyFence(env.device, fence)
	if status, err := GetFenceStatus(env.device, fence); status != NotReady || err != nil {
		t.Errorf("GetFenceStatus = %v, %v; want NotReady", status, err)
	}
	err = QueueSubmit2(env.queue, []SubmitInfo2{{CommandBufferInfos: []CommandBufferSubmitInfo{{CommandBuffer: cb}}}}, fence)
	if err != nil {
		t.Fatalf("QueueSubmit2 failed: %v", err)
	}
	if _, err := WaitForFences(env.device, []Fence{fence}, true, 5_000_000_000); err != nil {
		t.Fatalf("WaitForFences failed: %v", err)
	}
	if status, err := GetFenceStatus(env.device, fence); status != Success || err != nil {
		t.Errorf("GetFenceStatus = %v, %v; want Success", status, err)
	}

	ptr, err := MapMemory(env.device, readbackMemory, 0, bufSize, 0)
	if err != nil {
		t.Fatalf("MapMemory failed: %v", err)
	}
	defer UnmapMemory(env.device, readbackMemory)
	want := bytes.Repeat([]byte{0, 255, 0, 255}, width*height)
	if got := unsafe.Slice((*byte)(ptr), int(bufSize)); !bytes.Equal(got, want) {
		t.Errorf("pixels = %v, want all green", got)
	}
}

func TestIntegrationThreadLocalPoolRecyclesBuffers(t *testing.T) {
	env := setupIntegrationDevice(t)
	pool, err := CreateThreadLocalCommandPool(env.device, 0)
	if err != nil {
		t.Fatalf("CreateThreadLocalCommandPool failed: %v", err)
	}
	defer pool.Destroy()

	seen := map[CommandBuffer]CommandBufferLevel{}
	for frame := 0; frame < 5; frame++ {
		primary, err := pool.AllocatePrimaryCommandBuffer()
		if err != nil {
			t.Fatalf("AllocatePrimaryCommandBuffer failed: %v", err)
		}
		secondary, err := pool.AllocateSecondaryCommandBuffer()
		if err != nil {
			t.Fatalf("AllocateSecondaryCommandBuffer failed: %v", err)
		}
		for cb, level := range map[CommandBuffer]CommandBufferLevel{
			primary: CommandBufferLevelPrimary, secondary: CommandBufferLevelSecondary,
		} {
			if previous, ok := seen[cb]; ok && previous != level {
				t.Fatalf("frame %d: buffer reused with a different level", frame)
			}
			seen[cb] = level
		}
		if len(pool.CommandBuffers) != 2 {
			t.Fatalf("frame %d: %d tracked buffers, want 2", frame, len(pool.CommandBuffers))
		}
		if err := pool.Reset(); err != nil {
			t.Fatalf("Reset failed: %v", err)
		}
	}
	if len(seen) != 2 {
		t.Errorf("5 frames used %d distinct buffers, want 2", len(seen))
	}
}

func TestIntegrationLeakTrackerPoolOwnership(t *testing.T) {
	env := setupIntegrationDevice(t)
	EnableLeakTracker()
	defer DisableLeakTracker()
	ClearLeaks()
	defer ClearLeaks()

	pool, err := CreateCommandPool(env.device, &CommandPoolCreateInfo{})
	if err != nil {
		t.Fatalf("CreateCommandPool failed: %v", err)
	}
	if _, err := AllocateCommandBuffers(env.device, &CommandBufferAllocateInfo{CommandPool: pool, CommandBufferCount: 3}); err != nil {
		t.Fatalf("AllocateCommandBuffers failed: %v", err)
	}
	if report := ReportLeaks(); !strings.Contains(report, "Detected 4") {
		t.Errorf("want pool and 3 buffers tracked, got: %s", report)
	}
	DestroyCommandPool(env.device, pool) // frees the buffers implicitly
	if report := ReportLeaks(); report != "No resource leaks detected." {
		t.Errorf("destroying the pool must untrack its buffers, got: %s", report)
	}
}

func TestIntegrationDescriptorPoolManager(t *testing.T) {
	env := setupIntegrationDevice(t)
	layoutFor := func(count uint32) DescriptorSetLayout {
		layout, err := CreateDescriptorSetLayout(env.device, &DescriptorSetLayoutCreateInfo{
			Bindings: []DescriptorSetLayoutBinding{{
				DescriptorType: DescriptorTypeUniformBuffer, DescriptorCount: count, StageFlags: ShaderStageComputeBit,
			}},
		})
		if err != nil {
			t.Fatalf("CreateDescriptorSetLayout failed: %v", err)
		}
		t.Cleanup(func() { DestroyDescriptorSetLayout(env.device, layout) })
		return layout
	}
	small, huge := layoutFor(1), layoutFor(100)

	manager, err := NewDescriptorPoolManager(env.device, 2, []DescriptorPoolSize{{Type: DescriptorTypeUniformBuffer, DescriptorCount: 2}}, 0)
	if err != nil {
		t.Fatalf("NewDescriptorPoolManager failed: %v", err)
	}
	defer manager.Destroy()
	poolCount := func() int {
		n := len(manager.usedPools) + len(manager.freePools)
		if manager.currentPool != nil {
			n++
		}
		return n
	}

	for i := 0; i < 5; i++ {
		if _, err := manager.AllocateDescriptorSets([]DescriptorSetLayout{small}); err != nil {
			t.Fatalf("allocation %d failed: %v", i, err)
		}
	}
	if got := poolCount(); got != 3 {
		t.Errorf("5 sets with 2 per pool use %d pools, want 3", got)
	}

	// More sets than a pool can hold is rejected without touching the pools.
	if _, err := manager.AllocateDescriptorSets([]DescriptorSetLayout{small, small, small}); err == nil {
		t.Error("expected an error for more sets than maxSetsPerPool")
	}

	// A set that exceeds every pool must fail without creating a pool per call.
	// The failure is simulated because lavapipe does not enforce the limits.
	allocateDescriptorSetsFunc = func(device Device, info *DescriptorSetAllocateInfo) ([]DescriptorSet, error) {
		if info.SetLayouts[0] == huge {
			return nil, NewVulkanError(ErrorOutOfPoolMemory, "AllocateDescriptorSets", "simulated")
		}
		return AllocateDescriptorSets(device, info)
	}
	defer func() { allocateDescriptorSetsFunc = AllocateDescriptorSets }()
	for i := 0; i < 5; i++ {
		if _, err := manager.AllocateDescriptorSets([]DescriptorSetLayout{huge}); !errors.Is(err, ErrorOutOfPoolMemory) {
			t.Fatalf("err = %v, want ErrorOutOfPoolMemory", err)
		}
	}
	if got := poolCount(); got > 4 {
		t.Errorf("failing allocations grew the manager to %d pools", got)
	}

	if err := manager.Reset(); err != nil {
		t.Fatalf("Reset failed: %v", err)
	}
	before := poolCount()
	if _, err := manager.AllocateDescriptorSets([]DescriptorSetLayout{small, small}); err != nil {
		t.Fatalf("allocation after Reset failed: %v", err)
	}
	if got := poolCount(); got != before {
		t.Errorf("allocation after Reset created a pool: %d -> %d", before, got)
	}
}

// TestIntegrationDebugUtilsAcrossInstances verifies that function pointers are
// kept per instance: destroying the first instance must not affect the second.
func TestIntegrationDebugUtilsAcrossInstances(t *testing.T) {
	setupIntegrationDevice(t)
	extensions, err := EnumerateInstanceExtensionProperties("")
	if err != nil || !IsExtensionSupported("VK_EXT_debug_utils", extensions) {
		t.Skip("VK_EXT_debug_utils not available")
	}

	for i := 0; i < 2; i++ {
		instance, err := CreateInstance(&InstanceCreateInfo{EnabledExtensionNames: []string{"VK_EXT_debug_utils"}})
		if err != nil {
			t.Fatalf("CreateInstance failed: %v", err)
		}
		messenger, err := CreateDebugUtilsMessengerEXT(instance, &DebugUtilsMessengerCreateInfo{
			MessageSeverity: DebugUtilsMessageSeverityError,
			MessageType:     DebugUtilsMessageTypeValidation,
		}, func(DebugUtilsMessageSeverityFlags, DebugUtilsMessageTypeFlags, *DebugUtilsMessengerCallbackData) bool {
			return false
		})
		if err != nil {
			t.Errorf("instance %d: CreateDebugUtilsMessengerEXT failed: %v", i, err)
		}
		DestroyDebugUtilsMessengerEXT(instance, messenger)
		DestroyInstance(instance)
		if funcs := defaultDebugUtilsFunctions(); funcs.instance == instance {
			t.Error("functions of a destroyed instance are still in use")
		}
	}
}

// TestIntegrationExtensionFeatures enables the ray tracing and mesh shader
// features and uses an object that depends on them. The validation layer reports
// an error if a feature did not reach the driver.
func TestIntegrationExtensionFeatures(t *testing.T) {
	env := setupIntegrationDevice(t)
	extensions := []string{
		"VK_KHR_acceleration_structure", "VK_KHR_deferred_host_operations",
		"VK_KHR_ray_tracing_pipeline", "VK_EXT_mesh_shader",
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
		EnabledVulkan13Features:     &PhysicalDeviceVulkan13Features{Maintenance4: true},
		EnableAccelerationStructure: true,
		EnableRayTracingPipeline:    true,
		EnabledMeshShaderFeatures:   &PhysicalDeviceMeshShaderFeaturesEXT{TaskShader: True, MeshShader: True},
	})
	if err != nil {
		t.Fatalf("CreateDevice failed: %v", err)
	}
	defer DestroyDevice(device)

	if _, err := LoadRayTracingPipelineFunctions(device); err != nil {
		t.Errorf("LoadRayTracingPipelineFunctions failed: %v", err)
	}
	if _, err := LoadMeshShaderFunctions(device); err != nil {
		t.Errorf("LoadMeshShaderFunctions failed: %v", err)
	}

	const size = 4096
	buffer, err := CreateBuffer(device, &BufferCreateInfo{
		Size:  size,
		Usage: BufferUsageAccelerationStructureStorageBitKHR | BufferUsageShaderDeviceAddressBit,
	})
	if err != nil {
		t.Fatalf("CreateBuffer failed: %v", err)
	}
	defer DestroyBuffer(device, buffer)
	requirements := GetBufferMemoryRequirements(device, buffer)
	memoryType, found := FindMemoryType(GetPhysicalDeviceMemoryProperties(env.physicalDevice), requirements.MemoryTypeBits, MemoryPropertyDeviceLocalBit)
	if !found {
		t.Fatal("no device-local memory type")
	}
	memory, err := AllocateMemory(device, &MemoryAllocateInfo{
		AllocationSize: requirements.Size, MemoryTypeIndex: memoryType, Flags: MemoryAllocateDeviceAddressBit,
	})
	if err != nil {
		t.Fatalf("AllocateMemory failed: %v", err)
	}
	defer FreeMemory(device, memory)
	if err := BindBufferMemory(device, buffer, memory, 0); err != nil {
		t.Fatalf("BindBufferMemory failed: %v", err)
	}

	structure, err := CreateAccelerationStructureKHR(device, &AccelerationStructureCreateInfoKHR{
		Buffer: buffer, Size: size, Type: AccelerationStructureTypeBottomLevelKHR,
	})
	if err != nil {
		t.Fatalf("CreateAccelerationStructureKHR failed: %v", err)
	}
	DestroyAccelerationStructureKHR(device, structure)
}
