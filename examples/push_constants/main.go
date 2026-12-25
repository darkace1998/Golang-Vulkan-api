package main

import (
	"fmt"
	"log"
	"unsafe"

	vulkan "github.com/darkace1998/golang-vulkan-api"
)

// Graphics Pipeline Example
// Demonstrates a complete offscreen graphics pipeline:
//   - Render pass with color attachment
//   - Vertex buffer with triangle data
//   - Shader modules (placeholder SPIR-V)
//   - Full graphics pipeline creation
//   - Framebuffer creation
//   - Command buffer recording with draw commands
//   - GPU execution and synchronisation

// PushConstantsData matches the push constant block in the shader:
//
//	layout(push_constant) uniform PushConstants { vec2 offset; vec3 color; };
//
// The block uses std430 layout, which aligns a vec3 to 16 bytes, so color
// starts at byte 16 and not directly after offset.
type PushConstantsData struct {
	OffsetX, OffsetY       float32
	_                      [2]float32
	ColorR, ColorG, ColorB float32
}

// Vertex represents a 2D vertex with position (x, y) and color (r, g, b).
// Packed as 5 floats = 20 bytes per vertex.
type Vertex struct {
	PosX, PosY             float32
	ColorR, ColorG, ColorB float32
}

// Triangle vertices (positions in NDC, RGB colors)
var triangleVertices = []Vertex{
	{0.0, -0.5, 1.0, 0.0, 0.0}, // top    — red
	{0.5, 0.5, 0.0, 1.0, 0.0},  // right  — green
	{-0.5, 0.5, 0.0, 0.0, 1.0}, // left   — blue
}

