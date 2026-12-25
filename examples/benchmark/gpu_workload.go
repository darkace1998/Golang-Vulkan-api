package main

import (
	"fmt"
	"time"
	"unsafe"

	vulkan "github.com/darkace1998/golang-vulkan-api"
)

// workloadShaderCode is the SPIR-V (glslangValidator -V, spirv-opt -O) for the
// following compute shader, which fills a frame-sized buffer with a pattern
// whose cost is proportional to the iteration count:
//
//	#version 450
//	layout(local_size_x = 8, local_size_y = 8) in;
//	layout(std430, set = 0, binding = 0) writeonly buffer Frame { uint pixels[]; };
//	layout(push_constant) uniform Params { uint width; uint height; uint iterations; float time; };
//	void main() {
//	    uvec2 id = gl_GlobalInvocationID.xy;
//	    if (id.x >= width || id.y >= height) return;
//	    vec2 p = vec2(id) / vec2(width, height) * 6.2831853;
//	    vec3 color = vec3(p, time);
//	    for (uint i = 0u; i < iterations; i++) {
//	        color = sin(color.yzx * 1.7 + time) + cos(color.zxy * 1.3 + p.xyx);
//	    }
//	    pixels[id.y * width + id.x] = packUnorm4x8(vec4(color * 0.25 + 0.5, 1.0));
//	}
var workloadShaderCode = []uint32{
	0x07230203, 0x00010000, 0x0008000b, 0x0000008f, 0x00000000, 0x00020011, 0x00000001, 0x0006000b,
	0x00000001, 0x4c534c47, 0x6474732e, 0x3035342e, 0x00000000, 0x0003000e, 0x00000000, 0x00000001,
	0x0006000f, 0x00000005, 0x00000004, 0x6e69616d, 0x00000000, 0x0000000c, 0x00060010, 0x00000004,
	0x00000011, 0x00000008, 0x00000008, 0x00000001, 0x00040047, 0x0000000c, 0x0000000b, 0x0000001c,
	0x00030047, 0x00000015, 0x00000002, 0x00050048, 0x00000015, 0x00000000, 0x00000023, 0x00000000,
	0x00050048, 0x00000015, 0x00000001, 0x00000023, 0x00000004, 0x00050048, 0x00000015, 0x00000002,
	0x00000023, 0x00000008, 0x00050048, 0x00000015, 0x00000003, 0x00000023, 0x0000000c, 0x00040047,
	0x00000065, 0x00000006, 0x00000004, 0x00030047, 0x00000066, 0x00000003, 0x00040048, 0x00000066,
	0x00000000, 0x00000019, 0x00050048, 0x00000066, 0x00000000, 0x00000023, 0x00000000, 0x00030047,
	0x00000068, 0x00000019, 0x00040047, 0x00000068, 0x00000021, 0x00000000, 0x00040047, 0x00000068,
	0x00000022, 0x00000000, 0x00040047, 0x00000081, 0x0000000b, 0x00000019, 0x00020013, 0x00000002,
	0x00030021, 0x00000003, 0x00000002, 0x00040015, 0x00000006, 0x00000020, 0x00000000, 0x00040017,
	0x00000007, 0x00000006, 0x00000002, 0x00040017, 0x0000000a, 0x00000006, 0x00000003, 0x00040020,
	0x0000000b, 0x00000001, 0x0000000a, 0x0004003b, 0x0000000b, 0x0000000c, 0x00000001, 0x00020014,
	0x0000000f, 0x0004002b, 0x00000006, 0x00000010, 0x00000000, 0x00030016, 0x00000014, 0x00000020,
	0x0006001e, 0x00000015, 0x00000006, 0x00000006, 0x00000006, 0x00000014, 0x00040020, 0x00000016,
	0x00000009, 0x00000015, 0x0004003b, 0x00000016, 0x00000017, 0x00000009, 0x00040015, 0x00000018,
	0x00000020, 0x00000001, 0x0004002b, 0x00000018, 0x00000019, 0x00000000, 0x00040020, 0x0000001a,
	0x00000009, 0x00000006, 0x0004002b, 0x00000006, 0x00000021, 0x00000001, 0x0004002b, 0x00000018,
	0x00000024, 0x00000001, 0x00040017, 0x0000002c, 0x00000014, 0x00000002, 0x0004002b, 0x00000014,
	0x00000039, 0x40c90fdb, 0x00040017, 0x0000003b, 0x00000014, 0x00000003, 0x0004002b, 0x00000018,
	0x0000003f, 0x00000003, 0x00040020, 0x00000040, 0x00000009, 0x00000014, 0x0004002b, 0x00000018,
	0x0000004d, 0x00000002, 0x0004002b, 0x00000014, 0x00000053, 0x3fd9999a, 0x0004002b, 0x00000014,
	0x0000005c, 0x3fa66666, 0x0003001d, 0x00000065, 0x00000006, 0x0003001e, 0x00000066, 0x00000065,
	0x00040020, 0x00000067, 0x00000002, 0x00000066, 0x0004003b, 0x00000067, 0x00000068, 0x00000002,
	0x0004002b, 0x00000014, 0x00000072, 0x3e800000, 0x0004002b, 0x00000014, 0x00000074, 0x3f000000,
	0x0004002b, 0x00000014, 0x00000077, 0x3f800000, 0x00040017, 0x00000078, 0x00000014, 0x00000004,
	0x00040020, 0x0000007e, 0x00000002, 0x00000006, 0x0004002b, 0x00000006, 0x00000080, 0x00000008,
	0x0006002c, 0x0000000a, 0x00000081, 0x00000080, 0x00000080, 0x00000021, 0x0006002c, 0x0000003b,
	0x0000008e, 0x00000074, 0x00000074, 0x00000074, 0x00050036, 0x00000002, 0x00000004, 0x00000000,
	0x00000003, 0x000200f8, 0x00000005, 0x000300f7, 0x00000082, 0x00000000, 0x000300fb, 0x00000010,
	0x00000083, 0x000200f8, 0x00000083, 0x0004003d, 0x0000000a, 0x0000000d, 0x0000000c, 0x0007004f,
	0x00000007, 0x0000000e, 0x0000000d, 0x0000000d, 0x00000000, 0x00000001, 0x00050051, 0x00000006,
	0x00000013, 0x0000000d, 0x00000000, 0x00050041, 0x0000001a, 0x0000001b, 0x00000017, 0x00000019,
	0x0004003d, 0x00000006, 0x0000001c, 0x0000001b, 0x000500ae, 0x0000000f, 0x0000001d, 0x00000013,
	0x0000001c, 0x000400a8, 0x0000000f, 0x0000001e, 0x0000001d, 0x000300f7, 0x00000020, 0x00000000,
	0x000400fa, 0x0000001e, 0x0000001f, 0x00000020, 0x000200f8, 0x0000001f, 0x00050051, 0x00000006,
	0x00000023, 0x0000000d, 0x00000001, 0x00050041, 0x0000001a, 0x00000025, 0x00000017, 0x00000024,
	0x0004003d, 0x00000006, 0x00000026, 0x00000025, 0x000500ae, 0x0000000f, 0x00000027, 0x00000023,
	0x00000026, 0x000200f9, 0x00000020, 0x000200f8, 0x00000020, 0x000700f5, 0x0000000f, 0x00000028,
	0x0000001d, 0x00000083, 0x00000027, 0x0000001f, 0x000300f7, 0x0000002a, 0x00000000, 0x000400fa,
	0x00000028, 0x00000029, 0x0000002a, 0x000200f8, 0x00000029, 0x000200f9, 0x00000082, 0x000200f8,
	0x0000002a, 0x00040070, 0x0000002c, 0x00000030, 0x0000000e, 0x00040070, 0x00000014, 0x00000033,
	0x0000001c, 0x00050041, 0x0000001a, 0x00000034, 0x00000017, 0x00000024, 0x0004003d, 0x00000006,
	0x00000035, 0x00000034, 0x00040070, 0x00000014, 0x00000036, 0x00000035, 0x00050050, 0x0000002c,
	0x00000037, 0x00000033, 0x00000036, 0x00050088, 0x0000002c, 0x00000038, 0x00000030, 0x00000037,
	0x0005008e, 0x0000002c, 0x0000003a, 0x00000038, 0x00000039, 0x00050041, 0x00000040, 0x00000041,
	0x00000017, 0x0000003f, 0x0004003d, 0x00000014, 0x00000042, 0x00000041, 0x00050051, 0x00000014,
	0x00000043, 0x0000003a, 0x00000000, 0x00050051, 0x00000014, 0x00000044, 0x0000003a, 0x00000001,
	0x00060050, 0x0000003b, 0x00000045, 0x00000043, 0x00000044, 0x00000042, 0x000200f9, 0x00000047,
	0x000200f8, 0x00000047, 0x000700f5, 0x0000003b, 0x0000008d, 0x00000045, 0x0000002a, 0x00000062,
	0x00000048, 0x000700f5, 0x00000006, 0x0000008c, 0x00000010, 0x0000002a, 0x00000064, 0x00000048,
	0x00050041, 0x0000001a, 0x0000004e, 0x00000017, 0x0000004d, 0x0004003d, 0x00000006, 0x0000004f,
	0x0000004e, 0x000500b0, 0x0000000f, 0x00000050, 0x0000008c, 0x0000004f, 0x000400f6, 0x00000049,
	0x00000048, 0x00000000, 0x000400fa, 0x00000050, 0x00000048, 0x00000049, 0x000200f8, 0x00000048,
	0x0008004f, 0x0000003b, 0x00000052, 0x0000008d, 0x0000008d, 0x00000001, 0x00000002, 0x00000000,
	0x0005008e, 0x0000003b, 0x00000054, 0x00000052, 0x00000053, 0x00060050, 0x0000003b, 0x00000057,
	0x00000042, 0x00000042, 0x00000042, 0x00050081, 0x0000003b, 0x00000058, 0x00000054, 0x00000057,
	0x0006000c, 0x0000003b, 0x00000059, 0x00000001, 0x0000000d, 0x00000058, 0x0008004f, 0x0000003b,
	0x0000005b, 0x0000008d, 0x0000008d, 0x00000002, 0x00000000, 0x00000001, 0x0005008e, 0x0000003b,
	0x0000005d, 0x0000005b, 0x0000005c, 0x0008004f, 0x0000003b, 0x0000005f, 0x0000003a, 0x0000003a,
	0x00000000, 0x00000001, 0x00000000, 0x00050081, 0x0000003b, 0x00000060, 0x0000005d, 0x0000005f,
	0x0006000c, 0x0000003b, 0x00000061, 0x00000001, 0x0000000e, 0x00000060, 0x00050081, 0x0000003b,
	0x00000062, 0x00000059, 0x00000061, 0x00050080, 0x00000006, 0x00000064, 0x0000008c, 0x00000024,
	0x000200f9, 0x00000047, 0x000200f8, 0x00000049, 0x00050051, 0x00000006, 0x0000006a, 0x0000000d,
	0x00000001, 0x00050084, 0x00000006, 0x0000006d, 0x0000006a, 0x0000001c, 0x00050080, 0x00000006,
	0x00000070, 0x0000006d, 0x00000013, 0x0005008e, 0x0000003b, 0x00000073, 0x0000008d, 0x00000072,
	0x00050081, 0x0000003b, 0x00000076, 0x00000073, 0x0000008e, 0x00050051, 0x00000014, 0x00000079,
	0x00000076, 0x00000000, 0x00050051, 0x00000014, 0x0000007a, 0x00000076, 0x00000001, 0x00050051,
	0x00000014, 0x0000007b, 0x00000076, 0x00000002, 0x00070050, 0x00000078, 0x0000007c, 0x00000079,
	0x0000007a, 0x0000007b, 0x00000077, 0x0006000c, 0x00000006, 0x0000007d, 0x00000001, 0x00000037,
	0x0000007c, 0x00060041, 0x0000007e, 0x0000007f, 0x00000068, 0x00000019, 0x00000070, 0x0003003e,
	0x0000007f, 0x0000007d, 0x000200f9, 0x00000082, 0x000200f8, 0x00000082, 0x000100fd, 0x00010038,
}

