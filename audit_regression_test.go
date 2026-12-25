package vulkan

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func isValidationError(err error) bool {
	var validationErr *ValidationError
	return errors.As(err, &validationErr)
}

func TestErrorHelpersUnwrap(t *testing.T) {
	wrapped := fmt.Errorf("frame 3: %w", NewVulkanError(ErrorOutOfDateKHR, "AcquireNextImage", "x"))
	if !IsVulkanError(wrapped) {
		t.Error("IsVulkanError must see through wrapping")
	}
	if !IsErrorOutOfDate(wrapped) || IsErrorSurfaceLost(wrapped) || IsErrorDeviceLost(wrapped) {
		t.Error("wrapped ErrorOutOfDateKHR misclassified")
	}
	if IsErrorOutOfDate(nil) || IsVulkanError(nil) {
		t.Error("nil is not an error")
	}
}

func TestEnumerateVkRetriesWhenIncomplete(t *testing.T) {
	// The number of items grows between the first pair of calls.
	available := []uint32{2, 3, 3, 3}
	call := 0
	items, err := enumerateVk("op", "items", func(v *int) { *v = -1 }, func(count *uint32, items *int) Result {
		n := available[call]
		call++
		if items == nil {
			*count = n
			return Success
		}
		if *items != -1 {
			t.Error("prepare was not applied")
		}
		if *count < n {
			return Incomplete
		}
		*count = n
		return Success
	})
	if err != nil || len(items) != 3 {
		t.Errorf("got %v, %v; want 3 items", items, err)
	}
	if call != 4 {
		t.Errorf("made %d calls, want 4", call)
	}
}

func TestEnumerateVkGivesUp(t *testing.T) {
	_, err := enumerateVk("op", "items", nil, func(count *uint32, items *int) Result {
		*count = 1
		if items == nil {
			return Success
		}
		return Incomplete
	})
	if !errors.Is(err, Incomplete) {
		t.Errorf("err = %v, want Incomplete", err)
	}
}

func TestEnumerateVkShrinksAndFails(t *testing.T) {
	items, err := enumerateVk("op", "items", nil, func(count *uint64, items *int) Result {
		if items == nil {
			*count = 5
		} else {
			*count = 2
		}
		return Success
	})
	if err != nil || len(items) != 2 {
		t.Errorf("got %v, %v; want 2 items", items, err)
	}
	if _, err := enumerateVk("op", "items", nil, func(*uint32, *int) Result { return ErrorDeviceLost }); !IsErrorDeviceLost(err) {
		t.Errorf("err = %v, want device lost", err)
	}
}

func TestCreateShaderModuleValidatesCodeSize(t *testing.T) {
	code := []uint32{0x07230203, 0}
	for name, info := range map[string]*ShaderModuleCreateInfo{
		"empty":         {},
		"not aligned":   {Code: code, CodeSize: 7},
		"exceeds slice": {Code: code, CodeSize: 12},
	} {
		if _, err := CreateShaderModule(fakeDevice(), info); !isValidationError(err) {
			t.Errorf("%s: err = %v, want a validation error", name, err)
		}
	}
}

func TestCreateDeviceRejectsNaNPriority(t *testing.T) {
	_, err := CreateDevice(PhysicalDevice(fakeHandle()), &DeviceCreateInfo{
		QueueCreateInfos: []DeviceQueueCreateInfo{{QueuePriorities: []float32{float32(math.NaN())}}},
	})
	if !isValidationError(err) {
		t.Errorf("err = %v, want a validation error", err)
	}
}

func TestConcurrentSharingNeedsQueueFamilies(t *testing.T) {
	_, err := CreateBuffer(fakeDevice(), &BufferCreateInfo{Size: 4, Usage: BufferUsageStorageBufferBit, SharingMode: SharingModeConcurrent})
	if !isValidationError(err) {
		t.Errorf("CreateBuffer err = %v, want a validation error", err)
	}
	_, err = CreateImage(fakeDevice(), &ImageCreateInfo{SharingMode: SharingModeConcurrent, QueueFamilyIndices: []uint32{0}})
	if !isValidationError(err) {
		t.Errorf("CreateImage err = %v, want a validation error", err)
	}
}

func TestMemoryPoolAllocateOverflow(t *testing.T) {
	pool := &MemoryPool{Size: 1024, Alignment: 16, Offset: 512}
	for _, size := range []DeviceSize{math.MaxUint64, math.MaxUint64 - 511, 513} {
		if offset, err := pool.Allocate(size, 0); err == nil {
			t.Errorf("Allocate(%d) succeeded at offset %d", size, offset)
		}
	}
	if _, err := pool.Allocate(1, 1<<63); err == nil {
		t.Error("alignment beyond the pool must fail")
	}
	if offset, err := pool.Allocate(512, 0); err != nil || offset != 512 {
		t.Errorf("Allocate(512) = %d, %v; want 512", offset, err)
	}
}