// Vertex shader SPIR-V (compiled from GLSL equivalent):
//
//	#version 450
//	layout(location = 0) in vec2 inPosition;
//	layout(location = 1) in vec3 inColor;
//	layout(push_constant) uniform PushConstants {
//	    vec2 offset;
//	    vec3 colorMul;
//	} push;
//	layout(location = 0) out vec3 fragColor;
//	void main() {
//	    gl_Position = vec4(inPosition + push.offset, 0.0, 1.0);
//	    fragColor = inColor * push.colorMul;
//	}
var vertexShaderCode = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x0000002d, 0x00000000, 0x00020011,
	0x00000001, 0x0006000b, 0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e,
	0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0009000f, 0x00000000,
	0x00000004, 0x6e69616d, 0x00000000, 0x0000000d, 0x00000012, 0x00000024,
	0x00000026, 0x00030003, 0x00000002, 0x000001c2, 0x00040005, 0x00000004,
	0x6e69616d, 0x00000000, 0x00060005, 0x0000000b, 0x505f6c67, 0x65567265,
	0x78657472, 0x00000000, 0x00060006, 0x0000000b, 0x00000000, 0x505f6c67,
	0x7469736f, 0x006e6f69, 0x00070006, 0x0000000b, 0x00000001, 0x505f6c67,
	0x746e696f, 0x657a6953, 0x00000000, 0x00070006, 0x0000000b, 0x00000002,
	0x435f6c67, 0x4470696c, 0x61747369, 0x0065636e, 0x00070006, 0x0000000b,
	0x00000003, 0x435f6c67, 0x446c6c75, 0x61747369, 0x0065636e, 0x00030005,
	0x0000000d, 0x00000000, 0x00050005, 0x00000012, 0x6f506e69, 0x69746973,
	0x00006e6f, 0x00060005, 0x00000015, 0x68737550, 0x736e6f43, 0x746e6174,
	0x00000073, 0x00050006, 0x00000015, 0x00000000, 0x7366666f, 0x00007465,
	0x00060006, 0x00000015, 0x00000001, 0x6f6c6f63, 0x6c754d72, 0x00000000,
	0x00040005, 0x00000017, 0x68737570, 0x00000000, 0x00050005, 0x00000024,
	0x67617266, 0x6f6c6f43, 0x00000072, 0x00040005, 0x00000026, 0x6f436e69,
	0x00726f6c, 0x00030047, 0x0000000b, 0x00000002, 0x00050048, 0x0000000b,
	0x00000000, 0x0000000b, 0x00000000, 0x00050048, 0x0000000b, 0x00000001,
	0x0000000b, 0x00000001, 0x00050048, 0x0000000b, 0x00000002, 0x0000000b,
	0x00000003, 0x00050048, 0x0000000b, 0x00000003, 0x0000000b, 0x00000004,
	0x00040047, 0x00000012, 0x0000001e, 0x00000000, 0x00030047, 0x00000015,
	0x00000002, 0x00050048, 0x00000015, 0x00000000, 0x00000023, 0x00000000,
	0x00050048, 0x00000015, 0x00000001, 0x00000023, 0x00000010, 0x00040047,
	0x00000024, 0x0000001e, 0x00000000, 0x00040047, 0x00000026, 0x0000001e,
	0x00000001, 0x00020013, 0x00000002, 0x00030021, 0x00000003, 0x00000002,
	0x00030016, 0x00000006, 0x00000020, 0x00040017, 0x00000007, 0x00000006,
	0x00000004, 0x00040015, 0x00000008, 0x00000020, 0x00000000, 0x0004002b,
	0x00000008, 0x00000009, 0x00000001, 0x0004001c, 0x0000000a, 0x00000006,
	0x00000009, 0x0006001e, 0x0000000b, 0x00000007, 0x00000006, 0x0000000a,
	0x0000000a, 0x00040020, 0x0000000c, 0x00000003, 0x0000000b, 0x0004003b,
	0x0000000c, 0x0000000d, 0x00000003, 0x00040015, 0x0000000e, 0x00000020,
	0x00000001, 0x0004002b, 0x0000000e, 0x0000000f, 0x00000000, 0x00040017,
	0x00000010, 0x00000006, 0x00000002, 0x00040020, 0x00000011, 0x00000001,
	0x00000010, 0x0004003b, 0x00000011, 0x00000012, 0x00000001, 0x00040017,
	0x00000014, 0x00000006, 0x00000003, 0x0004001e, 0x00000015, 0x00000010,
	0x00000014, 0x00040020, 0x00000016, 0x00000009, 0x00000015, 0x0004003b,
	0x00000016, 0x00000017, 0x00000009, 0x00040020, 0x00000018, 0x00000009,
	0x00000010, 0x0004002b, 0x00000006, 0x0000001c, 0x00000000, 0x0004002b,
	0x00000006, 0x0000001d, 0x3f800000, 0x00040020, 0x00000021, 0x00000003,
	0x00000007, 0x00040020, 0x00000023, 0x00000003, 0x00000014, 0x0004003b,
	0x00000023, 0x00000024, 0x00000003, 0x00040020, 0x00000025, 0x00000001,
	0x00000014, 0x0004003b, 0x00000025, 0x00000026, 0x00000001, 0x0004002b,
	0x0000000e, 0x00000028, 0x00000001, 0x00040020, 0x00000029, 0x00000009,
	0x00000014, 0x00050036, 0x00000002, 0x00000004, 0x00000000, 0x00000003,
	0x000200f8, 0x00000005, 0x0004003d, 0x00000010, 0x00000013, 0x00000012,
	0x00050041, 0x00000018, 0x00000019, 0x00000017, 0x0000000f, 0x0004003d,
	0x00000010, 0x0000001a, 0x00000019, 0x00050081, 0x00000010, 0x0000001b,
	0x00000013, 0x0000001a, 0x00050051, 0x00000006, 0x0000001e, 0x0000001b,
	0x00000000, 0x00050051, 0x00000006, 0x0000001f, 0x0000001b, 0x00000001,
	0x00070050, 0x00000007, 0x00000020, 0x0000001e, 0x0000001f, 0x0000001c,
	0x0000001d, 0x00050041, 0x00000021, 0x00000022, 0x0000000d, 0x0000000f,
	0x0003003e, 0x00000022, 0x00000020, 0x0004003d, 0x00000014, 0x00000027,
	0x00000026, 0x00050041, 0x00000029, 0x0000002a, 0x00000017, 0x00000028,
	0x0004003d, 0x00000014, 0x0000002b, 0x0000002a, 0x00050085, 0x00000014,
	0x0000002c, 0x00000027, 0x0000002b, 0x0003003e, 0x00000024, 0x0000002c,
	0x000100fd, 0x00010038,
}

