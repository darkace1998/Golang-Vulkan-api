package main

import (
	"fmt"
	"log"
	"unsafe"

	vulkan "github.com/darkace1998/golang-vulkan-api"
)

// computeShaderCode is the SPIR-V for the following GLSL compute shader,
// compiled with glslangValidator -V:
//
//	#version 450
//	layout(local_size_x = 64) in;
//	layout(set = 0, binding = 0) buffer InBuf  { uint inData[]; };
//	layout(set = 0, binding = 1) buffer OutBuf { uint outData[]; };
//	void main() {
//	    uint i = gl_GlobalInvocationID.x;
//	    outData[i] = inData[i] * 2u + 1u;
//	}
var computeShaderCode = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x00000026, 0x00000000, 0x00020011, 0x00000001, 0x0006000b,
	0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001,
	0x0006000f, 0x00000005, 0x00000004, 0x6e69616d, 0x00000000, 0x0000000b, 0x00060010, 0x00000004,
	0x00000011, 0x00000040, 0x00000001, 0x00000001, 0x00030003, 0x00000002, 0x000001c2, 0x00040005,
	0x00000004, 0x6e69616d, 0x00000000, 0x00030005, 0x00000008, 0x00000069, 0x00080005, 0x0000000b,
	0x475f6c67, 0x61626f6c, 0x766e496c, 0x7461636f, 0x496e6f69, 0x00000044, 0x00040005, 0x00000011,
	0x4274754f, 0x00006675, 0x00050006, 0x00000011, 0x00000000, 0x4474756f, 0x00617461, 0x00030005,
	0x00000013, 0x00000000, 0x00040005, 0x00000018, 0x75426e49, 0x00000066, 0x00050006, 0x00000018,
	0x00000000, 0x61446e69, 0x00006174, 0x00030005, 0x0000001a, 0x00000000, 0x00040047, 0x0000000b,
	0x0000000b, 0x0000001c, 0x00040047, 0x00000010, 0x00000006, 0x00000004, 0x00030047, 0x00000011,
	0x00000003, 0x00050048, 0x00000011, 0x00000000, 0x00000023, 0x00000000, 0x00040047, 0x00000013,
	0x00000021, 0x00000001, 0x00040047, 0x00000013, 0x00000022, 0x00000000, 0x00040047, 0x00000017,
	0x00000006, 0x00000004, 0x00030047, 0x00000018, 0x00000003, 0x00050048, 0x00000018, 0x00000000,
	0x00000023, 0x00000000, 0x00040047, 0x0000001a, 0x00000021, 0x00000000, 0x00040047, 0x0000001a,
	0x00000022, 0x00000000, 0x00040047, 0x00000025, 0x0000000b, 0x00000019, 0x00020013, 0x00000002,
	0x00030021, 0x00000003, 0x00000002, 0x00040015, 0x00000006, 0x00000020, 0x00000000, 0x00040020,
	0x00000007, 0x00000007, 0x00000006, 0x00040017, 0x00000009, 0x00000006, 0x00000003, 0x00040020,
	0x0000000a, 0x00000001, 0x00000009, 0x0004003b, 0x0000000a, 0x0000000b, 0x00000001, 0x0004002b,
	0x00000006, 0x0000000c, 0x00000000, 0x00040020, 0x0000000d, 0x00000001, 0x00000006, 0x0003001d,
	0x00000010, 0x00000006, 0x0003001e, 0x00000011, 0x00000010, 0x00040020, 0x00000012, 0x00000002,
	0x00000011, 0x0004003b, 0x00000012, 0x00000013, 0x00000002, 0x00040015, 0x00000014, 0x00000020,
	0x00000001, 0x0004002b, 0x00000014, 0x00000015, 0x00000000, 0x0003001d, 0x00000017, 0x00000006,
	0x0003001e, 0x00000018, 0x00000017, 0x00040020, 0x00000019, 0x00000002, 0x00000018, 0x0004003b,
	0x00000019, 0x0000001a, 0x00000002, 0x00040020, 0x0000001c, 0x00000002, 0x00000006, 0x0004002b,
	0x00000006, 0x0000001f, 0x00000002, 0x0004002b, 0x00000006, 0x00000021, 0x00000001, 0x0004002b,
	0x00000006, 0x00000024, 0x00000040, 0x0006002c, 0x00000009, 0x00000025, 0x00000024, 0x00000021,
	0x00000021, 0x00050036, 0x00000002, 0x00000004, 0x00000000, 0x00000003, 0x000200f8, 0x00000005,
	0x0004003b, 0x00000007, 0x00000008, 0x00000007, 0x00050041, 0x0000000d, 0x0000000e, 0x0000000b,
	0x0000000c, 0x0004003d, 0x00000006, 0x0000000f, 0x0000000e, 0x0003003e, 0x00000008, 0x0000000f,
	0x0004003d, 0x00000006, 0x00000016, 0x00000008, 0x0004003d, 0x00000006, 0x0000001b, 0x00000008,
	0x00060041, 0x0000001c, 0x0000001d, 0x0000001a, 0x00000015, 0x0000001b, 0x0004003d, 0x00000006,
	0x0000001e, 0x0000001d, 0x00050084, 0x00000006, 0x00000020, 0x0000001e, 0x0000001f, 0x00050080,
	0x00000006, 0x00000022, 0x00000020, 0x00000021, 0x00060041, 0x0000001c, 0x00000023, 0x00000013,
	0x00000015, 0x00000016, 0x0003003e, 0x00000023, 0x00000022, 0x000100fd, 0x00010038,
}