const (
	workloadLocalSize = 8                // local_size_x and local_size_y of the shader
	frameTimeout      = 30 * time.Second // a frame taking longer is treated as a hang
)

// workloadParams matches the push constant block of the shader.
type workloadParams struct {
	Width, Height, Iterations uint32
	Time                      float32
}

// gpuWorkload renders frames with a compute shader.
type gpuWorkload struct {
	device    vulkan.Device
	queue     vulkan.Queue
	params    workloadParams
	buffer    vulkan.Buffer
	memory    vulkan.DeviceMemory
	shader    vulkan.ShaderModule
	setLayout vulkan.DescriptorSetLayout
	layout    vulkan.PipelineLayout
	pipeline  vulkan.Pipeline
	pool      vulkan.DescriptorPool
	set       vulkan.DescriptorSet
	command   vulkan.CommandBuffer // owned by the command pool of the application
	fence     vulkan.Fence
}

func newGPUWorkload(app *BenchmarkApp) (_ *gpuWorkload, err error) {
	w := &gpuWorkload{
		device: app.device,
		queue:  app.graphicsQueue,
		params: workloadParams{
			Width:      app.resolution.Width,
			Height:     app.resolution.Height,
			Iterations: 64 * uint32(app.quality+1),
		},
	}
	defer func() {
		if err != nil {
			w.destroy()
		}
	}()

	limits := vulkan.GetPhysicalDeviceProperties(app.physicalDevice).Limits
	size := vulkan.DeviceSize(w.params.Width) * vulkan.DeviceSize(w.params.Height) * 4
	groupsX, groupsY := w.groups()
	if size > vulkan.DeviceSize(limits.MaxStorageBufferRange) ||
		groupsX > limits.MaxComputeWorkGroupCount[0] || groupsY > limits.MaxComputeWorkGroupCount[1] {
		return nil, fmt.Errorf("resolution %dx%d exceeds the limits of the device", w.params.Width, w.params.Height)
	}

	if err = w.createFrameBuffer(app.physicalDevice, size); err != nil {
		return nil, err
	}
	if err = w.createPipeline(); err != nil {
		return nil, err
	}

	if w.pool, err = vulkan.CreateDescriptorPool(w.device, &vulkan.DescriptorPoolCreateInfo{
		MaxSets:   1,
		PoolSizes: []vulkan.DescriptorPoolSize{{Type: vulkan.DescriptorTypeStorageBuffer, DescriptorCount: 1}},
	}); err != nil {
		return nil, err
	}
	sets, err := vulkan.AllocateDescriptorSets(w.device, &vulkan.DescriptorSetAllocateInfo{
		DescriptorPool: w.pool,
		SetLayouts:     []vulkan.DescriptorSetLayout{w.setLayout},
	})
	if err != nil {
		return nil, err
	}
	w.set = sets[0]
	vulkan.UpdateDescriptorSets(w.device, []vulkan.WriteDescriptorSet{{
		DstSet:          w.set,
		DescriptorCount: 1,
		DescriptorType:  vulkan.DescriptorTypeStorageBuffer,
		BufferInfo:      []vulkan.DescriptorBufferInfo{{Buffer: w.buffer, Range: size}},
	}}, nil)

	commands, err := vulkan.AllocateCommandBuffers(w.device, &vulkan.CommandBufferAllocateInfo{
		CommandPool:        app.commandPool,
		Level:              vulkan.CommandBufferLevelPrimary,
		CommandBufferCount: 1,
	})
	if err != nil {
		return nil, err
	}
	w.command = commands[0]
	if w.fence, err = vulkan.CreateFence(w.device, &vulkan.FenceCreateInfo{}); err != nil {
		return nil, err
	}
	return w, nil
}

