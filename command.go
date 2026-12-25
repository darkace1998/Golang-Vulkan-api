package vulkan

/*
#include <vulkan/vulkan.h>
#include <stdlib.h>
*/
import "C"
import (
	"runtime"
	"unsafe"
)

// CommandPoolCreateInfo contains command pool creation information
type CommandPoolCreateInfo struct {
	Flags            CommandPoolCreateFlags
	QueueFamilyIndex uint32
}

// CommandPoolCreateFlags represents command pool creation flags
type CommandPoolCreateFlags uint32

const (
	CommandPoolCreateTransientBit          CommandPoolCreateFlags = C.VK_COMMAND_POOL_CREATE_TRANSIENT_BIT
	CommandPoolCreateResetCommandBufferBit CommandPoolCreateFlags = C.VK_COMMAND_POOL_CREATE_RESET_COMMAND_BUFFER_BIT
	CommandPoolCreateProtectedBit          CommandPoolCreateFlags = C.VK_COMMAND_POOL_CREATE_PROTECTED_BIT
)

// CommandBufferAllocateInfo contains command buffer allocation information
type CommandBufferAllocateInfo struct {
	CommandPool        CommandPool
	Level              CommandBufferLevel
	CommandBufferCount uint32
}

// CommandBufferLevel represents command buffer levels
type CommandBufferLevel int32

const (
	CommandBufferLevelPrimary   CommandBufferLevel = C.VK_COMMAND_BUFFER_LEVEL_PRIMARY
	CommandBufferLevelSecondary CommandBufferLevel = C.VK_COMMAND_BUFFER_LEVEL_SECONDARY
)

// CommandBufferBeginInfo contains command buffer begin information
type CommandBufferBeginInfo struct {
	Flags           CommandBufferUsageFlags
	InheritanceInfo *CommandBufferInheritanceInfo
}

// CommandBufferInheritanceInfo contains inheritance info for secondary command buffers
type CommandBufferInheritanceInfo struct {
	RenderPass           RenderPass
	Subpass              uint32
	Framebuffer          Framebuffer
	OcclusionQueryEnable bool
	QueryFlags           QueryControlFlags
	PipelineStatistics   QueryPipelineStatisticFlags
}

// QueryControlFlags represents query control flags
type QueryControlFlags uint32

const (
	QueryControlPreciseBit QueryControlFlags = C.VK_QUERY_CONTROL_PRECISE_BIT
)

// QueryPipelineStatisticFlags represents query pipeline statistic flags
type QueryPipelineStatisticFlags uint32

const (
	QueryPipelineStatisticInputAssemblyVerticesBit                   QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_INPUT_ASSEMBLY_VERTICES_BIT
	QueryPipelineStatisticInputAssemblyPrimitivesBit                 QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_INPUT_ASSEMBLY_PRIMITIVES_BIT
	QueryPipelineStatisticVertexShaderInvocationsBit                 QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_VERTEX_SHADER_INVOCATIONS_BIT
	QueryPipelineStatisticGeometryShaderInvocationsBit               QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_GEOMETRY_SHADER_INVOCATIONS_BIT
	QueryPipelineStatisticGeometryShaderPrimitivesBit                QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_GEOMETRY_SHADER_PRIMITIVES_BIT
	QueryPipelineStatisticClippingInvocationsBit                     QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_CLIPPING_INVOCATIONS_BIT
	QueryPipelineStatisticClippingPrimitivesBit                      QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_CLIPPING_PRIMITIVES_BIT
	QueryPipelineStatisticFragmentShaderInvocationsBit               QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_FRAGMENT_SHADER_INVOCATIONS_BIT
	QueryPipelineStatisticTessellationControlShaderPatchesBit        QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_TESSELLATION_CONTROL_SHADER_PATCHES_BIT
	QueryPipelineStatisticTessellationEvaluationShaderInvocationsBit QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_TESSELLATION_EVALUATION_SHADER_INVOCATIONS_BIT
	QueryPipelineStatisticComputeShaderInvocationsBit                QueryPipelineStatisticFlags = C.VK_QUERY_PIPELINE_STATISTIC_COMPUTE_SHADER_INVOCATIONS_BIT
)