func main() {
	fmt.Println("=== Vulkan Compute Layer Example ===")
	fmt.Println("Demonstrating compute shaders for AI workloads")

	// Create Vulkan instance
	instanceCreateInfo := &vulkan.InstanceCreateInfo{
		ApplicationInfo: &vulkan.ApplicationInfo{
			ApplicationName:    "Vulkan Compute AI Example",
			ApplicationVersion: vulkan.MakeVersion(1, 0, 0),
			EngineName:         "AI Compute Engine",
			EngineVersion:      vulkan.MakeVersion(1, 0, 0),
			APIVersion:         vulkan.Version13,
		},
	}

	instance, err := vulkan.CreateInstance(instanceCreateInfo)
	if err != nil {
		log.Fatal("Failed to create Vulkan instance:", err)
	}
	defer vulkan.DestroyInstance(instance)

	// Get physical devices
	physicalDevices, err := vulkan.EnumeratePhysicalDevices(instance)
	if err != nil {
		log.Fatal("Failed to enumerate physical devices:", err)
	}

	if len(physicalDevices) == 0 {
		log.Fatal("No Vulkan-capable devices found")
	}

	// Use the first device and check for compute queue support
	physicalDevice := physicalDevices[0]
	properties := vulkan.GetPhysicalDeviceProperties(physicalDevice)
	fmt.Printf("Using device: %s\n", properties.DeviceName)

	// Check compute capabilities
	fmt.Printf("Max compute shared memory: %d bytes\n", properties.Limits.MaxComputeSharedMemorySize)
	fmt.Printf("Max compute work group size: [%d, %d, %d]\n",
		properties.Limits.MaxComputeWorkGroupSize[0],
		properties.Limits.MaxComputeWorkGroupSize[1],
		properties.Limits.MaxComputeWorkGroupSize[2])
	fmt.Printf("Max compute work group invocations: %d\n", properties.Limits.MaxComputeWorkGroupInvocations)

	// Find compute queue family
	queueFamilies := vulkan.GetPhysicalDeviceQueueFamilyProperties(physicalDevice)
	computeQueueFamily := ^uint32(0) // Invalid index

	for i, family := range queueFamilies {
		if family.QueueFlags&vulkan.QueueComputeBit != 0 {
			computeQueueFamily = uint32(i)
			fmt.Printf("Found compute queue family at index %d\n", i)
			fmt.Printf("Queue count: %d\n", family.QueueCount)
			break
		}
	}

	if computeQueueFamily == ^uint32(0) {
		log.Fatal("No compute queue family found")
	}

	// Create logical device with compute queue
	deviceCreateInfo := &vulkan.DeviceCreateInfo{
		QueueCreateInfos: []vulkan.DeviceQueueCreateInfo{
			{
				QueueFamilyIndex: computeQueueFamily,
				QueuePriorities:  []float32{1.0},
			},
		},
	}

	device, err := vulkan.CreateDevice(physicalDevice, deviceCreateInfo)
	if err != nil {
		log.Fatal("Failed to create device:", err)
	}
	defer vulkan.DestroyDevice(device)

	// Get compute queue
	computeQueue := vulkan.GetDeviceQueue(device, computeQueueFamily, 0)
	fmt.Println("Compute queue obtained successfully")

	// Create storage buffers for compute workload
	const workGroupSize = 64       // local_size_x of the shader
	const numElements = 256 * 1024 // Number of uint32 elements to process
	const bufferSize = vulkan.DeviceSize(numElements * 4)

	// Input buffer
	inputBuffer, err := vulkan.CreateBuffer(device, &vulkan.BufferCreateInfo{
		Flags:       0, // Default flags
		Size:        bufferSize,
		Usage:       vulkan.BufferUsageStorageBufferBit | vulkan.BufferUsageTransferDstBit,
		SharingMode: vulkan.SharingModeExclusive,
	})
	if err != nil {
		log.Fatal("Failed to create input buffer:", err)
	}
	defer vulkan.DestroyBuffer(device, inputBuffer)

	// Output buffer
	outputBuffer, err := vulkan.CreateBuffer(device, &vulkan.BufferCreateInfo{
		Flags:       0, // Default flags
		Size:        bufferSize,
		Usage:       vulkan.BufferUsageStorageBufferBit | vulkan.BufferUsageTransferSrcBit,
		SharingMode: vulkan.SharingModeExclusive,
	})
	if err != nil {
		log.Fatal("Failed to create output buffer:", err)
	}
	defer vulkan.DestroyBuffer(device, outputBuffer)

	// Get memory requirements and allocate memory
	memProps := vulkan.GetPhysicalDeviceMemoryProperties(physicalDevice)

	inputMemReqs := vulkan.GetBufferMemoryRequirements(device, inputBuffer)
	memoryType, found := vulkan.FindMemoryType(memProps, inputMemReqs.MemoryTypeBits,
		vulkan.MemoryPropertyHostVisibleBit|vulkan.MemoryPropertyHostCoherentBit)
	if !found {
		log.Fatal("Failed to find suitable memory type for input buffer")
	}

	inputMemory, err := vulkan.AllocateMemory(device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  inputMemReqs.Size,
		MemoryTypeIndex: memoryType,
	})
	if err != nil {
		log.Fatal("Failed to allocate input memory:", err)
	}
	defer vulkan.FreeMemory(device, inputMemory)

	err = vulkan.BindBufferMemory(device, inputBuffer, inputMemory, 0)
	if err != nil {
		log.Fatal("Failed to bind input buffer memory:", err)
	}

	// Allocate output memory
	outputMemReqs := vulkan.GetBufferMemoryRequirements(device, outputBuffer)
	memoryType, found = vulkan.FindMemoryType(memProps, outputMemReqs.MemoryTypeBits,
		vulkan.MemoryPropertyHostVisibleBit|vulkan.MemoryPropertyHostCoherentBit)
	if !found {
		log.Fatal("Failed to find suitable memory type for output buffer")
	}
	outputMemory, err := vulkan.AllocateMemory(device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  outputMemReqs.Size,
		MemoryTypeIndex: memoryType,
	})
	if err != nil {
		log.Fatal("Failed to allocate output memory:", err)
	}
	defer vulkan.FreeMemory(device, outputMemory)

	err = vulkan.BindBufferMemory(device, outputBuffer, outputMemory, 0)
	if err != nil {
		log.Fatal("Failed to bind output buffer memory:", err)
	}

	fmt.Println("Storage buffers created and memory allocated successfully")

	// Fill the input buffer with 0, 1, 2, ...
	inputPtr, err := vulkan.MapMemory(device, inputMemory, 0, bufferSize, 0)
	if err != nil {
		log.Fatal("Failed to map input memory:", err)
	}
	for i, input := 0, unsafe.Slice((*uint32)(inputPtr), numElements); i < len(input); i++ {
		input[i] = uint32(i)
	}
	vulkan.UnmapMemory(device, inputMemory)

	// Create compute shader module
	shaderModule, err := vulkan.CreateShaderModule(device, &vulkan.ShaderModuleCreateInfo{
		CodeSize: uint32(len(computeShaderCode) * 4), // 4 bytes per uint32
		Code:     computeShaderCode,
	})
	if err != nil {
		log.Fatal("Failed to create shader module:", err)
	}
	defer vulkan.DestroyShaderModule(device, shaderModule)

	// Create descriptor set layout for storage buffers
	descriptorSetLayout, err := vulkan.CreateDescriptorSetLayout(device, &vulkan.DescriptorSetLayoutCreateInfo{
		Bindings: []vulkan.DescriptorSetLayoutBinding{
			{
				Binding:         0,
				DescriptorType:  vulkan.DescriptorTypeStorageBuffer,
				DescriptorCount: 1,
				StageFlags:      vulkan.ShaderStageComputeBit,
			},
			{
				Binding:         1,
				DescriptorType:  vulkan.DescriptorTypeStorageBuffer,
				DescriptorCount: 1,
				StageFlags:      vulkan.ShaderStageComputeBit,
			},
		},
	})
	if err != nil {
		log.Fatal("Failed to create descriptor set layout:", err)
	}
	defer vulkan.DestroyDescriptorSetLayout(device, descriptorSetLayout)

	// Create pipeline layout
	pipelineLayout, err := vulkan.CreatePipelineLayout(device, &vulkan.PipelineLayoutCreateInfo{
		SetLayouts: []vulkan.DescriptorSetLayout{descriptorSetLayout},
	})
	if err != nil {
		log.Fatal("Failed to create pipeline layout:", err)
	}
	defer vulkan.DestroyPipelineLayout(device, pipelineLayout)

	// Allocate a descriptor set and point it at the two buffers
	descriptorPool, err := vulkan.CreateDescriptorPool(device, &vulkan.DescriptorPoolCreateInfo{
		MaxSets: 1,
		PoolSizes: []vulkan.DescriptorPoolSize{
			{Type: vulkan.DescriptorTypeStorageBuffer, DescriptorCount: 2},
		},
	})
	if err != nil {
		log.Fatal("Failed to create descriptor pool:", err)
	}
	defer vulkan.DestroyDescriptorPool(device, descriptorPool)

	descriptorSets, err := vulkan.AllocateDescriptorSets(device, &vulkan.DescriptorSetAllocateInfo{
		DescriptorPool: descriptorPool,
		SetLayouts:     []vulkan.DescriptorSetLayout{descriptorSetLayout},
	})
	if err != nil {
		log.Fatal("Failed to allocate descriptor set:", err)
	}

	writes := make([]vulkan.WriteDescriptorSet, 2)
	for binding, buffer := range []vulkan.Buffer{inputBuffer, outputBuffer} {
		writes[binding] = vulkan.WriteDescriptorSet{
			DstSet:          descriptorSets[0],
			DstBinding:      uint32(binding),
			DescriptorCount: 1,
			DescriptorType:  vulkan.DescriptorTypeStorageBuffer,
			BufferInfo:      []vulkan.DescriptorBufferInfo{{Buffer: buffer, Offset: 0, Range: bufferSize}},
		}
	}
	vulkan.UpdateDescriptorSets(device, writes, nil)

	// Create compute pipeline
	computePipelines, err := vulkan.CreateComputePipelines(device, vulkan.PipelineCache(nil), []vulkan.ComputePipelineCreateInfo{
		{
			Stage: vulkan.PipelineShaderStageCreateInfo{
				Stage:  vulkan.ShaderStageComputeBit,
				Module: shaderModule,
				Name:   "main",
			},
			Layout: pipelineLayout,
		},
	})
	if err != nil {
		log.Fatal("Failed to create compute pipeline:", err)
	}
	defer vulkan.DestroyPipeline(device, computePipelines[0])

	fmt.Println("Compute pipeline created successfully")

	// Create command pool and command buffer
	commandPool, err := vulkan.CreateCommandPool(device, &vulkan.CommandPoolCreateInfo{
		QueueFamilyIndex: computeQueueFamily,
	})
	if err != nil {
		log.Fatal("Failed to create command pool:", err)
	}
	defer vulkan.DestroyCommandPool(device, commandPool)

	commandBuffers, err := vulkan.AllocateCommandBuffers(device, &vulkan.CommandBufferAllocateInfo{
		CommandPool:        commandPool,
		Level:              vulkan.CommandBufferLevelPrimary,
		CommandBufferCount: 1,
	})
	if err != nil {
		log.Fatal("Failed to allocate command buffer:", err)
	}

	commandBuffer := commandBuffers[0]

	// Record compute commands
	err = vulkan.BeginCommandBuffer(commandBuffer, &vulkan.CommandBufferBeginInfo{
		Flags: vulkan.CommandBufferUsageOneTimeSubmitBit,
	})
	if err != nil {
		log.Fatal("Failed to begin command buffer:", err)
	}

	// Bind compute pipeline
	vulkan.CmdBindPipeline(commandBuffer, vulkan.PipelineBindPointCompute, computePipelines[0])

	// Bind the descriptor set
	vulkan.CmdBindDescriptorSets(commandBuffer, vulkan.PipelineBindPointCompute, pipelineLayout, 0, descriptorSets, nil)

	// Dispatch compute work
	// For AI workloads, you'd typically dispatch work groups that process chunks of data
	const numWorkGroups = (numElements + workGroupSize - 1) / workGroupSize

	vulkan.CmdDispatch(commandBuffer, numWorkGroups, 1, 1)

	// Make the shader writes visible to the host, which reads them below
	vulkan.CmdPipelineBarrierFull(commandBuffer,
		vulkan.PipelineStageComputeShaderBit,
		vulkan.PipelineStageHostBit,
		0, nil,
		[]vulkan.BufferMemoryBarrier{{
			SrcAccessMask:       vulkan.AccessShaderWriteBit,
			DstAccessMask:       vulkan.AccessHostReadBit,
			SrcQueueFamilyIndex: vulkan.QueueFamilyIgnored,
			DstQueueFamilyIndex: vulkan.QueueFamilyIgnored,
			Buffer:              outputBuffer,
			Size:                uint64(bufferSize),
		}},
		nil)

	err = vulkan.EndCommandBuffer(commandBuffer)
	if err != nil {
		log.Fatal("Failed to end command buffer:", err)
	}

	fmt.Printf("Compute commands recorded successfully\n")
	fmt.Printf("Work groups dispatched: %d\n", numWorkGroups)
	fmt.Printf("Elements per work group: %d\n", workGroupSize)

	// Create fence for synchronization
	fence, err := vulkan.CreateFence(device, &vulkan.FenceCreateInfo{})
	if err != nil {
		log.Fatal("Failed to create fence:", err)
	}
	defer vulkan.DestroyFence(device, fence)

	// Submit compute work to queue
	err = vulkan.QueueSubmit(computeQueue, []vulkan.SubmitInfo{
		{
			CommandBuffers: []vulkan.CommandBuffer{commandBuffer},
		},
	}, fence)
	if err != nil {
		log.Fatal("Failed to submit to queue:", err)
	}

	// Wait for completion
	_, err = vulkan.WaitForFences(device, []vulkan.Fence{fence}, true, ^uint64(0))
	if err != nil {
		log.Fatal("Failed to wait for fence:", err)
	}

	// Read the results back and verify them
	outputPtr, err := vulkan.MapMemory(device, outputMemory, 0, bufferSize, 0)
	if err != nil {
		log.Fatal("Failed to map output memory:", err)
	}
	for i, value := range unsafe.Slice((*uint32)(outputPtr), numElements) {
		if want := uint32(i)*2 + 1; value != want {
			log.Fatalf("Wrong result for element %d: got %d, want %d", i, value, want)
		}
	}
	vulkan.UnmapMemory(device, outputMemory)
	fmt.Printf("Verified %d results\n", numElements)

	fmt.Println("✅ Compute shader execution completed successfully!")
	fmt.Println()
	fmt.Println("=== Vulkan Compute Layer Features Demonstrated ===")
	fmt.Println("✅ Compute queue family detection and device creation")
	fmt.Println("✅ Storage buffer creation for large AI datasets")
	fmt.Println("✅ Compute shader module creation")
	fmt.Println("✅ Descriptor set allocation, update, and binding")
	fmt.Println("✅ Compute pipeline creation and binding")
	fmt.Println("✅ Compute dispatch commands (CmdDispatch)")
	fmt.Println("✅ Pipeline barriers for compute synchronization")
	fmt.Println("✅ GPU/CPU synchronization with fences")
	fmt.Println()
	fmt.Println("This implementation provides all the building blocks needed for:")
	fmt.Println("- Neural network inference")
	fmt.Println("- Matrix operations and linear algebra")
	fmt.Println("- Parallel data processing")
	fmt.Println("- Custom AI compute kernels")
	fmt.Println("- Memory-efficient large dataset processing")
}
