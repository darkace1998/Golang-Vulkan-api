package vulkan

/*
#include <vulkan/vulkan.h>

static PFN_vkCmdDrawMeshTasksEXT load_vkCmdDrawMeshTasksEXT(VkDevice device) {
    return (PFN_vkCmdDrawMeshTasksEXT)vkGetDeviceProcAddr(device, "vkCmdDrawMeshTasksEXT");
}

static PFN_vkCmdDrawMeshTasksIndirectEXT load_vkCmdDrawMeshTasksIndirectEXT(VkDevice device) {
    return (PFN_vkCmdDrawMeshTasksIndirectEXT)vkGetDeviceProcAddr(device, "vkCmdDrawMeshTasksIndirectEXT");
}

static PFN_vkCmdDrawMeshTasksIndirectCountEXT load_vkCmdDrawMeshTasksIndirectCountEXT(VkDevice device) {
    return (PFN_vkCmdDrawMeshTasksIndirectCountEXT)vkGetDeviceProcAddr(device, "vkCmdDrawMeshTasksIndirectCountEXT");
}

static void call_vkCmdDrawMeshTasksEXT(PFN_vkCmdDrawMeshTasksEXT pfn, VkCommandBuffer commandBuffer, uint32_t groupCountX, uint32_t groupCountY, uint32_t groupCountZ) {
    pfn(commandBuffer, groupCountX, groupCountY, groupCountZ);
}

static void call_vkCmdDrawMeshTasksIndirectEXT(PFN_vkCmdDrawMeshTasksIndirectEXT pfn, VkCommandBuffer commandBuffer, VkBuffer buffer, VkDeviceSize offset, uint32_t drawCount, uint32_t stride) {
    pfn(commandBuffer, buffer, offset, drawCount, stride);
}

static void call_vkCmdDrawMeshTasksIndirectCountEXT(PFN_vkCmdDrawMeshTasksIndirectCountEXT pfn, VkCommandBuffer commandBuffer, VkBuffer buffer, VkDeviceSize offset, VkBuffer countBuffer, VkDeviceSize countBufferOffset, uint32_t maxDrawCount, uint32_t stride) {
    pfn(commandBuffer, buffer, offset, countBuffer, countBufferOffset, maxDrawCount, stride);
}
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

// ClearColorValue represents a clear color value
type ClearColorValue struct {
	Float32 [4]float32
	Int32   [4]int32
	Uint32  [4]uint32
}

// ClearDepthStencilValue represents a clear depth/stencil value
type ClearDepthStencilValue struct {
	Depth   float32
	Stencil uint32
}

// ClearValue defines the ClearValue type
// ClearValue represents a clear value union
// Set IsDepthStencil to true when clearing depth/stencil attachments
type ClearValue struct {
	Color          ClearColorValue
	DepthStencil   ClearDepthStencilValue
	IsDepthStencil bool // Flag to indicate this is a depth/stencil clear value
}

// clearColorBits selects which member of the ClearColorValue union to use.
// VkClearColorValue is a 16-byte union; whichever member is non-zero wins
// (Float32 takes priority if several are set). An all-zero value has the
// same bit pattern in every member, so the choice is then irrelevant.
func clearColorBits(cv *ClearColorValue) [4]uint32 {
	switch {
	case cv.Float32 != [4]float32{}:
		return *(*[4]uint32)(unsafe.Pointer(&cv.Float32))
	case cv.Uint32 != [4]uint32{}:
		return cv.Uint32
	default:
		return *(*[4]uint32)(unsafe.Pointer(&cv.Int32))
	}
}

// setCClearValue writes a Go ClearValue into a C VkClearValue union.
func setCClearValue(dst *C.VkClearValue, cv *ClearValue) {
	if cv.IsDepthStencil {
		cDepthStencil := (*C.VkClearDepthStencilValue)(unsafe.Pointer(dst))
		cDepthStencil.depth = C.float(cv.DepthStencil.Depth)
		cDepthStencil.stencil = C.uint32_t(cv.DepthStencil.Stencil)
	} else {
		*(*[4]uint32)(unsafe.Pointer(dst)) = clearColorBits(&cv.Color)
	}
}

// RenderPassBeginInfo contains render pass begin information
type RenderPassBeginInfo struct {
	RenderPass  RenderPass
	Framebuffer Framebuffer
	RenderArea  Rect2D
	ClearValues []ClearValue
}

// Rect2D represents a 2D rectangle
type Rect2D struct {
	Offset Offset2D
	Extent Extent2D
}

// Offset2D represents a 2D offset
type Offset2D struct {
	X int32
	Y int32
}

// Extent2D represents a 2D extent
type Extent2D struct {
	Width  uint32
	Height uint32
}

// DrawMeshTasksIndirectCommandEXT contains parameters for indirect mesh tasks draw
type DrawMeshTasksIndirectCommandEXT struct {
	GroupCountX uint32
	GroupCountY uint32
	GroupCountZ uint32
}

// Viewport represents a viewport
type Viewport struct {
	X        float32
	Y        float32
	Width    float32
	Height   float32
	MinDepth float32
	MaxDepth float32
}

// SubpassContents represents subpass contents
type SubpassContents int32

const (
	SubpassContentsInline                  SubpassContents = C.VK_SUBPASS_CONTENTS_INLINE
	SubpassContentsSecondaryCommandBuffers SubpassContents = C.VK_SUBPASS_CONTENTS_SECONDARY_COMMAND_BUFFERS
)

// CmdBeginRenderPass begins a render pass
func CmdBeginRenderPass(commandBuffer CommandBuffer, beginInfo *RenderPassBeginInfo, contents SubpassContents) {
	if commandBuffer == nil || beginInfo == nil {
		return
	}
	var cBeginInfo C.VkRenderPassBeginInfo
	cBeginInfo.sType = C.VK_STRUCTURE_TYPE_RENDER_PASS_BEGIN_INFO
	cBeginInfo.pNext = nil
	cBeginInfo.renderPass = C.VkRenderPass(beginInfo.RenderPass)
	cBeginInfo.framebuffer = C.VkFramebuffer(beginInfo.Framebuffer)
	cBeginInfo.renderArea.offset.x = C.int32_t(beginInfo.RenderArea.Offset.X)
	cBeginInfo.renderArea.offset.y = C.int32_t(beginInfo.RenderArea.Offset.Y)
	cBeginInfo.renderArea.extent.width = C.uint32_t(beginInfo.RenderArea.Extent.Width)
	cBeginInfo.renderArea.extent.height = C.uint32_t(beginInfo.RenderArea.Extent.Height)

	// Handle clear values. The array is pinned because its address is stored
	// inside cBeginInfo, which is Go memory passed to C (cgo pointer rules).
	var pinner runtime.Pinner
	defer pinner.Unpin()
	var cClearValues []C.VkClearValue
	if len(beginInfo.ClearValues) > 0 {
		cClearValues = make([]C.VkClearValue, len(beginInfo.ClearValues))
		for i := range beginInfo.ClearValues {
			setCClearValue(&cClearValues[i], &beginInfo.ClearValues[i])
		}
		pinner.Pin(&cClearValues[0])
		cBeginInfo.clearValueCount = C.uint32_t(len(cClearValues))
		cBeginInfo.pClearValues = &cClearValues[0]
	} else {
		cBeginInfo.clearValueCount = 0
		cBeginInfo.pClearValues = nil
	}

	C.vkCmdBeginRenderPass(C.VkCommandBuffer(commandBuffer), &cBeginInfo, C.VkSubpassContents(contents))
}

// CmdEndRenderPass ends a render pass
func CmdEndRenderPass(commandBuffer CommandBuffer) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdEndRenderPass(C.VkCommandBuffer(commandBuffer))
}

// CmdNextSubpass advances to the next subpass in a render pass
func CmdNextSubpass(commandBuffer CommandBuffer, contents SubpassContents) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdNextSubpass(C.VkCommandBuffer(commandBuffer), C.VkSubpassContents(contents))
}

// CmdExecuteCommands executes secondary command buffers from a primary command buffer
func CmdExecuteCommands(commandBuffer CommandBuffer, commandBuffers []CommandBuffer) {
	if commandBuffer == nil {
		return
	}
	if len(commandBuffers) == 0 {
		return
	}

	cCommandBuffers := make([]C.VkCommandBuffer, len(commandBuffers))
	for i, cb := range commandBuffers {
		cCommandBuffers[i] = C.VkCommandBuffer(cb)
	}

	C.vkCmdExecuteCommands(C.VkCommandBuffer(commandBuffer), C.uint32_t(len(cCommandBuffers)), &cCommandBuffers[0])
}

// CmdBindPipeline binds a pipeline
func CmdBindPipeline(commandBuffer CommandBuffer, pipelineBindPoint PipelineBindPoint, pipeline Pipeline) {
	if commandBuffer == nil || pipeline == nil {
		return
	}
	C.vkCmdBindPipeline(C.VkCommandBuffer(commandBuffer), C.VkPipelineBindPoint(pipelineBindPoint), C.VkPipeline(pipeline))
}

// CmdSetViewport sets the viewport
func CmdSetViewport(commandBuffer CommandBuffer, firstViewport uint32, viewports []Viewport) {
	if commandBuffer == nil {
		return
	}
	if len(viewports) == 0 {
		return
	}

	cViewports := make([]C.VkViewport, len(viewports))
	for i, vp := range viewports {
		cViewports[i].x = C.float(vp.X)
		cViewports[i].y = C.float(vp.Y)
		cViewports[i].width = C.float(vp.Width)
		cViewports[i].height = C.float(vp.Height)
		cViewports[i].minDepth = C.float(vp.MinDepth)
		cViewports[i].maxDepth = C.float(vp.MaxDepth)
	}

	C.vkCmdSetViewport(C.VkCommandBuffer(commandBuffer), C.uint32_t(firstViewport), C.uint32_t(len(cViewports)), &cViewports[0])
}

// CmdSetScissor sets the scissor rectangles
func CmdSetScissor(commandBuffer CommandBuffer, firstScissor uint32, scissors []Rect2D) {
	if commandBuffer == nil {
		return
	}
	if len(scissors) == 0 {
		return
	}

	cScissors := make([]C.VkRect2D, len(scissors))
	for i, scissor := range scissors {
		cScissors[i].offset.x = C.int32_t(scissor.Offset.X)
		cScissors[i].offset.y = C.int32_t(scissor.Offset.Y)
		cScissors[i].extent.width = C.uint32_t(scissor.Extent.Width)
		cScissors[i].extent.height = C.uint32_t(scissor.Extent.Height)
	}

	C.vkCmdSetScissor(C.VkCommandBuffer(commandBuffer), C.uint32_t(firstScissor), C.uint32_t(len(cScissors)), &cScissors[0])
}

// CmdBindVertexBuffers binds vertex buffers
func CmdBindVertexBuffers(commandBuffer CommandBuffer, firstBinding uint32, buffers []Buffer, offsets []DeviceSize) {
	// Input validation
	if commandBuffer == nil {
		return // Invalid command buffer
	}
	if len(buffers) == 0 {
		return // No buffers to bind
	}
	if len(buffers) != len(offsets) {
		return // Mismatched array lengths
	}

	// Check for valid buffer handles
	for _, buffer := range buffers {
		if buffer == nil {
			return // Invalid buffer handle
		}
	}

	cBuffers := make([]C.VkBuffer, len(buffers))
	cOffsets := make([]C.VkDeviceSize, len(offsets))

	for i, buffer := range buffers {
		cBuffers[i] = C.VkBuffer(buffer)
		cOffsets[i] = C.VkDeviceSize(offsets[i])
	}

	C.vkCmdBindVertexBuffers(C.VkCommandBuffer(commandBuffer), C.uint32_t(firstBinding), C.uint32_t(len(cBuffers)), &cBuffers[0], &cOffsets[0])
}

// CmdBindIndexBuffer binds an index buffer
func CmdBindIndexBuffer(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, indexType IndexType) {
	// Input validation
	if commandBuffer == nil {
		return // Invalid command buffer
	}
	if buffer == nil {
		return // Invalid buffer handle
	}

	// Validate index type
	if indexType != IndexTypeUint16 && indexType != IndexTypeUint32 {
		return // Invalid index type
	}

	C.vkCmdBindIndexBuffer(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.VkIndexType(indexType))
}

// IndexType represents index buffer types
type IndexType int32

const (
	IndexTypeUint16 IndexType = C.VK_INDEX_TYPE_UINT16
	IndexTypeUint32 IndexType = C.VK_INDEX_TYPE_UINT32

	// IndexTypeNoneKHR marks acceleration structure geometry without indices.
	IndexTypeNoneKHR IndexType = C.VK_INDEX_TYPE_NONE_KHR
)

// CmdDraw records a draw command
func CmdDraw(commandBuffer CommandBuffer, vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdDraw(C.VkCommandBuffer(commandBuffer), C.uint32_t(vertexCount), C.uint32_t(instanceCount), C.uint32_t(firstVertex), C.uint32_t(firstInstance))
}

// CmdDrawIndexed records an indexed draw command
func CmdDrawIndexed(commandBuffer CommandBuffer, indexCount, instanceCount, firstIndex uint32, vertexOffset int32, firstInstance uint32) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdDrawIndexed(C.VkCommandBuffer(commandBuffer), C.uint32_t(indexCount), C.uint32_t(instanceCount), C.uint32_t(firstIndex), C.int32_t(vertexOffset), C.uint32_t(firstInstance))
}

// CmdDrawIndirect executes the operation
// CmdDrawIndirect records an indirect draw command
// The draw parameters are read from a buffer at the specified offset
// stride specifies the byte stride between successive draw parameter structures
func CmdDrawIndirect(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, drawCount, stride uint32) {
	if commandBuffer == nil || buffer == nil {
		return
	}
	C.vkCmdDrawIndirect(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.uint32_t(drawCount), C.uint32_t(stride))
}

// CmdDrawIndexedIndirect executes the operation
// CmdDrawIndexedIndirect records an indexed indirect draw command
// The draw parameters are read from a buffer at the specified offset
// stride specifies the byte stride between successive draw parameter structures
func CmdDrawIndexedIndirect(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, drawCount, stride uint32) {
	if commandBuffer == nil || buffer == nil {
		return
	}
	C.vkCmdDrawIndexedIndirect(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.uint32_t(drawCount), C.uint32_t(stride))
}

// CmdDrawIndirectCount executes the operation
// CmdDrawIndirectCount records an indirect draw command with draw count from a buffer (Vulkan 1.2+)
// The draw count is read from countBuffer at countBufferOffset
// maxDrawCount specifies the maximum number of draws that will be executed
func CmdDrawIndirectCount(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, countBuffer Buffer, countBufferOffset DeviceSize, maxDrawCount, stride uint32) {
	if commandBuffer == nil || buffer == nil || countBuffer == nil {
		return
	}
	C.vkCmdDrawIndirectCount(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.VkBuffer(countBuffer), C.VkDeviceSize(countBufferOffset), C.uint32_t(maxDrawCount), C.uint32_t(stride))
}

// CmdDrawIndexedIndirectCount executes the operation
// CmdDrawIndexedIndirectCount records an indexed indirect draw command with draw count from a buffer (Vulkan 1.2+)
// The draw count is read from countBuffer at countBufferOffset
// maxDrawCount specifies the maximum number of draws that will be executed
func CmdDrawIndexedIndirectCount(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, countBuffer Buffer, countBufferOffset DeviceSize, maxDrawCount, stride uint32) {
	if commandBuffer == nil || buffer == nil || countBuffer == nil {
		return
	}
	C.vkCmdDrawIndexedIndirectCount(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.VkBuffer(countBuffer), C.VkDeviceSize(countBufferOffset), C.uint32_t(maxDrawCount), C.uint32_t(stride))
}

// CmdCopyBuffer copies data between buffers
func CmdCopyBuffer(commandBuffer CommandBuffer, srcBuffer, dstBuffer Buffer, regions []BufferCopy) {
	// Input validation
	if commandBuffer == nil {
		return // Invalid command buffer
	}
	if srcBuffer == nil || dstBuffer == nil {
		return // Invalid buffer handles
	}
	if len(regions) == 0 {
		return // No regions to copy
	}

	// Validate copy regions
	for _, region := range regions {
		if region.Size == 0 {
			return // Invalid copy size
		}
		// Check for potential overflow
		const maxDeviceSize = DeviceSize(^uint64(0) >> 1) // Max safe size
		if region.SrcOffset > maxDeviceSize || region.DstOffset > maxDeviceSize || region.Size > maxDeviceSize {
			return // Potential overflow
		}
	}

	cRegions := make([]C.VkBufferCopy, len(regions))
	for i, region := range regions {
		cRegions[i].srcOffset = C.VkDeviceSize(region.SrcOffset)
		cRegions[i].dstOffset = C.VkDeviceSize(region.DstOffset)
		cRegions[i].size = C.VkDeviceSize(region.Size)
	}

	C.vkCmdCopyBuffer(C.VkCommandBuffer(commandBuffer), C.VkBuffer(srcBuffer), C.VkBuffer(dstBuffer), C.uint32_t(len(cRegions)), &cRegions[0])
}

// BufferCopy describes a buffer copy region
type BufferCopy struct {
	SrcOffset DeviceSize
	DstOffset DeviceSize
	Size      DeviceSize
}

// CmdPipelineBarrier inserts a pipeline barrier
func CmdPipelineBarrier(commandBuffer CommandBuffer, srcStageMask, dstStageMask PipelineStageFlags, dependencyFlags uint32) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdPipelineBarrier(C.VkCommandBuffer(commandBuffer), C.VkPipelineStageFlags(srcStageMask), C.VkPipelineStageFlags(dstStageMask), C.VkDependencyFlags(dependencyFlags), 0, nil, 0, nil, 0, nil)
}

// Compute dispatch commands

// CmdDispatch dispatches compute work
func CmdDispatch(commandBuffer CommandBuffer, groupCountX, groupCountY, groupCountZ uint32) {
	if commandBuffer == nil {
		return
	}
	C.vkCmdDispatch(C.VkCommandBuffer(commandBuffer), C.uint32_t(groupCountX), C.uint32_t(groupCountY), C.uint32_t(groupCountZ))
}

// CmdDispatchIndirect dispatches compute work with parameters from a buffer
func CmdDispatchIndirect(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize) {
	if commandBuffer == nil || buffer == nil {
		return
	}
	C.vkCmdDispatchIndirect(C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset))
}

// CmdBindDescriptorSets binds descriptor sets to a command buffer
func CmdBindDescriptorSets(commandBuffer CommandBuffer, pipelineBindPoint PipelineBindPoint, layout PipelineLayout, firstSet uint32, descriptorSets []DescriptorSet, dynamicOffsets []uint32) {
	if commandBuffer == nil || layout == nil {
		return
	}
	if len(descriptorSets) == 0 {
		return
	}

	cDescriptorSets := make([]C.VkDescriptorSet, len(descriptorSets))
	for i, set := range descriptorSets {
		cDescriptorSets[i] = C.VkDescriptorSet(set)
	}

	var cDynamicOffsets []C.uint32_t
	if len(dynamicOffsets) > 0 {
		cDynamicOffsets = make([]C.uint32_t, len(dynamicOffsets))
		for i, offset := range dynamicOffsets {
			cDynamicOffsets[i] = C.uint32_t(offset)
		}
	}

	var pDynamicOffsets *C.uint32_t = nil
	if len(cDynamicOffsets) > 0 {
		pDynamicOffsets = &cDynamicOffsets[0]
	}

	C.vkCmdBindDescriptorSets(
		C.VkCommandBuffer(commandBuffer),
		C.VkPipelineBindPoint(pipelineBindPoint),
		C.VkPipelineLayout(layout),
		C.uint32_t(firstSet),
		C.uint32_t(len(cDescriptorSets)),
		&cDescriptorSets[0],
		C.uint32_t(len(cDynamicOffsets)),
		pDynamicOffsets,
	)
}

// CmdPushConstants executes the operation
// CmdPushConstants updates push constant values
// stageFlags specifies the shader stages that will use the push constants
// offset is the start offset of the push constant range to update (must be a multiple of 4)
// data is the actual data to upload (size must be a multiple of 4)
func CmdPushConstants(commandBuffer CommandBuffer, layout PipelineLayout, stageFlags ShaderStageFlags, offset uint32, data []byte) {
	// Input validation
	if commandBuffer == nil {
		return // Invalid command buffer
	}
	if layout == nil {
		return // Invalid pipeline layout
	}
	if len(data) == 0 {
		return // No data to push
	}

	// Vulkan requires offset and size to be multiples of 4
	if offset%4 != 0 {
		return // Offset must be a multiple of 4
	}
	if len(data)%4 != 0 {
		return // Size must be a multiple of 4
	}

	C.vkCmdPushConstants(
		C.VkCommandBuffer(commandBuffer),
		C.VkPipelineLayout(layout),
		C.VkShaderStageFlags(stageFlags),
		C.uint32_t(offset),
		C.uint32_t(len(data)),
		unsafe.Pointer(&data[0]),
	)
}

// CmdPushConstantsTyped executes the operation
// CmdPushConstantsTyped CmdPushConstantsTyped is a generic helper for pushing typed data as push constants
// This is a convenience wrapper around CmdPushConstants for common use cases
func CmdPushConstantsTyped[T any](commandBuffer CommandBuffer, layout PipelineLayout, stageFlags ShaderStageFlags, offset uint32, value *T) {
	if value == nil {
		return
	}
	size := unsafe.Sizeof(*value)
	data := unsafe.Slice((*byte)(unsafe.Pointer(value)), size)
	CmdPushConstants(commandBuffer, layout, stageFlags, offset, data)
}

// MeshShaderFunctions holds the device-level VK_EXT_mesh_shader function
// pointers for one specific VkDevice. Device-level function pointers are only
// valid for the device they were queried from, so applications using multiple
// devices must use one MeshShaderFunctions per device.
type MeshShaderFunctions struct {
	device                     Device
	drawMeshTasks              C.PFN_vkCmdDrawMeshTasksEXT
	drawMeshTasksIndirect      C.PFN_vkCmdDrawMeshTasksIndirectEXT
	drawMeshTasksIndirectCount C.PFN_vkCmdDrawMeshTasksIndirectCountEXT
}

var (
	meshShaderFuncsMu      sync.RWMutex
	meshShaderFuncsByDev   = make(map[Device]*MeshShaderFunctions)
	meshShaderFuncsDefault *MeshShaderFunctions
)

// LoadMeshShaderFunctions resolves the device-level mesh shader functions for
// the given device and returns them. The result is cached per device; loading
// is idempotent and thread-safe.
//
// The first successfully loaded device also becomes the dispatch target for
// the package-level CmdDrawMeshTasks* convenience functions. Applications
// with more than one device must call methods on the returned
// MeshShaderFunctions instead of the package-level functions.
//
// Returns an error if the device is nil or the extension is unavailable.
func LoadMeshShaderFunctions(device Device) (*MeshShaderFunctions, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}

	meshShaderFuncsMu.RLock()
	f := meshShaderFuncsByDev[device]
	meshShaderFuncsMu.RUnlock()
	if f != nil {
		return f, nil
	}

	f = &MeshShaderFunctions{
		device:                     device,
		drawMeshTasks:              C.load_vkCmdDrawMeshTasksEXT(C.VkDevice(device)),
		drawMeshTasksIndirect:      C.load_vkCmdDrawMeshTasksIndirectEXT(C.VkDevice(device)),
		drawMeshTasksIndirectCount: C.load_vkCmdDrawMeshTasksIndirectCountEXT(C.VkDevice(device)),
	}
	if f.drawMeshTasks == nil {
		return nil, NewVulkanError(ErrorExtensionNotPresent, "LoadMeshShaderFunctions", "vkCmdDrawMeshTasksEXT not available (is VK_EXT_mesh_shader enabled?)")
	}

	meshShaderFuncsMu.Lock()
	if existing := meshShaderFuncsByDev[device]; existing != nil {
		f = existing
	} else {
		meshShaderFuncsByDev[device] = f
		if meshShaderFuncsDefault == nil {
			meshShaderFuncsDefault = f
		}
	}
	meshShaderFuncsMu.Unlock()
	return f, nil
}

// unloadMeshShaderFunctions drops cached function pointers for a destroyed
// device.
func unloadMeshShaderFunctions(device Device) {
	meshShaderFuncsMu.Lock()
	defer meshShaderFuncsMu.Unlock()
	delete(meshShaderFuncsByDev, device)
	if meshShaderFuncsDefault != nil && meshShaderFuncsDefault.device == device {
		meshShaderFuncsDefault = nil
		for _, f := range meshShaderFuncsByDev {
			meshShaderFuncsDefault = f
			break
		}
	}
}

// CmdDrawMeshTasksEXT draws mesh tasks.
func (f *MeshShaderFunctions) CmdDrawMeshTasksEXT(commandBuffer CommandBuffer, groupCountX, groupCountY, groupCountZ uint32) {
	if f == nil || f.drawMeshTasks == nil || commandBuffer == nil {
		return
	}
	C.call_vkCmdDrawMeshTasksEXT(f.drawMeshTasks, C.VkCommandBuffer(commandBuffer), C.uint32_t(groupCountX), C.uint32_t(groupCountY), C.uint32_t(groupCountZ))
}

// CmdDrawMeshTasksIndirectEXT draws mesh tasks with indirect parameters.
func (f *MeshShaderFunctions) CmdDrawMeshTasksIndirectEXT(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, drawCount, stride uint32) {
	if f == nil || f.drawMeshTasksIndirect == nil || commandBuffer == nil || buffer == nil {
		return
	}
	C.call_vkCmdDrawMeshTasksIndirectEXT(f.drawMeshTasksIndirect, C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.uint32_t(drawCount), C.uint32_t(stride))
}

// CmdDrawMeshTasksIndirectCountEXT draws mesh tasks with indirect parameters and indirect count.
func (f *MeshShaderFunctions) CmdDrawMeshTasksIndirectCountEXT(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, countBuffer Buffer, countBufferOffset DeviceSize, maxDrawCount, stride uint32) {
	if f == nil || f.drawMeshTasksIndirectCount == nil || commandBuffer == nil || buffer == nil || countBuffer == nil {
		return
	}
	C.call_vkCmdDrawMeshTasksIndirectCountEXT(f.drawMeshTasksIndirectCount, C.VkCommandBuffer(commandBuffer), C.VkBuffer(buffer), C.VkDeviceSize(offset), C.VkBuffer(countBuffer), C.VkDeviceSize(countBufferOffset), C.uint32_t(maxDrawCount), C.uint32_t(stride))
}

// defaultMeshShaderFunctions returns the functions for the first loaded
// device, used by the package-level convenience wrappers.
func defaultMeshShaderFunctions() *MeshShaderFunctions {
	meshShaderFuncsMu.RLock()
	defer meshShaderFuncsMu.RUnlock()
	return meshShaderFuncsDefault
}

// CmdDrawMeshTasksEXT draws mesh tasks using the functions of the first
// device passed to LoadMeshShaderFunctions. Single-device convenience;
// multi-device applications must use MeshShaderFunctions methods.
func CmdDrawMeshTasksEXT(commandBuffer CommandBuffer, groupCountX, groupCountY, groupCountZ uint32) {
	defaultMeshShaderFunctions().CmdDrawMeshTasksEXT(commandBuffer, groupCountX, groupCountY, groupCountZ)
}

// CmdDrawMeshTasksIndirectEXT draws mesh tasks with indirect parameters using
// the functions of the first device passed to LoadMeshShaderFunctions.
// Single-device convenience; multi-device applications must use
// MeshShaderFunctions methods.
func CmdDrawMeshTasksIndirectEXT(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, drawCount, stride uint32) {
	defaultMeshShaderFunctions().CmdDrawMeshTasksIndirectEXT(commandBuffer, buffer, offset, drawCount, stride)
}

// CmdDrawMeshTasksIndirectCountEXT draws mesh tasks with indirect parameters
// and indirect count using the functions of the first device passed to
// LoadMeshShaderFunctions. Single-device convenience; multi-device
// applications must use MeshShaderFunctions methods.
func CmdDrawMeshTasksIndirectCountEXT(commandBuffer CommandBuffer, buffer Buffer, offset DeviceSize, countBuffer Buffer, countBufferOffset DeviceSize, maxDrawCount, stride uint32) {
	defaultMeshShaderFunctions().CmdDrawMeshTasksIndirectCountEXT(commandBuffer, buffer, offset, countBuffer, countBufferOffset, maxDrawCount, stride)
}