// CommandBufferUsageFlags represents command buffer usage flags
type CommandBufferUsageFlags uint32

const (
	CommandBufferUsageOneTimeSubmitBit      CommandBufferUsageFlags = C.VK_COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT
	CommandBufferUsageRenderPassContinueBit CommandBufferUsageFlags = C.VK_COMMAND_BUFFER_USAGE_RENDER_PASS_CONTINUE_BIT
	CommandBufferUsageSimultaneousUseBit    CommandBufferUsageFlags = C.VK_COMMAND_BUFFER_USAGE_SIMULTANEOUS_USE_BIT
)

// SubmitInfo contains queue submit information
type SubmitInfo struct {
	WaitSemaphores   []Semaphore
	WaitDstStageMask []PipelineStageFlags
	CommandBuffers   []CommandBuffer
	SignalSemaphores []Semaphore
}

// PipelineStageFlags represents pipeline stage flags
type PipelineStageFlags uint32

const (
	PipelineStageTopOfPipeBit                    PipelineStageFlags = C.VK_PIPELINE_STAGE_TOP_OF_PIPE_BIT
	PipelineStageDrawIndirectBit                 PipelineStageFlags = C.VK_PIPELINE_STAGE_DRAW_INDIRECT_BIT
	PipelineStageVertexInputBit                  PipelineStageFlags = C.VK_PIPELINE_STAGE_VERTEX_INPUT_BIT
	PipelineStageVertexShaderBit                 PipelineStageFlags = C.VK_PIPELINE_STAGE_VERTEX_SHADER_BIT
	PipelineStageTessellationControlShaderBit    PipelineStageFlags = C.VK_PIPELINE_STAGE_TESSELLATION_CONTROL_SHADER_BIT
	PipelineStageTessellationEvaluationShaderBit PipelineStageFlags = C.VK_PIPELINE_STAGE_TESSELLATION_EVALUATION_SHADER_BIT
	PipelineStageGeometryShaderBit               PipelineStageFlags = C.VK_PIPELINE_STAGE_GEOMETRY_SHADER_BIT
	PipelineStageFragmentShaderBit               PipelineStageFlags = C.VK_PIPELINE_STAGE_FRAGMENT_SHADER_BIT
	PipelineStageEarlyFragmentTestsBit           PipelineStageFlags = C.VK_PIPELINE_STAGE_EARLY_FRAGMENT_TESTS_BIT
	PipelineStageLateFragmentTestsBit            PipelineStageFlags = C.VK_PIPELINE_STAGE_LATE_FRAGMENT_TESTS_BIT
	PipelineStageColorAttachmentOutputBit        PipelineStageFlags = C.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT
	PipelineStageComputeShaderBit                PipelineStageFlags = C.VK_PIPELINE_STAGE_COMPUTE_SHADER_BIT
	PipelineStageTransferBit                     PipelineStageFlags = C.VK_PIPELINE_STAGE_TRANSFER_BIT
	PipelineStageBottomOfPipeBit                 PipelineStageFlags = C.VK_PIPELINE_STAGE_BOTTOM_OF_PIPE_BIT
	PipelineStageHostBit                         PipelineStageFlags = C.VK_PIPELINE_STAGE_HOST_BIT
	PipelineStageAllGraphicsBit                  PipelineStageFlags = C.VK_PIPELINE_STAGE_ALL_GRAPHICS_BIT
	PipelineStageAllCommandsBit                  PipelineStageFlags = C.VK_PIPELINE_STAGE_ALL_COMMANDS_BIT

	// Stages of VK_KHR_acceleration_structure and VK_KHR_ray_tracing_pipeline
	PipelineStageAccelerationStructureBuildBitKHR PipelineStageFlags = C.VK_PIPELINE_STAGE_ACCELERATION_STRUCTURE_BUILD_BIT_KHR
	PipelineStageRayTracingShaderBitKHR           PipelineStageFlags = C.VK_PIPELINE_STAGE_RAY_TRACING_SHADER_BIT_KHR
)

// SemaphoreCreateInfo contains semaphore creation information
type SemaphoreCreateInfo struct {
	// No fields needed for basic semaphore creation
}

// FenceCreateInfo contains fence creation information
type FenceCreateInfo struct {
	Flags FenceCreateFlags
}