// Fragment shader SPIR-V (compiled from GLSL equivalent):
//
//	#version 450
//	layout(location = 0) in vec3 fragColor;
//	layout(location = 0) out vec4 outColor;
//	void main() {
//	    outColor = vec4(fragColor, 1.0);
//	}
var fragmentShaderCode = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x00000013, 0x00000000, 0x00020011,
	0x00000001, 0x0006000b, 0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e,
	0x00000000, 0x0003000e, 0x00000000, 0x00000001, 0x0007000f, 0x00000004,
	0x00000004, 0x6e69616d, 0x00000000, 0x00000009, 0x0000000c, 0x00030010,
	0x00000004, 0x00000007, 0x00030003, 0x00000002, 0x000001c2, 0x00040005,
	0x00000004, 0x6e69616d, 0x00000000, 0x00050005, 0x00000009, 0x4374756f,
	0x726f6c6f, 0x00000000, 0x00050005, 0x0000000c, 0x67617266, 0x6f6c6f43,
	0x00000072, 0x00040047, 0x00000009, 0x0000001e, 0x00000000, 0x00040047,
	0x0000000c, 0x0000001e, 0x00000000, 0x00020013, 0x00000002, 0x00030021,
	0x00000003, 0x00000002, 0x00030016, 0x00000006, 0x00000020, 0x00040017,
	0x00000007, 0x00000006, 0x00000004, 0x00040020, 0x00000008, 0x00000003,
	0x00000007, 0x0004003b, 0x00000008, 0x00000009, 0x00000003, 0x00040017,
	0x0000000a, 0x00000006, 0x00000003, 0x00040020, 0x0000000b, 0x00000001,
	0x0000000a, 0x0004003b, 0x0000000b, 0x0000000c, 0x00000001, 0x0004002b,
	0x00000006, 0x0000000e, 0x3f800000, 0x00050036, 0x00000002, 0x00000004,
	0x00000000, 0x00000003, 0x000200f8, 0x00000005, 0x0004003d, 0x0000000a,
	0x0000000d, 0x0000000c, 0x00050051, 0x00000006, 0x0000000f, 0x0000000d,
	0x00000000, 0x00050051, 0x00000006, 0x00000010, 0x0000000d, 0x00000001,
	0x00050051, 0x00000006, 0x00000011, 0x0000000d, 0x00000002, 0x00070050,
	0x00000007, 0x00000012, 0x0000000f, 0x00000010, 0x00000011, 0x0000000e,
	0x0003003e, 0x00000009, 0x00000012, 0x000100fd, 0x00010038,
}