// groups returns the number of work groups that cover the frame.
func (w *gpuWorkload) groups() (x, y uint32) {
	return (w.params.Width-1)/workloadLocalSize + 1, (w.params.Height-1)/workloadLocalSize + 1
}

func (w *gpuWorkload) createFrameBuffer(physicalDevice vulkan.PhysicalDevice, size vulkan.DeviceSize) (err error) {
	if w.buffer, err = vulkan.CreateBuffer(w.device, &vulkan.BufferCreateInfo{
		Size:  size,
		Usage: vulkan.BufferUsageStorageBufferBit,
	}); err != nil {
		return err
	}
	requirements := vulkan.GetBufferMemoryRequirements(w.device, w.buffer)
	memoryType, found := vulkan.FindMemoryType(vulkan.GetPhysicalDeviceMemoryProperties(physicalDevice),
		requirements.MemoryTypeBits, vulkan.MemoryPropertyDeviceLocalBit)
	if !found {
		return fmt.Errorf("no device-local memory type found")
	}
	if w.memory, err = vulkan.AllocateMemory(w.device, &vulkan.MemoryAllocateInfo{
		AllocationSize:  requirements.Size,
		MemoryTypeIndex: memoryType,
	}); err != nil {
		return err
	}
	return vulkan.BindBufferMemory(w.device, w.buffer, w.memory, 0)
}