// FenceCreateFlags represents fence creation flags
type FenceCreateFlags uint32

const (
	FenceCreateSignaledBit FenceCreateFlags = C.VK_FENCE_CREATE_SIGNALED_BIT
)

// CreateCommandPool creates a command pool
func CreateCommandPool(device Device, createInfo *CommandPoolCreateInfo) (CommandPool, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}

	var cCreateInfo C.VkCommandPoolCreateInfo
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_COMMAND_POOL_CREATE_INFO
	cCreateInfo.pNext = nil
	cCreateInfo.flags = C.VkCommandPoolCreateFlags(createInfo.Flags)
	cCreateInfo.queueFamilyIndex = C.uint32_t(createInfo.QueueFamilyIndex)

	var commandPool C.VkCommandPool
	result := Result(C.vkCreateCommandPool(C.VkDevice(device), &cCreateInfo, nil, &commandPool))
	if result != Success {
		return nil, NewVulkanError(result, "CreateCommandPool", "Vulkan command pool creation failed")
	}

	trackResource("CommandPool", unsafe.Pointer(commandPool))
	return CommandPool(commandPool), nil
}

// DestroyCommandPool destroys a command pool
func DestroyCommandPool(device Device, commandPool CommandPool) {
	if device == nil || commandPool == nil {
		return
	}
	untrackResource("CommandPool", unsafe.Pointer(commandPool))
	C.vkDestroyCommandPool(C.VkDevice(device), C.VkCommandPool(commandPool), nil)
}

// AllocateCommandBuffers allocates command buffers
func AllocateCommandBuffers(device Device, allocateInfo *CommandBufferAllocateInfo) ([]CommandBuffer, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if allocateInfo == nil {
		return nil, NewValidationError("allocateInfo", "cannot be nil")
	}
	if allocateInfo.CommandBufferCount == 0 {
		return nil, NewValidationError("allocateInfo.CommandBufferCount", "must be greater than zero")
	}
	if allocateInfo.CommandPool == nil {
		return nil, NewValidationError("allocateInfo.CommandPool", "cannot be nil")
	}

	var cAllocateInfo C.VkCommandBufferAllocateInfo
	cAllocateInfo.sType = C.VK_STRUCTURE_TYPE_COMMAND_BUFFER_ALLOCATE_INFO
	cAllocateInfo.pNext = nil
	cAllocateInfo.commandPool = C.VkCommandPool(allocateInfo.CommandPool)
	cAllocateInfo.level = C.VkCommandBufferLevel(allocateInfo.Level)
	cAllocateInfo.commandBufferCount = C.uint32_t(allocateInfo.CommandBufferCount)

	cCommandBuffers := make([]C.VkCommandBuffer, allocateInfo.CommandBufferCount)
	result := Result(C.vkAllocateCommandBuffers(C.VkDevice(device), &cAllocateInfo, &cCommandBuffers[0]))
	if result != Success {
		return nil, NewVulkanError(result, "AllocateCommandBuffers", "Vulkan command buffer allocation failed")
	}

	commandBuffers := make([]CommandBuffer, allocateInfo.CommandBufferCount)
	for i := range commandBuffers {
		commandBuffers[i] = CommandBuffer(cCommandBuffers[i])
		trackChildResource("CommandBuffer", unsafe.Pointer(commandBuffers[i]), "CommandPool", unsafe.Pointer(allocateInfo.CommandPool))
	}

	return commandBuffers, nil
}

// FreeCommandBuffers frees command buffers
func FreeCommandBuffers(device Device, commandPool CommandPool, commandBuffers []CommandBuffer) {
	if device == nil || commandPool == nil || len(commandBuffers) == 0 {
		return
	}

	cCommandBuffers := make([]C.VkCommandBuffer, len(commandBuffers))
	for i, cb := range commandBuffers {
		cCommandBuffers[i] = C.VkCommandBuffer(cb)
		untrackResource("CommandBuffer", unsafe.Pointer(cb))
	}

	C.vkFreeCommandBuffers(C.VkDevice(device), C.VkCommandPool(commandPool), C.uint32_t(len(cCommandBuffers)), &cCommandBuffers[0])
}