func main() {
	fmt.Println("=== Vulkan Push Constants Example ===")
	fmt.Println("Demonstrates a complete offscreen triangle rendering pipeline")
	fmt.Println()

	// -----------------------------------------------------------------------
	// 1. Create Vulkan instance
	// -----------------------------------------------------------------------
	fmt.Println("1. Creating Vulkan instance...")
	instance, err := vulkan.CreateInstance(&vulkan.InstanceCreateInfo{
		ApplicationInfo: &vulkan.ApplicationInfo{
			ApplicationName:    "Graphics Pipeline Example",
			ApplicationVersion: vulkan.MakeVersion(1, 0, 0),
			EngineName:         "Example Engine",
			EngineVersion:      vulkan.MakeVersion(1, 0, 0),
			APIVersion:         vulkan.Version13,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create Vulkan instance: %v", err)
	}
	defer vulkan.DestroyInstance(instance)
	fmt.Println("   ✓ Vulkan instance created")

	// -----------------------------------------------------------------------
	// 2. Select physical device
	// -----------------------------------------------------------------------
	fmt.Println("\n2. Selecting physical device...")
	physicalDevices, err := vulkan.EnumeratePhysicalDevices(instance)
	if err != nil {
		log.Fatalf("Failed to enumerate devices: %v", err)
	}
	if len(physicalDevices) == 0 {
		log.Fatal("No physical devices found")
	}
	physicalDevice := physicalDevices[0]
	props := vulkan.GetPhysicalDeviceProperties(physicalDevice)
	fmt.Printf("   ✓ Using device: %s\n", props.DeviceName)

	// -----------------------------------------------------------------------
	// 3. Find graphics queue family
	// -----------------------------------------------------------------------
	fmt.Println("\n3. Finding graphics queue family...")
	queueFamilies := vulkan.GetPhysicalDeviceQueueFamilyProperties(physicalDevice)
	graphicsQueueFamily := ^uint32(0)
	for i, qf := range queueFamilies {
		if qf.QueueFlags&vulkan.QueueGraphicsBit != 0 {
			graphicsQueueFamily = uint32(i)
			break
		}
	}
	if graphicsQueueFamily == ^uint32(0) {
		log.Fatal("No graphics queue family found")
	}
	fmt.Printf("   ✓ Graphics queue family: %d\n", graphicsQueueFamily)

	// -----------------------------------------------------------------------
	// 4. Create logical device and get queue
	// -----------------------------------------------------------------------
	fmt.Println("\n4. Creating logical device...")
	device, err := vulkan.CreateDevice(physicalDevice, &vulkan.DeviceCreateInfo{
		QueueCreateInfos: []vulkan.DeviceQueueCreateInfo{
			{
				QueueFamilyIndex: graphicsQueueFamily,
				QueuePriorities:  []float32{1.0},
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create device: %v", err)
	}
	defer vulkan.DestroyDevice(device)
	queue := vulkan.GetDeviceQueue(device, graphicsQueueFamily, 0)
	fmt.Println("   ✓ Device and queue created")

	// -----------------------------------------------------------------------
	// 5. Create a render target image (offscreen color attachment)
	// -----------------------------------------------------------------------
	fmt.Println("\n5. Creating offscreen render target...")
	const (
		renderWidth  = 800
		renderHeight = 600
	)
	renderFormat := vulkan.FormatR8G8B8A8Unorm

	image, err := vulkan.CreateImage(device, &vulkan.ImageCreateInfo{
		ImageType:     vulkan.ImageType2D,
		Format:        renderFormat,
		Extent:        vulkan.Extent3D{Width: renderWidth, Height: renderHeight, Depth: 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vulkan.SampleCount1Bit,
		Tiling:        vulkan.ImageTilingOptimal,
		Usage:         vulkan.ImageUsageColorAttachmentBit | vulkan.ImageUsageTransferSrcBit,
		SharingMode:   vulkan.SharingModeExclusive,
		InitialLayout: vulkan.ImageLayoutUndefined,
	})
	if err != nil {
		log.Fatalf("Failed to create image: %v", err)
	}
	defer vulkan.DestroyImage(device, image)
	fmt.Printf("   ✓ Render target image created (%dx%d, R8G8B8A8)\n", renderWidth, renderHeight)

	// Allocate and bind memory for the image
	memProps := vulkan.GetPhysicalDeviceMemoryProperties(physicalDevice)
	imageMemReqs := vulkan.GetImageMemoryRequirements(device, image)
	memTypeIndex, found := vulkan.FindMemoryType(memProps, imageMemReqs.MemoryTypeBits, vulkan.MemoryPropertyDeviceLocalBit)
	if !found {
		log.Fatal("Failed to find suitable memory type for render target")
	}

	imageMemory, err := vulkan.AllocateMemory(device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  imageMemReqs.Size,
		MemoryTypeIndex: memTypeIndex,
	})
	if err != nil {
		log.Fatalf("Failed to allocate image memory: %v", err)
	}
	defer vulkan.FreeMemory(device, imageMemory)

	if err := vulkan.BindImageMemory(device, image, imageMemory, 0); err != nil {
		log.Fatalf("Failed to bind image memory: %v", err)
	}
	fmt.Println("   ✓ Image memory allocated and bound")

	// Create image view
	imageView, err := vulkan.CreateImageView(device, &vulkan.ImageViewCreateInfo{
		Image:    image,
		ViewType: vulkan.ImageViewType2D,
		Format:   renderFormat,
		SubresourceRange: vulkan.ImageSubresourceRange{
			AspectMask:     vulkan.ImageAspectColorBit,
			BaseMipLevel:   0,
			LevelCount:     1,
			BaseArrayLayer: 0,
			LayerCount:     1,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create image view: %v", err)
	}
	defer vulkan.DestroyImageView(device, imageView)
	fmt.Println("   ✓ Image view created")

	// -----------------------------------------------------------------------
	// 6. Create render pass
	// -----------------------------------------------------------------------
	fmt.Println("\n6. Creating render pass...")
	renderPass, err := vulkan.CreateRenderPass(device, &vulkan.RenderPassCreateInfo{
		Attachments: []vulkan.AttachmentDescription{
			{
				Format:         renderFormat,
				Samples:        vulkan.SampleCount1Bit,
				LoadOp:         vulkan.AttachmentLoadOpClear,
				StoreOp:        vulkan.AttachmentStoreOpStore,
				StencilLoadOp:  vulkan.AttachmentLoadOpDontCare,
				StencilStoreOp: vulkan.AttachmentStoreOpDontCare,
				InitialLayout:  vulkan.ImageLayoutUndefined,
				FinalLayout:    vulkan.ImageLayoutColorAttachmentOptimal,
			},
		},
		Subpasses: []vulkan.SubpassDescription{
			{
				PipelineBindPoint: vulkan.PipelineBindPointGraphics,
				ColorAttachments: []vulkan.AttachmentReference{
					{Attachment: 0, Layout: vulkan.ImageLayoutColorAttachmentOptimal},
				},
			},
		},
		Dependencies: []vulkan.SubpassDependency{
			{
				SrcSubpass:    vulkan.SubpassExternal,
				DstSubpass:    0,
				SrcStageMask:  vulkan.PipelineStageColorAttachmentOutputBit,
				DstStageMask:  vulkan.PipelineStageColorAttachmentOutputBit,
				SrcAccessMask: 0,
				DstAccessMask: vulkan.AccessColorAttachmentWriteBit,
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create render pass: %v", err)
	}
	defer vulkan.DestroyRenderPass(device, renderPass)
	fmt.Println("   ✓ Render pass created (1 color attachment, clear-to-store)")

	// -----------------------------------------------------------------------
	// 7. Create framebuffer
	// -----------------------------------------------------------------------
	fmt.Println("\n7. Creating framebuffer...")
	framebuffer, err := vulkan.CreateFramebuffer(device, &vulkan.FramebufferCreateInfo{
		RenderPass:  renderPass,
		Attachments: []vulkan.ImageView{imageView},
		Width:       renderWidth,
		Height:      renderHeight,
		Layers:      1,
	})
	if err != nil {
		log.Fatalf("Failed to create framebuffer: %v", err)
	}
	defer vulkan.DestroyFramebuffer(device, framebuffer)
	fmt.Println("   ✓ Framebuffer created")

	// -----------------------------------------------------------------------
	// 8. Create vertex buffer
	// -----------------------------------------------------------------------
	fmt.Println("\n8. Creating vertex buffer...")
	vertexDataSize := vulkan.DeviceSize(len(triangleVertices)) * vulkan.DeviceSize(unsafe.Sizeof(triangleVertices[0]))

	vertexBuffer, err := vulkan.CreateBuffer(device, &vulkan.BufferCreateInfo{
		Size:        vertexDataSize,
		Usage:       vulkan.BufferUsageVertexBufferBit,
		SharingMode: vulkan.SharingModeExclusive,
	})
	if err != nil {
		log.Fatalf("Failed to create vertex buffer: %v", err)
	}
	defer vulkan.DestroyBuffer(device, vertexBuffer)

	bufferMemReqs := vulkan.GetBufferMemoryRequirements(device, vertexBuffer)
	bufferMemType, found := vulkan.FindMemoryType(memProps, bufferMemReqs.MemoryTypeBits,
		vulkan.MemoryPropertyHostVisibleBit|vulkan.MemoryPropertyHostCoherentBit)
	if !found {
		log.Fatal("Failed to find suitable memory type for vertex buffer")
	}

	vertexBufferMemory, err := vulkan.AllocateMemory(device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  bufferMemReqs.Size,
		MemoryTypeIndex: bufferMemType,
	})
	if err != nil {
		log.Fatalf("Failed to allocate vertex buffer memory: %v", err)
	}
	defer vulkan.FreeMemory(device, vertexBufferMemory)

	if err := vulkan.BindBufferMemory(device, vertexBuffer, vertexBufferMemory, 0); err != nil {
		log.Fatalf("Failed to bind vertex buffer memory: %v", err)
	}

	// Map memory and upload vertex data
	mapped, err := vulkan.MapMemory(device, vertexBufferMemory, 0, vertexDataSize, 0)
	if err != nil {
		log.Fatalf("Failed to map vertex buffer memory: %v", err)
	}

	// Copy vertex data
	src := unsafe.Slice((*byte)(unsafe.Pointer(&triangleVertices[0])), int(vertexDataSize))
	dst := unsafe.Slice((*byte)(mapped), int(vertexDataSize))
	copy(dst, src)

	vulkan.UnmapMemory(device, vertexBufferMemory)
	fmt.Printf("   ✓ Vertex buffer created and uploaded (%d vertices, %d bytes)\n",
		len(triangleVertices), vertexDataSize)

	// -----------------------------------------------------------------------
	// 9. Create shader modules
	// -----------------------------------------------------------------------
	fmt.Println("\n9. Creating shader modules...")
	vertShaderModule, err := vulkan.CreateShaderModule(device, &vulkan.ShaderModuleCreateInfo{
		CodeSize: uint32(len(vertexShaderCode) * 4),
		Code:     vertexShaderCode,
	})
	if err != nil {
		log.Fatalf("Failed to create vertex shader module: %v", err)
	}
	defer vulkan.DestroyShaderModule(device, vertShaderModule)
	fmt.Println("   ✓ Vertex shader module created")

	fragShaderModule, err := vulkan.CreateShaderModule(device, &vulkan.ShaderModuleCreateInfo{
		CodeSize: uint32(len(fragmentShaderCode) * 4),
		Code:     fragmentShaderCode,
	})
	if err != nil {
		log.Fatalf("Failed to create fragment shader module: %v", err)
	}
	defer vulkan.DestroyShaderModule(device, fragShaderModule)
	fmt.Println("   ✓ Fragment shader module created")

	// -----------------------------------------------------------------------
	// 10. Create pipeline layout
	// -----------------------------------------------------------------------
	fmt.Println("\n10. Creating pipeline layout...")
	pipelineLayout, err := vulkan.CreatePipelineLayout(device, &vulkan.PipelineLayoutCreateInfo{
		PushConstants: []vulkan.PushConstantRange{
			{
				StageFlags: vulkan.ShaderStageVertexBit,
				Offset:     0,
				Size:       uint32(unsafe.Sizeof(PushConstantsData{})),
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create pipeline layout: %v", err)
	}
	defer vulkan.DestroyPipelineLayout(device, pipelineLayout)
	fmt.Println("   ✓ Pipeline layout created (with push constants)")

	// -----------------------------------------------------------------------
	// 11. Create graphics pipeline
	// -----------------------------------------------------------------------
	fmt.Println("\n11. Creating graphics pipeline...")

	graphicsPipelineCreateInfo := vulkan.GraphicsPipelineCreateInfo{
		Stages: []vulkan.PipelineShaderStageCreateInfo{
			{
				Stage:  vulkan.ShaderStageVertexBit,
				Module: vertShaderModule,
				Name:   "main",
			},
			{
				Stage:  vulkan.ShaderStageFragmentBit,
				Module: fragShaderModule,
				Name:   "main",
			},
		},
		VertexInputState: &vulkan.PipelineVertexInputStateCreateInfo{
			VertexBindingDescriptions: []vulkan.VertexInputBindingDescription{
				{
					Binding:   0,
					Stride:    uint32(unsafe.Sizeof(Vertex{})),
					InputRate: vulkan.VertexInputRateVertex,
				},
			},
			VertexAttributeDescriptions: []vulkan.VertexInputAttributeDescription{
				// position: vec2 (2 floats at offset 0)
				// VK_FORMAT_R32G32_SFLOAT = 103
				{Location: 0, Binding: 0, Format: vulkan.Format(103), Offset: 0},
				// color: vec3 (3 floats at offset 8)
				// VK_FORMAT_R32G32B32_SFLOAT = 106
				{Location: 1, Binding: 0, Format: vulkan.Format(106), Offset: 8},
			},
		},
		InputAssemblyState: &vulkan.PipelineInputAssemblyStateCreateInfo{
			Topology:               vulkan.PrimitiveTopologyTriangleList,
			PrimitiveRestartEnable: false,
		},
		ViewportState: &vulkan.PipelineViewportStateCreateInfo{
			Viewports: []vulkan.Viewport{
				{X: 0, Y: 0, Width: renderWidth, Height: renderHeight, MinDepth: 0, MaxDepth: 1},
			},
			Scissors: []vulkan.Rect2D{
				{Offset: vulkan.Offset2D{X: 0, Y: 0}, Extent: vulkan.Extent2D{Width: renderWidth, Height: renderHeight}},
			},
		},
		RasterizationState: &vulkan.PipelineRasterizationStateCreateInfo{
			DepthClampEnable:        false,
			RasterizerDiscardEnable: false,
			PolygonMode:             vulkan.PolygonModeFill,
			CullMode:                vulkan.CullModeBack,
			FrontFace:               vulkan.FrontFaceCounterClockwise,
			DepthBiasEnable:         false,
			LineWidth:               1.0,
		},
		MultisampleState: &vulkan.PipelineMultisampleStateCreateInfo{
			RasterizationSamples: vulkan.SampleCount1Bit,
			SampleShadingEnable:  false,
		},
		ColorBlendState: &vulkan.PipelineColorBlendStateCreateInfo{
			LogicOpEnable: false,
			Attachments: []vulkan.PipelineColorBlendAttachmentState{
				{
					BlendEnable:         false,
					SrcColorBlendFactor: vulkan.BlendFactorOne,
					DstColorBlendFactor: vulkan.BlendFactorZero,
					ColorBlendOp:        vulkan.BlendOpAdd,
					SrcAlphaBlendFactor: vulkan.BlendFactorOne,
					DstAlphaBlendFactor: vulkan.BlendFactorZero,
					AlphaBlendOp:        vulkan.BlendOpAdd,
					ColorWriteMask:      vulkan.ColorComponentAll,
				},
			},
		},
		Layout:     pipelineLayout,
		RenderPass: renderPass,
		Subpass:    0,
	}

	pipelines, err := vulkan.CreateGraphicsPipelines(device, vulkan.PipelineCache(nil),
		[]vulkan.GraphicsPipelineCreateInfo{graphicsPipelineCreateInfo})
	if err != nil {
		log.Fatalf("Failed to create graphics pipeline: %v", err)
	}
	graphicsPipeline := pipelines[0]
	defer vulkan.DestroyPipeline(device, graphicsPipeline)
	fmt.Println("   ✓ Graphics pipeline created")
	fmt.Println("     Stages: vertex + fragment")
	fmt.Println("     Topology: triangle list")
	fmt.Println("     Polygon mode: fill")
	fmt.Println("     Cull mode: back face")

	// -----------------------------------------------------------------------
	// 12. Create command pool and buffer
	// -----------------------------------------------------------------------
	fmt.Println("\n12. Creating command pool and buffer...")
	commandPool, err := vulkan.CreateCommandPool(device, &vulkan.CommandPoolCreateInfo{
		Flags:            vulkan.CommandPoolCreateResetCommandBufferBit,
		QueueFamilyIndex: graphicsQueueFamily,
	})
	if err != nil {
		log.Fatalf("Failed to create command pool: %v", err)
	}
	defer vulkan.DestroyCommandPool(device, commandPool)

	commandBuffers, err := vulkan.AllocateCommandBuffers(device, &vulkan.CommandBufferAllocateInfo{
		CommandPool:        commandPool,
		Level:              vulkan.CommandBufferLevelPrimary,
		CommandBufferCount: 1,
	})
	if err != nil {
		log.Fatalf("Failed to allocate command buffers: %v", err)
	}
	cb := commandBuffers[0]
	fmt.Println("   ✓ Command buffer allocated")

	// -----------------------------------------------------------------------
	// 13. Record rendering commands
	// -----------------------------------------------------------------------
	fmt.Println("\n13. Recording rendering commands...")

	if err := vulkan.BeginCommandBuffer(cb, &vulkan.CommandBufferBeginInfo{
		Flags: vulkan.CommandBufferUsageOneTimeSubmitBit,
	}); err != nil {
		log.Fatalf("Failed to begin command buffer: %v", err)
	}

	// Begin render pass — clear to dark blue
	vulkan.CmdBeginRenderPass(cb, &vulkan.RenderPassBeginInfo{
		RenderPass:  renderPass,
		Framebuffer: framebuffer,
		RenderArea: vulkan.Rect2D{
			Offset: vulkan.Offset2D{X: 0, Y: 0},
			Extent: vulkan.Extent2D{Width: renderWidth, Height: renderHeight},
		},
		ClearValues: []vulkan.ClearValue{
			{Color: vulkan.ClearColorValue{Float32: [4]float32{0.0, 0.0, 0.2, 1.0}}},
		},
	}, vulkan.SubpassContentsInline)

	// Bind the graphics pipeline
	vulkan.CmdBindPipeline(cb, vulkan.PipelineBindPointGraphics, graphicsPipeline)

	// Bind vertex buffer
	vulkan.CmdBindVertexBuffers(
		cb, 0,
		[]vulkan.Buffer{vertexBuffer},
		[]vulkan.DeviceSize{0},
	)

	// Draw three triangles with different offsets and colors using push constants

	// Triangle 1: Left, Reddish
	pc1 := PushConstantsData{
		OffsetX: -0.4, OffsetY: 0.0,
		ColorR: 1.0, ColorG: 0.2, ColorB: 0.2,
	}
	vulkan.CmdPushConstantsTyped(cb, pipelineLayout, vulkan.ShaderStageVertexBit, 0, &pc1)
	vulkan.CmdDraw(cb, uint32(len(triangleVertices)), 1, 0, 0)

	// Triangle 2: Center, Greenish
	pc2 := PushConstantsData{
		OffsetX: 0.0, OffsetY: 0.2,
		ColorR: 0.2, ColorG: 1.0, ColorB: 0.2,
	}
	vulkan.CmdPushConstantsTyped(cb, pipelineLayout, vulkan.ShaderStageVertexBit, 0, &pc2)
	vulkan.CmdDraw(cb, uint32(len(triangleVertices)), 1, 0, 0)

	// Triangle 3: Right, Bluish
	pc3 := PushConstantsData{
		OffsetX: 0.4, OffsetY: -0.2,
		ColorR: 0.2, ColorG: 0.2, ColorB: 1.0,
	}
	vulkan.CmdPushConstantsTyped(cb, pipelineLayout, vulkan.ShaderStageVertexBit, 0, &pc3)
	vulkan.CmdDraw(cb, uint32(len(triangleVertices)), 1, 0, 0)

	// End render pass
	vulkan.CmdEndRenderPass(cb)

	if err := vulkan.EndCommandBuffer(cb); err != nil {
		log.Fatalf("Failed to end command buffer: %v", err)
	}
	fmt.Println("   ✓ Commands recorded:")
	fmt.Println("     BeginRenderPass (clear to dark blue)")
	fmt.Println("     BindPipeline (graphics)")
	fmt.Println("     BindVertexBuffers")
	fmt.Println("     Draw 3 triangles (3 vertices, 1 instance each)")
	fmt.Println("     EndRenderPass")

	// -----------------------------------------------------------------------
	// 14. Submit and wait
	// -----------------------------------------------------------------------
	fmt.Println("\n14. Submitting to GPU...")
	fence, err := vulkan.CreateFence(device, &vulkan.FenceCreateInfo{})
	if err != nil {
		log.Fatalf("Failed to create fence: %v", err)
	}
	defer vulkan.DestroyFence(device, fence)

	if err := vulkan.QueueSubmit(queue, []vulkan.SubmitInfo{
		{CommandBuffers: []vulkan.CommandBuffer{cb}},
	}, fence); err != nil {
		log.Fatalf("Failed to submit: %v", err)
	}

	if _, err := vulkan.WaitForFences(device, []vulkan.Fence{fence}, true, ^uint64(0)); err != nil {
		log.Fatalf("Failed to wait for fence: %v", err)
	}
	fmt.Println("   ✓ GPU execution complete")

	// -----------------------------------------------------------------------
	// 15. Summary
	// -----------------------------------------------------------------------
	fmt.Println("\n=== Push Constants Example Complete ===")
	fmt.Println()
	fmt.Println("Pipeline state objects demonstrated:")
	fmt.Println("  ✓ Vertex input state (binding + attribute descriptions)")
	fmt.Println("  ✓ Input assembly state (triangle list topology)")
	fmt.Println("  ✓ Viewport / scissor state (static)")
	fmt.Println("  ✓ Rasterization state (fill, back-face cull, CCW)")
	fmt.Println("  ✓ Multisample state (1 sample)")
	fmt.Println("  ✓ Color blend state (no blending, write RGBA)")
	fmt.Println("  ✓ Pipeline layout (with push constant range)")
	fmt.Println()
	fmt.Println("Rendering commands demonstrated:")
	fmt.Println("  ✓ CmdBeginRenderPass / CmdEndRenderPass")
	fmt.Println("  ✓ CmdBindPipeline (graphics)")
	fmt.Println("  ✓ CmdBindVertexBuffers")
	fmt.Println("  ✓ CmdPushConstantsTyped (Vertex shader)")
	fmt.Println("  ✓ CmdDraw (non-indexed, multiple draws with push constants)")
	fmt.Println()
	fmt.Println("Resource management demonstrated:")
	fmt.Println("  ✓ Offscreen render target (image + image view)")
	fmt.Println("  ✓ Render pass (color attachment, clear→store)")
	fmt.Println("  ✓ Framebuffer")
	fmt.Println("  ✓ Vertex buffer (host-visible, mapped upload)")
	fmt.Println("  ✓ Shader modules (vertex + fragment)")
	fmt.Println("  ✓ Fence-based CPU/GPU synchronisation")
}