func (w *gpuWorkload) createPipeline() (err error) {
	if w.shader, err = vulkan.CreateShaderModule(w.device, &vulkan.ShaderModuleCreateInfo{Code: workloadShaderCode}); err != nil {
		return err
	}
	if w.setLayout, err = vulkan.CreateDescriptorSetLayout(w.device, &vulkan.DescriptorSetLayoutCreateInfo{
		Bindings: []vulkan.DescriptorSetLayoutBinding{{
			DescriptorType:  vulkan.DescriptorTypeStorageBuffer,
			DescriptorCount: 1,
			StageFlags:      vulkan.ShaderStageComputeBit,
		}},
	}); err != nil {
		return err
	}
	if w.layout, err = vulkan.CreatePipelineLayout(w.device, &vulkan.PipelineLayoutCreateInfo{
		SetLayouts: []vulkan.DescriptorSetLayout{w.setLayout},
		PushConstants: []vulkan.PushConstantRange{{
			StageFlags: vulkan.ShaderStageComputeBit,
			Size:       uint32(unsafe.Sizeof(workloadParams{})),
		}},
	}); err != nil {
		return err
	}
	pipelines, err := vulkan.CreateComputePipelines(w.device, nil, []vulkan.ComputePipelineCreateInfo{{
		Stage:  vulkan.PipelineShaderStageCreateInfo{Stage: vulkan.ShaderStageComputeBit, Module: w.shader, Name: "main"},
		Layout: w.layout,
	}})
	if err != nil {
		return err
	}
	w.pipeline = pipelines[0]
	return nil
}