// BeginCommandBuffer begins recording a command buffer
func BeginCommandBuffer(commandBuffer CommandBuffer, beginInfo *CommandBufferBeginInfo) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if beginInfo == nil {
		return NewValidationError("beginInfo", "cannot be nil")
	}

	var cBeginInfo C.VkCommandBufferBeginInfo
	cBeginInfo.sType = C.VK_STRUCTURE_TYPE_COMMAND_BUFFER_BEGIN_INFO
	cBeginInfo.pNext = nil
	cBeginInfo.flags = C.VkCommandBufferUsageFlags(beginInfo.Flags)

	// Handle inheritance info for secondary command buffers.
	// cInheritanceInfo must be pinned because its address is stored inside
	// cBeginInfo, which is Go memory passed to C (cgo pointer rules).
	var pinner runtime.Pinner
	defer pinner.Unpin()
	var cInheritanceInfo C.VkCommandBufferInheritanceInfo
	if beginInfo.InheritanceInfo != nil {
		cInheritanceInfo.sType = C.VK_STRUCTURE_TYPE_COMMAND_BUFFER_INHERITANCE_INFO
		cInheritanceInfo.pNext = nil
		cInheritanceInfo.renderPass = C.VkRenderPass(beginInfo.InheritanceInfo.RenderPass)
		cInheritanceInfo.subpass = C.uint32_t(beginInfo.InheritanceInfo.Subpass)
		cInheritanceInfo.framebuffer = C.VkFramebuffer(beginInfo.InheritanceInfo.Framebuffer)
		if beginInfo.InheritanceInfo.OcclusionQueryEnable {
			cInheritanceInfo.occlusionQueryEnable = C.VK_TRUE
		} else {
			cInheritanceInfo.occlusionQueryEnable = C.VK_FALSE
		}
		cInheritanceInfo.queryFlags = C.VkQueryControlFlags(beginInfo.InheritanceInfo.QueryFlags)
		cInheritanceInfo.pipelineStatistics = C.VkQueryPipelineStatisticFlags(beginInfo.InheritanceInfo.PipelineStatistics)
		pinner.Pin(&cInheritanceInfo)
		cBeginInfo.pInheritanceInfo = &cInheritanceInfo
	} else {
		cBeginInfo.pInheritanceInfo = nil
	}

	result := Result(C.vkBeginCommandBuffer(C.VkCommandBuffer(commandBuffer), &cBeginInfo))
	if result != Success {
		return NewVulkanError(result, "BeginCommandBuffer", "Vulkan begin command buffer failed")
	}
	return nil
}

// EndCommandBuffer ends recording a command buffer
func EndCommandBuffer(commandBuffer CommandBuffer) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}

	result := Result(C.vkEndCommandBuffer(C.VkCommandBuffer(commandBuffer)))
	if result != Success {
		return NewVulkanError(result, "EndCommandBuffer", "Vulkan end command buffer failed")
	}
	return nil
}

