package main

import (
	"fmt"
	"log"
	"unsafe"

	vulkan "github.com/darkace1998/golang-vulkan-api"
)

func main() {
	fmt.Println("=== Vulkan Secondary Command Buffer Example ===")

	// 1. Create Vulkan Instance
	instanceCreateInfo := &vulkan.InstanceCreateInfo{
		ApplicationInfo: &vulkan.ApplicationInfo{
			ApplicationName:    "SecondaryCommandBufferTest",
			ApplicationVersion: vulkan.MakeVersion(1, 0, 0),
			EngineName:         "NoEngine",
			EngineVersion:      vulkan.MakeVersion(1, 0, 0),
			APIVersion:         vulkan.Version13,
		},
	}

	instance, err := vulkan.CreateInstance(instanceCreateInfo)
	if err != nil {
		log.Fatal("Failed to create instance:", err)
	}
	defer vulkan.DestroyInstance(instance)

	// 2. Find suitable physical device and queue family
	physicalDevices, err := vulkan.EnumeratePhysicalDevices(instance)
	if err != nil {
		log.Fatal("Failed to enumerate physical devices:", err)
	}
	if len(physicalDevices) == 0 {
		log.Fatal("No Vulkan physical devices found")
	}

	physicalDevice := physicalDevices[0]
	queueFamilies := vulkan.GetPhysicalDeviceQueueFamilyProperties(physicalDevice)

	graphicsQueueFamily := ^uint32(0)
	for i, family := range queueFamilies {
		if family.QueueFlags&vulkan.QueueGraphicsBit != 0 {
			graphicsQueueFamily = uint32(i)
			break
		}
	}
	if graphicsQueueFamily == ^uint32(0) {
		log.Fatal("Failed to find graphics queue family")
	}

	// 3. Create Logical Device
	deviceCreateInfo := &vulkan.DeviceCreateInfo{
		QueueCreateInfos: []vulkan.DeviceQueueCreateInfo{
			{
				QueueFamilyIndex: graphicsQueueFamily,
				QueuePriorities:  []float32{1.0},
			},
		},
	}

	device, err := vulkan.CreateDevice(physicalDevice, deviceCreateInfo)
	if err != nil {
		log.Fatal("Failed to create logical device:", err)
	}
	defer vulkan.DestroyDevice(device)

	// 4. Create Command Pool
	commandPool, err := vulkan.CreateCommandPool(device, &vulkan.CommandPoolCreateInfo{
		Flags:            vulkan.CommandPoolCreateResetCommandBufferBit,
		QueueFamilyIndex: graphicsQueueFamily,
	})
	if err != nil {
		log.Fatal("Failed to create command pool:", err)
	}
	defer vulkan.DestroyCommandPool(device, commandPool)

	// 5. Allocate Primary Command Buffer
	primaryCmdBuffers, err := vulkan.AllocateCommandBuffers(device, &vulkan.CommandBufferAllocateInfo{
		CommandPool:        commandPool,
		Level:              vulkan.CommandBufferLevelPrimary,
		CommandBufferCount: 1,
	})
	if err != nil {
		log.Fatal("Failed to allocate primary command buffer:", err)
	}
	primaryCmdBuffer := primaryCmdBuffers[0]

	// 6. Allocate Secondary Command Buffer
	secondaryCmdBuffers, err := vulkan.AllocateCommandBuffers(device, &vulkan.CommandBufferAllocateInfo{
		CommandPool:        commandPool,
		Level:              vulkan.CommandBufferLevelSecondary,
		CommandBufferCount: 1,
	})
	if err != nil {
		log.Fatal("Failed to allocate secondary command buffer:", err)
	}
	secondaryCmdBuffer := secondaryCmdBuffers[0]

	// Buffer the secondary command buffer writes to, so the result can be verified
	const bufferSize = vulkan.DeviceSize(256)
	const fillValue = uint32(0xCAFEF00D)
	buffer, err := vulkan.CreateBuffer(device, &vulkan.BufferCreateInfo{
		Size:  bufferSize,
		Usage: vulkan.BufferUsageTransferDstBit,
	})
	if err != nil {
		log.Fatal("Failed to create buffer:", err)
	}
	defer vulkan.DestroyBuffer(device, buffer)

	memReqs := vulkan.GetBufferMemoryRequirements(device, buffer)
	memoryType, found := vulkan.FindMemoryType(vulkan.GetPhysicalDeviceMemoryProperties(physicalDevice), memReqs.MemoryTypeBits,
		vulkan.MemoryPropertyHostVisibleBit|vulkan.MemoryPropertyHostCoherentBit)
	if !found {
		log.Fatal("Failed to find a host-visible memory type")
	}
	memory, err := vulkan.AllocateMemory(device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  memReqs.Size,
		MemoryTypeIndex: memoryType,
	})
	if err != nil {
		log.Fatal("Failed to allocate memory:", err)
	}
	defer vulkan.FreeMemory(device, memory)
	if err := vulkan.BindBufferMemory(device, buffer, memory, 0); err != nil {
		log.Fatal("Failed to bind buffer memory:", err)
	}

	// 7. Record Secondary Command Buffer
	// Secondary command buffers always need an InheritanceInfo. This one runs outside
	// of a render pass, so no render pass or framebuffer is inherited. To record draw
	// commands instead, set RenderPass (and optionally Framebuffer) and begin with
	// CommandBufferUsageRenderPassContinueBit.
	inheritanceInfo := &vulkan.CommandBufferInheritanceInfo{
		OcclusionQueryEnable: false,
	}

	err = vulkan.BeginCommandBuffer(secondaryCmdBuffer, &vulkan.CommandBufferBeginInfo{
		Flags:           vulkan.CommandBufferUsageOneTimeSubmitBit,
		InheritanceInfo: inheritanceInfo,
	})
	if err != nil {
		log.Fatal("Failed to begin secondary command buffer:", err)
	}

	vulkan.CmdFillBuffer(secondaryCmdBuffer, buffer, 0, bufferSize, fillValue)
	fmt.Println("   ✓ Secondary command buffer recorded")

	err = vulkan.EndCommandBuffer(secondaryCmdBuffer)
	if err != nil {
		log.Fatal("Failed to end secondary command buffer:", err)
	}

	// 8. Record Primary Command Buffer and Execute Secondary Command Buffer
	err = vulkan.BeginCommandBuffer(primaryCmdBuffer, &vulkan.CommandBufferBeginInfo{
		Flags: vulkan.CommandBufferUsageOneTimeSubmitBit,
	})
	if err != nil {
		log.Fatal("Failed to begin primary command buffer:", err)
	}

	fmt.Println("   ✓ Executing secondary command buffer from primary...")
	vulkan.CmdExecuteCommands(primaryCmdBuffer, secondaryCmdBuffers)

	// Make the write visible to the host
	vulkan.CmdPipelineBarrierFull(primaryCmdBuffer, vulkan.PipelineStageTransferBit, vulkan.PipelineStageHostBit, 0, nil,
		[]vulkan.BufferMemoryBarrier{{
			SrcAccessMask:       vulkan.AccessTransferWriteBit,
			DstAccessMask:       vulkan.AccessHostReadBit,
			SrcQueueFamilyIndex: vulkan.QueueFamilyIgnored,
			DstQueueFamilyIndex: vulkan.QueueFamilyIgnored,
			Buffer:              buffer,
			Size:                uint64(bufferSize),
		}}, nil)

	err = vulkan.EndCommandBuffer(primaryCmdBuffer)
	if err != nil {
		log.Fatal("Failed to end primary command buffer:", err)
	}

	// 9. Submit and wait
	fence, err := vulkan.CreateFence(device, &vulkan.FenceCreateInfo{})
	if err != nil {
		log.Fatal("Failed to create fence:", err)
	}
	defer vulkan.DestroyFence(device, fence)

	queue := vulkan.GetDeviceQueue(device, graphicsQueueFamily, 0)
	if err := vulkan.QueueSubmit(queue, []vulkan.SubmitInfo{{CommandBuffers: primaryCmdBuffers}}, fence); err != nil {
		log.Fatal("Failed to submit:", err)
	}
	if _, err := vulkan.WaitForFences(device, []vulkan.Fence{fence}, true, ^uint64(0)); err != nil {
		log.Fatal("Failed to wait for fence:", err)
	}

	// 10. Verify the commands of the secondary command buffer were executed
	data, err := vulkan.MapMemory(device, memory, 0, bufferSize, 0)
	if err != nil {
		log.Fatal("Failed to map memory:", err)
	}
	for i, value := range unsafe.Slice((*uint32)(data), int(bufferSize/4)) {
		if value != fillValue {
			log.Fatalf("Wrong value at index %d: %#x", i, value)
		}
	}
	vulkan.UnmapMemory(device, memory)

	fmt.Println("\n=== Secondary Command Buffer Example Complete ===")
	fmt.Println("✓ Primary and Secondary Command Buffers allocated")
	fmt.Println("✓ CommandBufferInheritanceInfo utilized")
	fmt.Println("✓ CmdExecuteCommands executed successfully")
}