// renderFrame submits one frame and waits until the GPU has finished it.
func (w *gpuWorkload) renderFrame(animationTime float32) error {
	w.params.Time = animationTime

	// Beginning a command buffer resets it: the pool has the reset flag.
	if err := vulkan.BeginCommandBuffer(w.command, &vulkan.CommandBufferBeginInfo{
		Flags: vulkan.CommandBufferUsageOneTimeSubmitBit,
	}); err != nil {
		return err
	}
	vulkan.CmdBindPipeline(w.command, vulkan.PipelineBindPointCompute, w.pipeline)
	vulkan.CmdBindDescriptorSets(w.command, vulkan.PipelineBindPointCompute, w.layout, 0, []vulkan.DescriptorSet{w.set}, nil)
	vulkan.CmdPushConstantsTyped(w.command, w.layout, vulkan.ShaderStageComputeBit, 0, &w.params)
	groupsX, groupsY := w.groups()
	vulkan.CmdDispatch(w.command, groupsX, groupsY, 1)
	if err := vulkan.EndCommandBuffer(w.command); err != nil {
		return err
	}

	if err := vulkan.QueueSubmit(w.queue, []vulkan.SubmitInfo{{CommandBuffers: []vulkan.CommandBuffer{w.command}}}, w.fence); err != nil {
		return err
	}
	result, err := vulkan.WaitForFences(w.device, []vulkan.Fence{w.fence}, true, uint64(frameTimeout))
	if err != nil {
		return err
	}
	if result != vulkan.Success {
		return fmt.Errorf("the GPU did not finish a frame within %v", frameTimeout)
	}
	return vulkan.ResetFences(w.device, []vulkan.Fence{w.fence})
}

func (w *gpuWorkload) destroy() {
	// A frame may still be running if waiting for it failed.
	_ = vulkan.DeviceWaitIdle(w.device)

	vulkan.DestroyFence(w.device, w.fence)
	vulkan.DestroyDescriptorPool(w.device, w.pool)
	vulkan.DestroyPipeline(w.device, w.pipeline)
	vulkan.DestroyPipelineLayout(w.device, w.layout)
	vulkan.DestroyDescriptorSetLayout(w.device, w.setLayout)
	vulkan.DestroyShaderModule(w.device, w.shader)
	vulkan.DestroyBuffer(w.device, w.buffer)
	vulkan.FreeMemory(w.device, w.memory)
}