// QueueSubmit submits command buffers to a queue
func QueueSubmit(queue Queue, submitInfos []SubmitInfo, fence Fence) error {
	if queue == nil {
		return NewValidationError("queue", "cannot be nil")
	}

	if len(submitInfos) == 0 {
		result := Result(C.vkQueueSubmit(C.VkQueue(queue), 0, nil, C.VkFence(fence)))
		if result != Success {
			return NewVulkanError(result, "QueueSubmit", "Vulkan queue submit failed")
		}
		return nil
	}

	cSubmitInfos := make([]C.VkSubmitInfo, len(submitInfos))

	// Nested arrays referenced from cSubmitInfos must be pinned: cSubmitInfos
	// is Go memory passed to C and may not contain unpinned Go pointers.
	var pinner runtime.Pinner
	defer pinner.Unpin()

	for i, si := range submitInfos {
		// pWaitDstStageMask must provide one entry per wait semaphore; fewer
		// entries would make the driver read out of bounds. Extra entries are
		// harmless (only the first waitSemaphoreCount are passed).
		if len(si.WaitSemaphores) > 0 && len(si.WaitDstStageMask) < len(si.WaitSemaphores) {
			return NewValidationError("submitInfos.WaitDstStageMask", "must have at least one entry per WaitSemaphores entry")
		}

		cSubmitInfos[i].sType = C.VK_STRUCTURE_TYPE_SUBMIT_INFO
		cSubmitInfos[i].pNext = nil

		// Wait semaphores
		if len(si.WaitSemaphores) > 0 {
			waitSems := make([]C.VkSemaphore, len(si.WaitSemaphores))
			for j, sem := range si.WaitSemaphores {
				waitSems[j] = C.VkSemaphore(sem)
			}
			pinner.Pin(&waitSems[0])
			cSubmitInfos[i].waitSemaphoreCount = C.uint32_t(len(waitSems))
			cSubmitInfos[i].pWaitSemaphores = &waitSems[0]
		}

		// Wait stages
		if len(si.WaitDstStageMask) > 0 {
			waitStages := make([]C.VkPipelineStageFlags, len(si.WaitDstStageMask))
			for j, stage := range si.WaitDstStageMask {
				waitStages[j] = C.VkPipelineStageFlags(stage)
			}
			pinner.Pin(&waitStages[0])
			cSubmitInfos[i].pWaitDstStageMask = &waitStages[0]
		}

		// Command buffers
		if len(si.CommandBuffers) > 0 {
			cmdBufs := make([]C.VkCommandBuffer, len(si.CommandBuffers))
			for j, cb := range si.CommandBuffers {
				cmdBufs[j] = C.VkCommandBuffer(cb)
			}
			pinner.Pin(&cmdBufs[0])
			cSubmitInfos[i].commandBufferCount = C.uint32_t(len(cmdBufs))
			cSubmitInfos[i].pCommandBuffers = &cmdBufs[0]
		}

		// Signal semaphores
		if len(si.SignalSemaphores) > 0 {
			signalSems := make([]C.VkSemaphore, len(si.SignalSemaphores))
			for j, sem := range si.SignalSemaphores {
				signalSems[j] = C.VkSemaphore(sem)
			}
			pinner.Pin(&signalSems[0])
			cSubmitInfos[i].signalSemaphoreCount = C.uint32_t(len(signalSems))
			cSubmitInfos[i].pSignalSemaphores = &signalSems[0]
		}
	}

	result := Result(C.vkQueueSubmit(C.VkQueue(queue), C.uint32_t(len(cSubmitInfos)), &cSubmitInfos[0], C.VkFence(fence)))
	if result != Success {
		return NewVulkanError(result, "QueueSubmit", "Vulkan queue submit failed")
	}
	return nil
}

// CreateSemaphore creates a semaphore
func CreateSemaphore(device Device, createInfo *SemaphoreCreateInfo) (Semaphore, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}

	var cCreateInfo C.VkSemaphoreCreateInfo
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_SEMAPHORE_CREATE_INFO
	cCreateInfo.pNext = nil
	cCreateInfo.flags = 0

	var semaphore C.VkSemaphore
	result := Result(C.vkCreateSemaphore(C.VkDevice(device), &cCreateInfo, nil, &semaphore))
	if result != Success {
		return nil, NewVulkanError(result, "CreateSemaphore", "Vulkan semaphore creation failed")
	}

	trackResource("Semaphore", unsafe.Pointer(semaphore))
	return Semaphore(semaphore), nil
}

// DestroySemaphore destroys a semaphore
func DestroySemaphore(device Device, semaphore Semaphore) {
	if device == nil || semaphore == nil {
		return
	}
	untrackResource("Semaphore", unsafe.Pointer(semaphore))
	C.vkDestroySemaphore(C.VkDevice(device), C.VkSemaphore(semaphore), nil)
}

// CreateFence creates a fence
func CreateFence(device Device, createInfo *FenceCreateInfo) (Fence, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}

	var cCreateInfo C.VkFenceCreateInfo
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_FENCE_CREATE_INFO
	cCreateInfo.pNext = nil
	cCreateInfo.flags = C.VkFenceCreateFlags(createInfo.Flags)

	var fence C.VkFence
	result := Result(C.vkCreateFence(C.VkDevice(device), &cCreateInfo, nil, &fence))
	if result != Success {
		return nil, NewVulkanError(result, "CreateFence", "Vulkan fence creation failed")
	}

	trackResource("Fence", unsafe.Pointer(fence))
	return Fence(fence), nil
}