func TestQueryPoolResultsSizeOverflow(t *testing.T) {
	device, pool := fakeDevice(), QueryPool(fakeHandle())
	// (3-1) * 2^63 wraps around to 0.
	if _, _, err := GetQueryPoolResults(device, pool, 0, 3, 64, 1<<63, 0); !isValidationError(err) {
		t.Errorf("overflowing stride: err = %v, want a validation error", err)
	}
	if _, _, err := GetQueryPoolResults(device, pool, 0, 1, 4, 0, QueryResultWithStatusKHR); !isValidationError(err) {
		t.Errorf("missing room for the status: err = %v, want a validation error", err)
	}
	if _, _, err := GetQueryPoolResults(device, pool, 0, 2, 4, 4, QueryResultWithStatusKHR); !isValidationError(err) {
		t.Errorf("missing room for the second status: err = %v, want a validation error", err)
	}
}

func TestWriteDescriptorCount(t *testing.T) {
	buffers := make([]DescriptorBufferInfo, 2)
	for _, tc := range []struct {
		name  string
		write WriteDescriptorSet
		want  uint32
	}{
		{"exact", WriteDescriptorSet{DescriptorType: DescriptorTypeUniformBuffer, DescriptorCount: 2, BufferInfo: buffers}, 2},
		{"fewer", WriteDescriptorSet{DescriptorType: DescriptorTypeUniformBuffer, DescriptorCount: 1, BufferInfo: buffers}, 1},
		{"derived", WriteDescriptorSet{DescriptorType: DescriptorTypeStorageBuffer, BufferInfo: buffers}, 2},
		{"clamped", WriteDescriptorSet{DescriptorType: DescriptorTypeStorageBuffer, DescriptorCount: 9, BufferInfo: buffers}, 2},
		{"wrong array", WriteDescriptorSet{DescriptorType: DescriptorTypeSampledImage, DescriptorCount: 1, BufferInfo: buffers}, 0},
	} {
		if got := writeDescriptorCount(&tc.write); got != tc.want {
			t.Errorf("%s: count = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestDPBManagerReusesFreeSlots(t *testing.T) {
	dpb := CreateDPBManager(2)
	add := func(poc int32) *DPBSlot {
		t.Helper()
		slot, err := dpb.AddSlot(nil, ImageLayoutGeneral, poc)
		if err != nil {
			t.Fatalf("AddSlot(%d) failed: %v", poc, err)
		}
		return slot
	}
	add(0)
	add(2)
	dpb.RemoveOldestReference() // frees slot 0
	if slot := add(4); slot.SlotIndex != 0 {
		t.Errorf("slot = %d, want the free slot 0", slot.SlotIndex)
	}
	if refs := dpb.GetReferenceSlots(); len(refs) != 2 {
		t.Errorf("a free slot was available, but a reference was evicted: %+v", refs)
	}
}

func TestDPBManagerEvictsMaxPOC(t *testing.T) {
	dpb := CreateDPBManager(1)
	if _, err := dpb.AddSlot(nil, ImageLayoutGeneral, math.MaxInt32); err != nil {
		t.Fatal(err)
	}
	if _, err := dpb.AddSlot(nil, ImageLayoutGeneral, 0); err != nil {
		t.Errorf("a reference with the largest POC must be evictable: %v", err)
	}
	dpb.MarkAsLongTerm(0)
	if _, err := dpb.AddSlot(nil, ImageLayoutGeneral, 1); err == nil {
		t.Error("long-term references must not be evicted")
	}
}

func TestVulkan13Validation(t *testing.T) {
	device, slot := fakeDevice(), PrivateDataSlot(fakeHandle())
	_, errNilDevice := CreatePrivateDataSlot(nil, &PrivateDataSlotCreateInfo{})
	_, errNilInfo := CreatePrivateDataSlot(device, nil)
	for name, err := range map[string]error{
		"QueueSubmit2 nil queue":           QueueSubmit2(nil, nil, nil),
		"CreatePrivateDataSlot nil device": errNilDevice,
		"CreatePrivateDataSlot nil info":   errNilInfo,
		"SetPrivateData nil device":        SetPrivateData(nil, ObjectTypeDevice, 1, slot, 0),
		"SetPrivateData nil handle":        SetPrivateData(device, ObjectTypeDevice, 0, slot, 0),
		"SetPrivateData nil slot":          SetPrivateData(device, ObjectTypeDevice, 1, nil, 0),
	} {
		if !isValidationError(err) {
			t.Errorf("%s: err = %v, want a validation error", name, err)
		}
	}
	if got := GetDeviceBufferMemoryRequirements(device, nil); got != (MemoryRequirements{}) {
		t.Errorf("GetDeviceBufferMemoryRequirements(nil info) = %+v", got)
	}
	if got := GetDeviceImageMemoryRequirements(nil, &ImageCreateInfo{}); got != (MemoryRequirements{}) {
		t.Errorf("GetDeviceImageMemoryRequirements(nil device) = %+v", got)
	}
}

// TestNilHandlesAreIgnored calls void functions with invalid arguments. The
// Vulkan loader dereferences dispatchable handles, so each of these would
// crash the process if it were passed on.
func TestNilHandlesAreIgnored(t *testing.T) {
	cb := CommandBuffer(fakeHandle())
	CmdBeginRenderPass(nil, &RenderPassBeginInfo{}, SubpassContentsInline)
	CmdBeginRenderPass(cb, nil, SubpassContentsInline)
	CmdEndRenderPass(nil)
	CmdNextSubpass(nil, SubpassContentsInline)
	CmdBindPipeline(nil, PipelineBindPointGraphics, Pipeline(fakeHandle()))
	CmdSetViewport(nil, 0, []Viewport{{}})
	CmdSetScissor(nil, 0, []Rect2D{{}})
	CmdDraw(nil, 3, 1, 0, 0)
	CmdDrawIndexed(nil, 3, 1, 0, 0, 0)
	CmdPipelineBarrier(nil, PipelineStageAllCommandsBit, PipelineStageAllCommandsBit, 0)
	CmdDispatch(nil, 1, 1, 1)
	CmdDispatchIndirect(nil, Buffer(fakeHandle()), 0)
	CmdDispatchIndirect(cb, nil, 0)
	CmdBindDescriptorSets(nil, PipelineBindPointGraphics, PipelineLayout(fakeHandle()), 0, []DescriptorSet{nil}, nil)
	CmdBeginRendering(nil, &RenderingInfo{})
	CmdBeginRendering(cb, nil)
	CmdEndRendering(nil)
	CmdSetCullMode(nil, 0)
	CmdSetFrontFace(nil, 0)
	CmdSetPrimitiveTopology(nil, 0)
	CmdSetViewportWithCount(nil, []Viewport{{}})
	CmdSetScissorWithCount(nil, []Rect2D{{}})
	CmdSetDepthTestEnable(nil, true)
	CmdSetStencilOp(nil, 0, 0, 0, 0, 0)
	CmdUpdateBuffer(cb, Buffer(fakeHandle()), 2, make([]byte, 4))
	CmdUpdateBuffer(cb, Buffer(fakeHandle()), 0, make([]byte, 5))
	UnmapMemory(nil, nil)
	DestroySurface(nil, nil)

	// Optional arrays shorter than buffers would be read out of bounds.
	buffers, offsets := []Buffer{nil, nil}, []DeviceSize{0, 0}
	CmdBindVertexBuffers2(cb, 0, buffers, offsets, []DeviceSize{1}, nil)
	CmdBindVertexBuffers2(cb, 0, buffers, offsets, nil, []DeviceSize{1})
	CmdBindVertexBuffers2(nil, 0, buffers, offsets, nil, nil)

	if GetDeviceQueue(nil, 0, 0) != nil {
		t.Error("GetDeviceQueue(nil) must return nil")
	}
	if GetPhysicalDeviceQueueFamilyProperties(nil) != nil {
		t.Error("GetPhysicalDeviceQueueFamilyProperties(nil) must return nil")
	}
	if GetPhysicalDeviceProperties(nil).APIVersion != 0 || GetPhysicalDeviceMemoryProperties(nil).MemoryTypeCount != 0 {
		t.Error("properties of a nil physical device must be zero")
	}
	if _, found := FindVideoDecodeQueueFamily(nil); found {
		t.Error("FindVideoDecodeQueueFamily(nil) must not find a queue family")
	}
	if GetImageMemoryRequirements(nil, nil) != (MemoryRequirements{}) {
		t.Error("GetImageMemoryRequirements(nil) must be zero")
	}
	if _, err := EnumerateDeviceExtensionProperties(nil, ""); !isValidationError(err) {
		t.Errorf("EnumerateDeviceExtensionProperties(nil) = %v", err)
	}
}

func TestDestroyStagingBufferClearsHandles(t *testing.T) {
	staging := &StagingBuffer{Size: 16}
	DestroyStagingBuffer(fakeDevice(), staging)
	if *staging != (StagingBuffer{}) {
		t.Errorf("staging buffer not cleared: %+v", staging)
	}
	if err := CopyDataToStagingBuffer(staging, []byte{1}); err == nil {
		t.Error("copying to a destroyed staging buffer must fail")
	}
}