// DestroyFence destroys a fence
func DestroyFence(device Device, fence Fence) {
	if device == nil || fence == nil {
		return
	}
	untrackResource("Fence", unsafe.Pointer(fence))
	C.vkDestroyFence(C.VkDevice(device), C.VkFence(fence), nil)
}

// WaitForFences waits for fences to be signaled.
//
// The returned Result is Success when the fences were signaled, or Timeout
// when the timeout elapsed first — both with a nil error, since VK_TIMEOUT
// is a Vulkan success code (polling with timeout=0 is the standard
// non-blocking idiom). The error is non-nil only for real failures such as
// device loss.
func WaitForFences(device Device, fences []Fence, waitAll bool, timeout uint64) (Result, error) {
	if device == nil {
		return 0, NewValidationError("device", "cannot be nil")
	}
	if len(fences) == 0 {
		return Success, nil
	}

	cFences := make([]C.VkFence, len(fences))
	for i, fence := range fences {
		cFences[i] = C.VkFence(fence)
	}

	var cWaitAll C.VkBool32
	if waitAll {
		cWaitAll = C.VK_TRUE
	} else {
		cWaitAll = C.VK_FALSE
	}

	result := Result(C.vkWaitForFences(C.VkDevice(device), C.uint32_t(len(cFences)), &cFences[0], cWaitAll, C.uint64_t(timeout)))
	if result != Success && result != Timeout {
		return result, NewVulkanError(result, "WaitForFences", "Vulkan wait for fences failed")
	}
	return result, nil
}

// ResetFences resets fences
func ResetFences(device Device, fences []Fence) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if len(fences) == 0 {
		return nil
	}

	cFences := make([]C.VkFence, len(fences))
	for i, fence := range fences {
		cFences[i] = C.VkFence(fence)
	}

	result := Result(C.vkResetFences(C.VkDevice(device), C.uint32_t(len(cFences)), &cFences[0]))
	if result != Success {
		return NewVulkanError(result, "ResetFences", "Vulkan reset fences failed")
	}
	return nil
}

// GetFenceStatus gets fence status. The result is Success for a signaled and
// NotReady for an unsignaled fence, both with a nil error; anything else, such
// as a lost device, is reported as an error.
func GetFenceStatus(device Device, fence Fence) (Result, error) {
	if device == nil {
		return 0, NewValidationError("device", "cannot be nil")
	}
	if fence == nil {
		return 0, NewValidationError("fence", "cannot be nil")
	}
	result := Result(C.vkGetFenceStatus(C.VkDevice(device), C.VkFence(fence)))
	if result != Success && result != NotReady {
		return result, NewVulkanError(result, "GetFenceStatus", "failed to get fence status")
	}
	return result, nil
}

// ============================================================================
// Command Pool Management
// ============================================================================

// CommandPoolResetFlags represents command pool reset flags
type CommandPoolResetFlags uint32

const (
	CommandPoolResetReleaseResourcesBit CommandPoolResetFlags = C.VK_COMMAND_POOL_RESET_RELEASE_RESOURCES_BIT
)

// ResetCommandPool resets a command pool
func ResetCommandPool(device Device, commandPool CommandPool, flags CommandPoolResetFlags) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if commandPool == nil {
		return NewValidationError("commandPool", "cannot be nil")
	}

	result := Result(C.vkResetCommandPool(C.VkDevice(device), C.VkCommandPool(commandPool), C.VkCommandPoolResetFlags(flags)))
	if result != Success {
		return NewVulkanError(result, "ResetCommandPool", "Vulkan command pool reset failed")
	}
	return nil
}

// TrimCommandPool trims a command pool (Vulkan 1.1+)
// This allows the implementation to reclaim unused memory from the command pool
func TrimCommandPool(device Device, commandPool CommandPool) {
	if device == nil || commandPool == nil {
		return
	}
	C.vkTrimCommandPool(C.VkDevice(device), C.VkCommandPool(commandPool), 0)
}

// ============================================================================
// Multi-threaded Command Buffer Recording Helpers
// ============================================================================

// ThreadLocalCommandPool represents a command pool for thread-local use.
//
// CommandBuffers lists the buffers handed out since the last Reset. Reset
// recycles them, so they must not be used afterwards, and a buffer that is
// freed individually must also be removed from the list.
type ThreadLocalCommandPool struct {
	Device         Device
	CommandPool    CommandPool
	CommandBuffers []CommandBuffer

	levels map[CommandBuffer]CommandBufferLevel   // level of every buffer allocated by the pool
	free   map[CommandBufferLevel][]CommandBuffer // recycled buffers ready for reuse
}

// createCommandPoolFunc is a variable allowing tests to mock CreateCommandPool
var createCommandPoolFunc = CreateCommandPool

// CreateThreadLocalCommandPool creates a command pool optimized for thread-local use.
// Uses TRANSIENT and RESET_COMMAND_BUFFER flags for efficient per-frame recording.
func CreateThreadLocalCommandPool(device Device, queueFamilyIndex uint32) (*ThreadLocalCommandPool, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}

	commandPool, err := createCommandPoolFunc(device, &CommandPoolCreateInfo{
		Flags:            CommandPoolCreateTransientBit | CommandPoolCreateResetCommandBufferBit,
		QueueFamilyIndex: queueFamilyIndex,
	})
	if err != nil {
		return nil, err
	}

	return &ThreadLocalCommandPool{
		Device:         device,
		CommandPool:    commandPool,
		CommandBuffers: make([]CommandBuffer, 0),
	}, nil
}

// AllocatePrimaryCommandBuffer allocates a primary command buffer from the pool
func (pool *ThreadLocalCommandPool) AllocatePrimaryCommandBuffer() (CommandBuffer, error) {
	return pool.allocate(CommandBufferLevelPrimary)
}

// AllocateSecondaryCommandBuffer allocates a secondary command buffer from the pool
func (pool *ThreadLocalCommandPool) AllocateSecondaryCommandBuffer() (CommandBuffer, error) {
	return pool.allocate(CommandBufferLevelSecondary)
}

// allocate returns a recycled command buffer of the given level, or allocates
// a new one if there is none.
func (pool *ThreadLocalCommandPool) allocate(level CommandBufferLevel) (CommandBuffer, error) {
	if pool == nil {
		return nil, NewValidationError("pool", "cannot be nil")
	}

	if free := pool.free[level]; len(free) > 0 {
		commandBuffer := free[len(free)-1]
		pool.free[level] = free[:len(free)-1]
		pool.CommandBuffers = append(pool.CommandBuffers, commandBuffer)
		return commandBuffer, nil
	}

	commandBuffers, err := AllocateCommandBuffers(pool.Device, &CommandBufferAllocateInfo{
		CommandPool:        pool.CommandPool,
		Level:              level,
		CommandBufferCount: 1,
	})
	if err != nil {
		return nil, err
	}

	if pool.levels == nil {
		pool.levels = make(map[CommandBuffer]CommandBufferLevel)
	}
	pool.levels[commandBuffers[0]] = level
	pool.CommandBuffers = append(pool.CommandBuffers, commandBuffers[0])
	return commandBuffers[0], nil
}

// Reset resets the command pool and recycles the command buffers it has handed
// out: later allocations reuse them instead of growing the pool.
func (pool *ThreadLocalCommandPool) Reset() error {
	if pool == nil {
		return NewValidationError("pool", "cannot be nil")
	}

	err := ResetCommandPool(pool.Device, pool.CommandPool, 0)
	if err != nil {
		return err
	}

	pool.recycle()
	return nil
}

// recycle moves the tracked command buffers to the free lists.
func (pool *ThreadLocalCommandPool) recycle() {
	if pool.free == nil {
		pool.free = make(map[CommandBufferLevel][]CommandBuffer)
	}
	for _, commandBuffer := range pool.CommandBuffers {
		// Buffers that were not allocated by this pool have no known level.
		if level, ok := pool.levels[commandBuffer]; ok {
			pool.free[level] = append(pool.free[level], commandBuffer)
		}
	}
	pool.CommandBuffers = make([]CommandBuffer, 0)
}

// Destroy destroys the thread-local command pool
func (pool *ThreadLocalCommandPool) Destroy() {
	if pool != nil && pool.Device != nil && pool.CommandPool != nil {
		DestroyCommandPool(pool.Device, pool.CommandPool)
		pool.CommandPool = nil
		pool.CommandBuffers = nil
		pool.levels = nil
		pool.free = nil
	}
}
