package vulkan

/*
#include <stdlib.h>
#include <vulkan/vulkan.h>

static PFN_vkCreateAccelerationStructureKHR load_vkCreateAccelerationStructureKHR(VkDevice device) {
    return (PFN_vkCreateAccelerationStructureKHR)vkGetDeviceProcAddr(device, "vkCreateAccelerationStructureKHR");
}

static PFN_vkDestroyAccelerationStructureKHR load_vkDestroyAccelerationStructureKHR(VkDevice device) {
    return (PFN_vkDestroyAccelerationStructureKHR)vkGetDeviceProcAddr(device, "vkDestroyAccelerationStructureKHR");
}

static PFN_vkGetAccelerationStructureBuildSizesKHR load_vkGetAccelerationStructureBuildSizesKHR(VkDevice device) {
    return (PFN_vkGetAccelerationStructureBuildSizesKHR)vkGetDeviceProcAddr(device, "vkGetAccelerationStructureBuildSizesKHR");
}

static PFN_vkGetAccelerationStructureDeviceAddressKHR load_vkGetAccelerationStructureDeviceAddressKHR(VkDevice device) {
    return (PFN_vkGetAccelerationStructureDeviceAddressKHR)vkGetDeviceProcAddr(device, "vkGetAccelerationStructureDeviceAddressKHR");
}

static PFN_vkCmdBuildAccelerationStructuresKHR load_vkCmdBuildAccelerationStructuresKHR(VkDevice device) {
    return (PFN_vkCmdBuildAccelerationStructuresKHR)vkGetDeviceProcAddr(device, "vkCmdBuildAccelerationStructuresKHR");
}

static VkResult call_vkCreateAccelerationStructureKHR(PFN_vkCreateAccelerationStructureKHR pfn, VkDevice device, const VkAccelerationStructureCreateInfoKHR* pCreateInfo, const VkAllocationCallbacks* pAllocator, VkAccelerationStructureKHR* pAccelerationStructure) {
    return pfn(device, pCreateInfo, pAllocator, pAccelerationStructure);
}

static void call_vkDestroyAccelerationStructureKHR(PFN_vkDestroyAccelerationStructureKHR pfn, VkDevice device, VkAccelerationStructureKHR accelerationStructure, const VkAllocationCallbacks* pAllocator) {
    pfn(device, accelerationStructure, pAllocator);
}

static void call_vkGetAccelerationStructureBuildSizesKHR(PFN_vkGetAccelerationStructureBuildSizesKHR pfn, VkDevice device, const VkAccelerationStructureBuildGeometryInfoKHR* pBuildInfo, const uint32_t* pMaxPrimitiveCounts, VkAccelerationStructureBuildSizesInfoKHR* pSizeInfo) {
    pfn(device, VK_ACCELERATION_STRUCTURE_BUILD_TYPE_DEVICE_KHR, pBuildInfo, pMaxPrimitiveCounts, pSizeInfo);
}

static VkDeviceAddress call_vkGetAccelerationStructureDeviceAddressKHR(PFN_vkGetAccelerationStructureDeviceAddressKHR pfn, VkDevice device, const VkAccelerationStructureDeviceAddressInfoKHR* pInfo) {
    return pfn(device, pInfo);
}

static void call_vkCmdBuildAccelerationStructuresKHR(PFN_vkCmdBuildAccelerationStructuresKHR pfn, VkCommandBuffer commandBuffer, uint32_t infoCount, const VkAccelerationStructureBuildGeometryInfoKHR* pInfos, const VkAccelerationStructureBuildRangeInfoKHR* const* ppBuildRangeInfos) {
    pfn(commandBuffer, infoCount, pInfos, ppBuildRangeInfos);
}
*/
import "C"

import (
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"unsafe"
)

// AccelerationStructureKHR represents the VkAccelerationStructureKHR handle.
type AccelerationStructureKHR unsafe.Pointer

// AccelerationStructureFunctions holds the device-level
// VK_KHR_acceleration_structure function pointers for one specific VkDevice.
// Device-level function pointers are only valid for the device they were
// queried from, so applications using multiple devices must use one
// AccelerationStructureFunctions per device.
type AccelerationStructureFunctions struct {
	device           Device
	create           C.PFN_vkCreateAccelerationStructureKHR
	destroy          C.PFN_vkDestroyAccelerationStructureKHR
	getBuildSizes    C.PFN_vkGetAccelerationStructureBuildSizesKHR
	getDeviceAddress C.PFN_vkGetAccelerationStructureDeviceAddressKHR
	cmdBuild         C.PFN_vkCmdBuildAccelerationStructuresKHR
}

var (
	accelerationStructureFuncsMu      sync.RWMutex
	accelerationStructureFuncsByDev   = make(map[Device]*AccelerationStructureFunctions)
	accelerationStructureFuncsDefault *AccelerationStructureFunctions
)

// LoadAccelerationStructureFunctions resolves the device-level acceleration
// structure functions for the given device and returns them. The result is
// cached per device; loading is idempotent and thread-safe. The functions that
// take a Device load them on first use.
//
// The first successfully loaded device also becomes the dispatch target for
// the package-level CmdBuildAccelerationStructuresKHR convenience function.
// Applications with more than one device must call the method on the returned
// AccelerationStructureFunctions instead.
//
// Returns an error if the device is nil or the extension is unavailable.
func LoadAccelerationStructureFunctions(device Device) (*AccelerationStructureFunctions, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}

	accelerationStructureFuncsMu.RLock()
	f := accelerationStructureFuncsByDev[device]
	accelerationStructureFuncsMu.RUnlock()
	if f != nil {
		return f, nil
	}

	f = &AccelerationStructureFunctions{
		device:           device,
		create:           C.load_vkCreateAccelerationStructureKHR(C.VkDevice(device)),
		destroy:          C.load_vkDestroyAccelerationStructureKHR(C.VkDevice(device)),
		getBuildSizes:    C.load_vkGetAccelerationStructureBuildSizesKHR(C.VkDevice(device)),
		getDeviceAddress: C.load_vkGetAccelerationStructureDeviceAddressKHR(C.VkDevice(device)),
		cmdBuild:         C.load_vkCmdBuildAccelerationStructuresKHR(C.VkDevice(device)),
	}
	if f.create == nil || f.destroy == nil || f.getBuildSizes == nil || f.getDeviceAddress == nil || f.cmdBuild == nil {
		return nil, NewVulkanError(ErrorExtensionNotPresent, "LoadAccelerationStructureFunctions", "acceleration structure functions not available (is VK_KHR_acceleration_structure enabled?)")
	}

	accelerationStructureFuncsMu.Lock()
	defer accelerationStructureFuncsMu.Unlock()
	if existing := accelerationStructureFuncsByDev[device]; existing != nil {
		return existing, nil
	}
	accelerationStructureFuncsByDev[device] = f
	if accelerationStructureFuncsDefault == nil {
		accelerationStructureFuncsDefault = f
	}
	return f, nil
}

// unloadAccelerationStructureFunctions drops the functions of a destroyed
// device.
func unloadAccelerationStructureFunctions(device Device) {
	accelerationStructureFuncsMu.Lock()
	defer accelerationStructureFuncsMu.Unlock()
	delete(accelerationStructureFuncsByDev, device)
	if accelerationStructureFuncsDefault != nil && accelerationStructureFuncsDefault.device == device {
		accelerationStructureFuncsDefault = nil
		for _, f := range accelerationStructureFuncsByDev {
			accelerationStructureFuncsDefault = f
			break
		}
	}
}

// defaultAccelerationStructureFunctions returns the functions of the first
// loaded device, or nil.
func defaultAccelerationStructureFunctions() *AccelerationStructureFunctions {
	accelerationStructureFuncsMu.RLock()
	defer accelerationStructureFuncsMu.RUnlock()
	return accelerationStructureFuncsDefault
}

// AccelerationStructureTypeKHR represents the type of acceleration structure.
type AccelerationStructureTypeKHR int32

const (
	AccelerationStructureTypeTopLevelKHR    AccelerationStructureTypeKHR = C.VK_ACCELERATION_STRUCTURE_TYPE_TOP_LEVEL_KHR
	AccelerationStructureTypeBottomLevelKHR AccelerationStructureTypeKHR = C.VK_ACCELERATION_STRUCTURE_TYPE_BOTTOM_LEVEL_KHR
	AccelerationStructureTypeGenericKHR     AccelerationStructureTypeKHR = C.VK_ACCELERATION_STRUCTURE_TYPE_GENERIC_KHR
)

// AccelerationStructureCreateInfoKHR represents the VkAccelerationStructureCreateInfoKHR structure.
type AccelerationStructureCreateInfoKHR struct {
	Buffer        Buffer
	Offset        DeviceSize
	Size          DeviceSize
	Type          AccelerationStructureTypeKHR
	DeviceAddress DeviceAddress
}

// CreateAccelerationStructureKHR creates a new acceleration structure.
func CreateAccelerationStructureKHR(device Device, createInfo *AccelerationStructureCreateInfoKHR) (AccelerationStructureKHR, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}
	if createInfo.Buffer == nil {
		return nil, NewValidationError("createInfo.Buffer", "cannot be nil")
	}

	funcs, err := LoadAccelerationStructureFunctions(device)
	if err != nil {
		return nil, err
	}

	var cCreateInfo C.VkAccelerationStructureCreateInfoKHR
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_CREATE_INFO_KHR
	cCreateInfo.buffer = C.VkBuffer(createInfo.Buffer)
	cCreateInfo.offset = C.VkDeviceSize(createInfo.Offset)
	cCreateInfo.size = C.VkDeviceSize(createInfo.Size)
	cCreateInfo._type = C.VkAccelerationStructureTypeKHR(createInfo.Type)
	cCreateInfo.deviceAddress = C.VkDeviceAddress(createInfo.DeviceAddress)

	var cAccelerationStructure C.VkAccelerationStructureKHR

	result := Result(C.call_vkCreateAccelerationStructureKHR(
		funcs.create,
		C.VkDevice(device),
		&cCreateInfo,
		nil,
		&cAccelerationStructure,
	))

	if result != Success {
		return nil, NewVulkanError(result, "CreateAccelerationStructureKHR", "failed to create acceleration structure")
	}

	trackResource("AccelerationStructure", unsafe.Pointer(cAccelerationStructure))
	return AccelerationStructureKHR(cAccelerationStructure), nil
}

// DestroyAccelerationStructureKHR destroys an acceleration structure.
func DestroyAccelerationStructureKHR(device Device, accelerationStructure AccelerationStructureKHR) {
	if device == nil || accelerationStructure == nil {
		return
	}
	funcs, err := LoadAccelerationStructureFunctions(device)
	if err != nil {
		return
	}
	untrackResource("AccelerationStructure", unsafe.Pointer(accelerationStructure))
	C.call_vkDestroyAccelerationStructureKHR(funcs.destroy, C.VkDevice(device), C.VkAccelerationStructureKHR(accelerationStructure), nil)
}

// BuildAccelerationStructureFlagsKHR controls how an acceleration structure is
// built.
type BuildAccelerationStructureFlagsKHR uint32

const (
	BuildAccelerationStructureAllowUpdateBitKHR     BuildAccelerationStructureFlagsKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_ALLOW_UPDATE_BIT_KHR
	BuildAccelerationStructureAllowCompactionBitKHR BuildAccelerationStructureFlagsKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_ALLOW_COMPACTION_BIT_KHR
	BuildAccelerationStructurePreferFastTraceBitKHR BuildAccelerationStructureFlagsKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_PREFER_FAST_TRACE_BIT_KHR
	BuildAccelerationStructurePreferFastBuildBitKHR BuildAccelerationStructureFlagsKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_PREFER_FAST_BUILD_BIT_KHR
	BuildAccelerationStructureLowMemoryBitKHR       BuildAccelerationStructureFlagsKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_LOW_MEMORY_BIT_KHR
)

// BuildAccelerationStructureModeKHR selects between a full build and an update.
type BuildAccelerationStructureModeKHR int32

const (
	BuildAccelerationStructureModeBuildKHR  BuildAccelerationStructureModeKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_MODE_BUILD_KHR
	BuildAccelerationStructureModeUpdateKHR BuildAccelerationStructureModeKHR = C.VK_BUILD_ACCELERATION_STRUCTURE_MODE_UPDATE_KHR
)

// GeometryFlagsKHR holds flags of one geometry.
type GeometryFlagsKHR uint32

const (
	GeometryOpaqueBitKHR                      GeometryFlagsKHR = C.VK_GEOMETRY_OPAQUE_BIT_KHR
	GeometryNoDuplicateAnyHitInvocationBitKHR GeometryFlagsKHR = C.VK_GEOMETRY_NO_DUPLICATE_ANY_HIT_INVOCATION_BIT_KHR
)

// AccelerationStructureGeometryTrianglesDataKHR describes triangle geometry.
// The addresses come from GetBufferDeviceAddress; the buffers need
// BufferUsageAccelerationStructureBuildInputReadOnlyBitKHR.
type AccelerationStructureGeometryTrianglesDataKHR struct {
	VertexFormat  Format
	VertexData    DeviceAddress
	VertexStride  DeviceSize
	MaxVertex     uint32        // highest vertex index that is used
	IndexType     IndexType     // IndexTypeNoneKHR for non-indexed geometry
	IndexData     DeviceAddress // ignored with IndexTypeNoneKHR
	TransformData DeviceAddress // address of a TransformMatrixKHR, or 0
}

// AccelerationStructureGeometryAabbsDataKHR describes geometry made of
// bounding boxes, each stored as AabbPositionsKHR.
type AccelerationStructureGeometryAabbsDataKHR struct {
	Data   DeviceAddress
	Stride DeviceSize
}

// AabbPositionsKHR is the memory layout of one bounding box.
type AabbPositionsKHR struct {
	MinX, MinY, MinZ float32
	MaxX, MaxY, MaxZ float32
}

// AccelerationStructureGeometryInstancesDataKHR describes the instances of a
// top-level acceleration structure. Data is the address of the instances (see
// EncodeAccelerationStructureInstancesKHR) or, with ArrayOfPointers, of an array
// of their addresses.
type AccelerationStructureGeometryInstancesDataKHR struct {
	ArrayOfPointers bool
	Data            DeviceAddress
}

// AccelerationStructureGeometryKHR is one geometry of a build. Exactly one of
// Triangles, Aabbs and Instances must be set.
type AccelerationStructureGeometryKHR struct {
	Flags     GeometryFlagsKHR
	Triangles *AccelerationStructureGeometryTrianglesDataKHR
	Aabbs     *AccelerationStructureGeometryAabbsDataKHR
	Instances *AccelerationStructureGeometryInstancesDataKHR
}

// AccelerationStructureBuildRangeInfoKHR selects the primitives of one geometry
// to build from. Offsets are in bytes, FirstVertex is a vertex index.
type AccelerationStructureBuildRangeInfoKHR struct {
	PrimitiveCount  uint32
	PrimitiveOffset uint32
	FirstVertex     uint32
	TransformOffset uint32
}

// AccelerationStructureBuildGeometryInfoKHR describes the build of one
// acceleration structure.
type AccelerationStructureBuildGeometryInfoKHR struct {
	Type  AccelerationStructureTypeKHR
	Flags BuildAccelerationStructureFlagsKHR
	Mode  BuildAccelerationStructureModeKHR

	// SrcAccelerationStructure is the structure to update; it is only used with
	// BuildAccelerationStructureModeUpdateKHR.
	SrcAccelerationStructure AccelerationStructureKHR
	DstAccelerationStructure AccelerationStructureKHR

	Geometries []AccelerationStructureGeometryKHR

	// Ranges holds one entry per geometry.
	Ranges []AccelerationStructureBuildRangeInfoKHR

	// ScratchData is the address of the scratch buffer. It must be aligned to
	// MinAccelerationStructureScratchOffsetAlignment.
	ScratchData DeviceAddress
}

// AccelerationStructureBuildSizesInfoKHR holds the buffer sizes a build needs.
type AccelerationStructureBuildSizesInfoKHR struct {
	AccelerationStructureSize DeviceSize
	UpdateScratchSize         DeviceSize
	BuildScratchSize          DeviceSize
}

// buildCGeometryInfo converts everything but the ranges. The geometry array is
// pinned because its address is stored in the returned struct.
func (info *AccelerationStructureBuildGeometryInfoKHR) buildCGeometryInfo(field string, pinner *runtime.Pinner) (C.VkAccelerationStructureBuildGeometryInfoKHR, error) {
	var cInfo C.VkAccelerationStructureBuildGeometryInfoKHR
	if len(info.Geometries) == 0 {
		return cInfo, NewValidationError(field+".Geometries", "cannot be empty")
	}

	cGeometries := make([]C.VkAccelerationStructureGeometryKHR, len(info.Geometries))
	for i := range info.Geometries {
		geometry := &info.Geometries[i]
		cGeometry := &cGeometries[i]
		cGeometry.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_GEOMETRY_KHR
		cGeometry.flags = C.VkGeometryFlagsKHR(geometry.Flags)

		// The union members only hold addresses, so writing them through
		// unsafe does not hide any Go pointer.
		data := unsafe.Pointer(&cGeometry.geometry)
		set := 0
		if t := geometry.Triangles; t != nil {
			set++
			cGeometry.geometryType = C.VK_GEOMETRY_TYPE_TRIANGLES_KHR
			c := (*C.VkAccelerationStructureGeometryTrianglesDataKHR)(data)
			c.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_GEOMETRY_TRIANGLES_DATA_KHR
			c.vertexFormat = C.VkFormat(t.VertexFormat)
			*(*DeviceAddress)(unsafe.Pointer(&c.vertexData)) = t.VertexData
			c.vertexStride = C.VkDeviceSize(t.VertexStride)
			c.maxVertex = C.uint32_t(t.MaxVertex)
			c.indexType = C.VkIndexType(t.IndexType)
			*(*DeviceAddress)(unsafe.Pointer(&c.indexData)) = t.IndexData
			*(*DeviceAddress)(unsafe.Pointer(&c.transformData)) = t.TransformData
		}
		if a := geometry.Aabbs; a != nil {
			set++
			cGeometry.geometryType = C.VK_GEOMETRY_TYPE_AABBS_KHR
			c := (*C.VkAccelerationStructureGeometryAabbsDataKHR)(data)
			c.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_GEOMETRY_AABBS_DATA_KHR
			*(*DeviceAddress)(unsafe.Pointer(&c.data)) = a.Data
			c.stride = C.VkDeviceSize(a.Stride)
		}
		if in := geometry.Instances; in != nil {
			set++
			cGeometry.geometryType = C.VK_GEOMETRY_TYPE_INSTANCES_KHR
			c := (*C.VkAccelerationStructureGeometryInstancesDataKHR)(data)
			c.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_GEOMETRY_INSTANCES_DATA_KHR
			c.arrayOfPointers = boolToVkBool32(in.ArrayOfPointers)
			*(*DeviceAddress)(unsafe.Pointer(&c.data)) = in.Data
		}
		if set != 1 {
			return cInfo, NewValidationError(fmt.Sprintf("%s.Geometries[%d]", field, i), "must set exactly one of Triangles, Aabbs and Instances")
		}
	}
	pinner.Pin(&cGeometries[0])

	cInfo.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_BUILD_GEOMETRY_INFO_KHR
	cInfo._type = C.VkAccelerationStructureTypeKHR(info.Type)
	cInfo.flags = C.VkBuildAccelerationStructureFlagsKHR(info.Flags)
	cInfo.mode = C.VkBuildAccelerationStructureModeKHR(info.Mode)
	cInfo.srcAccelerationStructure = C.VkAccelerationStructureKHR(info.SrcAccelerationStructure)
	cInfo.dstAccelerationStructure = C.VkAccelerationStructureKHR(info.DstAccelerationStructure)
	cInfo.geometryCount = C.uint32_t(len(cGeometries))
	cInfo.pGeometries = &cGeometries[0]
	*(*DeviceAddress)(unsafe.Pointer(&cInfo.scratchData)) = info.ScratchData
	return cInfo, nil
}

// GetAccelerationStructureBuildSizesKHR returns the sizes of the acceleration
// structure and scratch buffers needed to build info on the device.
//
// maxPrimitiveCounts holds the highest number of primitives each geometry will
// be built with; if it is nil, the counts are taken from info.Ranges. The
// structures and addresses in info need not be set yet, except that
// TransformData must be non-zero if a transform will be used.
func GetAccelerationStructureBuildSizesKHR(device Device, info *AccelerationStructureBuildGeometryInfoKHR, maxPrimitiveCounts []uint32) (AccelerationStructureBuildSizesInfoKHR, error) {
	if device == nil {
		return AccelerationStructureBuildSizesInfoKHR{}, NewValidationError("device", "cannot be nil")
	}
	if info == nil {
		return AccelerationStructureBuildSizesInfoKHR{}, NewValidationError("info", "cannot be nil")
	}
	if maxPrimitiveCounts == nil {
		if len(info.Ranges) != len(info.Geometries) {
			return AccelerationStructureBuildSizesInfoKHR{}, NewValidationError("info.Ranges", "must have one entry per geometry if maxPrimitiveCounts is nil")
		}
		for _, r := range info.Ranges {
			maxPrimitiveCounts = append(maxPrimitiveCounts, r.PrimitiveCount)
		}
	} else if len(maxPrimitiveCounts) != len(info.Geometries) {
		return AccelerationStructureBuildSizesInfoKHR{}, NewValidationError("maxPrimitiveCounts", "must have one entry per geometry")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cInfo, err := info.buildCGeometryInfo("info", &pinner)
	if err != nil {
		return AccelerationStructureBuildSizesInfoKHR{}, err
	}
	funcs, err := LoadAccelerationStructureFunctions(device)
	if err != nil {
		return AccelerationStructureBuildSizesInfoKHR{}, err
	}

	var cSizes C.VkAccelerationStructureBuildSizesInfoKHR
	cSizes.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_BUILD_SIZES_INFO_KHR
	C.call_vkGetAccelerationStructureBuildSizesKHR(funcs.getBuildSizes, C.VkDevice(device), &cInfo,
		(*C.uint32_t)(unsafe.Pointer(&maxPrimitiveCounts[0])), &cSizes)
	return AccelerationStructureBuildSizesInfoKHR{
		AccelerationStructureSize: DeviceSize(cSizes.accelerationStructureSize),
		UpdateScratchSize:         DeviceSize(cSizes.updateScratchSize),
		BuildScratchSize:          DeviceSize(cSizes.buildScratchSize),
	}, nil
}

// GetAccelerationStructureDeviceAddressKHR returns the address of an
// acceleration structure, which instances of a top-level structure use to refer
// to it. It returns 0 if an argument is nil or the extension is unavailable.
func GetAccelerationStructureDeviceAddressKHR(device Device, accelerationStructure AccelerationStructureKHR) DeviceAddress {
	if device == nil || accelerationStructure == nil {
		return 0
	}
	funcs, err := LoadAccelerationStructureFunctions(device)
	if err != nil {
		return 0
	}
	var cInfo C.VkAccelerationStructureDeviceAddressInfoKHR
	cInfo.sType = C.VK_STRUCTURE_TYPE_ACCELERATION_STRUCTURE_DEVICE_ADDRESS_INFO_KHR
	cInfo.accelerationStructure = C.VkAccelerationStructureKHR(accelerationStructure)
	return DeviceAddress(C.call_vkGetAccelerationStructureDeviceAddressKHR(funcs.getDeviceAddress, C.VkDevice(device), &cInfo))
}

// CmdBuildAccelerationStructuresKHR records the build of one or more
// acceleration structures using this device's function pointers. Structures
// that depend on each other (a top-level structure and its instances) must not
// be built by the same call; separate the calls with a barrier from
// AccessAccelerationStructureWriteBitKHR to AccessAccelerationStructureReadBitKHR
// in PipelineStageAccelerationStructureBuildBitKHR.
func (f *AccelerationStructureFunctions) CmdBuildAccelerationStructuresKHR(commandBuffer CommandBuffer, infos []AccelerationStructureBuildGeometryInfoKHR) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if len(infos) == 0 {
		return NewValidationError("infos", "cannot be empty")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cInfos := make([]C.VkAccelerationStructureBuildGeometryInfoKHR, len(infos))
	cRangePtrs := make([]*C.VkAccelerationStructureBuildRangeInfoKHR, len(infos))
	for i := range infos {
		info := &infos[i]
		field := fmt.Sprintf("infos[%d]", i)
		if info.DstAccelerationStructure == nil {
			return NewValidationError(field+".DstAccelerationStructure", "cannot be nil")
		}
		if info.Mode == BuildAccelerationStructureModeUpdateKHR && info.SrcAccelerationStructure == nil {
			return NewValidationError(field+".SrcAccelerationStructure", "cannot be nil for an update")
		}
		if len(info.Ranges) != len(info.Geometries) {
			return NewValidationError(field+".Ranges", "must have one entry per geometry")
		}
		var err error
		if cInfos[i], err = info.buildCGeometryInfo(field, &pinner); err != nil {
			return err
		}

		cRanges := make([]C.VkAccelerationStructureBuildRangeInfoKHR, len(info.Ranges))
		for j, r := range info.Ranges {
			cRanges[j].primitiveCount = C.uint32_t(r.PrimitiveCount)
			cRanges[j].primitiveOffset = C.uint32_t(r.PrimitiveOffset)
			cRanges[j].firstVertex = C.uint32_t(r.FirstVertex)
			cRanges[j].transformOffset = C.uint32_t(r.TransformOffset)
		}
		pinner.Pin(&cRanges[0])
		cRangePtrs[i] = &cRanges[0]
	}
	if f == nil || f.cmdBuild == nil {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdBuildAccelerationStructuresKHR", "acceleration structure functions not loaded - call LoadAccelerationStructureFunctions first")
	}

	C.call_vkCmdBuildAccelerationStructuresKHR(f.cmdBuild, C.VkCommandBuffer(commandBuffer), C.uint32_t(len(cInfos)), &cInfos[0], &cRangePtrs[0])
	return nil
}

// CmdBuildAccelerationStructuresKHR records acceleration structure builds using
// the functions of the first device they were loaded for. Single-device
// convenience; multi-device applications must use the method of
// AccelerationStructureFunctions.
func CmdBuildAccelerationStructuresKHR(commandBuffer CommandBuffer, infos []AccelerationStructureBuildGeometryInfoKHR) error {
	return defaultAccelerationStructureFunctions().CmdBuildAccelerationStructuresKHR(commandBuffer, infos)
}

// buildCWriteAccelerationStructures returns the pinned struct to chain into a
// descriptor write of acceleration structures.
func buildCWriteAccelerationStructures(structures []AccelerationStructureKHR, pinner *runtime.Pinner) unsafe.Pointer {
	cStructures := make([]C.VkAccelerationStructureKHR, len(structures))
	for i, s := range structures {
		cStructures[i] = C.VkAccelerationStructureKHR(s)
	}
	pinner.Pin(&cStructures[0])
	cWrite := new(C.VkWriteDescriptorSetAccelerationStructureKHR)
	cWrite.sType = C.VK_STRUCTURE_TYPE_WRITE_DESCRIPTOR_SET_ACCELERATION_STRUCTURE_KHR
	cWrite.accelerationStructureCount = C.uint32_t(len(cStructures))
	cWrite.pAccelerationStructures = &cStructures[0]
	pinner.Pin(cWrite)
	return unsafe.Pointer(cWrite)
}

// TransformMatrixKHR is a 3x4 row-major affine transform.
type TransformMatrixKHR [3][4]float32

// IdentityTransformKHR returns the transform that changes nothing.
func IdentityTransformKHR() TransformMatrixKHR {
	return TransformMatrixKHR{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}
}

// GeometryInstanceFlagsKHR holds flags of one instance.
type GeometryInstanceFlagsKHR uint8

const (
	GeometryInstanceTriangleFacingCullDisableBitKHR GeometryInstanceFlagsKHR = C.VK_GEOMETRY_INSTANCE_TRIANGLE_FACING_CULL_DISABLE_BIT_KHR
	GeometryInstanceTriangleFlipFacingBitKHR        GeometryInstanceFlagsKHR = C.VK_GEOMETRY_INSTANCE_TRIANGLE_FLIP_FACING_BIT_KHR
	GeometryInstanceForceOpaqueBitKHR               GeometryInstanceFlagsKHR = C.VK_GEOMETRY_INSTANCE_FORCE_OPAQUE_BIT_KHR
	GeometryInstanceForceNoOpaqueBitKHR             GeometryInstanceFlagsKHR = C.VK_GEOMETRY_INSTANCE_FORCE_NO_OPAQUE_BIT_KHR
)

// AccelerationStructureInstanceKHR is one instance of a bottom-level structure.
type AccelerationStructureInstanceKHR struct {
	Transform                              TransformMatrixKHR
	InstanceCustomIndex                    uint32 // 24 bits
	Mask                                   uint8  // an instance with mask 0 is never hit
	InstanceShaderBindingTableRecordOffset uint32 // 24 bits
	Flags                                  GeometryInstanceFlagsKHR

	// AccelerationStructureReference is the address from
	// GetAccelerationStructureDeviceAddressKHR.
	AccelerationStructureReference DeviceAddress
}

// AccelerationStructureInstanceSizeKHR is the size of an encoded instance.
const AccelerationStructureInstanceSizeKHR = C.sizeof_VkAccelerationStructureInstanceKHR

// EncodeAccelerationStructureInstancesKHR converts instances to the packed
// layout the device reads, for copying into the buffer that
// AccelerationStructureGeometryInstancesDataKHR refers to. That buffer must be
// aligned to 16 bytes. Values that need more than 24 bits are an error.
func EncodeAccelerationStructureInstancesKHR(instances []AccelerationStructureInstanceKHR) ([]byte, error) {
	data := make([]byte, 0, len(instances)*AccelerationStructureInstanceSizeKHR)
	for i := range instances {
		in := &instances[i]
		if in.InstanceCustomIndex >= 1<<24 {
			return nil, NewValidationError(fmt.Sprintf("instances[%d].InstanceCustomIndex", i), "must fit in 24 bits")
		}
		if in.InstanceShaderBindingTableRecordOffset >= 1<<24 {
			return nil, NewValidationError(fmt.Sprintf("instances[%d].InstanceShaderBindingTableRecordOffset", i), "must fit in 24 bits")
		}
		for _, row := range in.Transform {
			for _, v := range row {
				data = binary.LittleEndian.AppendUint32(data, math.Float32bits(v))
			}
		}
		data = binary.LittleEndian.AppendUint32(data, in.InstanceCustomIndex|uint32(in.Mask)<<24)
		data = binary.LittleEndian.AppendUint32(data, in.InstanceShaderBindingTableRecordOffset|uint32(in.Flags)<<24)
		data = binary.LittleEndian.AppendUint64(data, uint64(in.AccelerationStructureReference))
	}
	return data, nil
}

// PhysicalDeviceAccelerationStructurePropertiesKHR holds the limits of
// VK_KHR_acceleration_structure.
type PhysicalDeviceAccelerationStructurePropertiesKHR struct {
	MaxGeometryCount                                           uint64
	MaxInstanceCount                                           uint64
	MaxPrimitiveCount                                          uint64
	MaxPerStageDescriptorAccelerationStructures                uint32
	MaxPerStageDescriptorUpdateAfterBindAccelerationStructures uint32
	MaxDescriptorSetAccelerationStructures                     uint32
	MaxDescriptorSetUpdateAfterBindAccelerationStructures      uint32
	MinAccelerationStructureScratchOffsetAlignment             uint32
}

// GetPhysicalDeviceAccelerationStructurePropertiesKHR returns the acceleration
// structure limits of a device that supports VK_KHR_acceleration_structure.
func GetPhysicalDeviceAccelerationStructurePropertiesKHR(physicalDevice PhysicalDevice) PhysicalDeviceAccelerationStructurePropertiesKHR {
	if physicalDevice == nil {
		return PhysicalDeviceAccelerationStructurePropertiesKHR{}
	}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	c := new(C.VkPhysicalDeviceAccelerationStructurePropertiesKHR)
	c.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_ACCELERATION_STRUCTURE_PROPERTIES_KHR
	pinner.Pin(c)
	var cProperties C.VkPhysicalDeviceProperties2
	cProperties.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_PROPERTIES_2
	cProperties.pNext = unsafe.Pointer(c)
	C.vkGetPhysicalDeviceProperties2(C.VkPhysicalDevice(physicalDevice), &cProperties)
	return PhysicalDeviceAccelerationStructurePropertiesKHR{
		MaxGeometryCount:  uint64(c.maxGeometryCount),
		MaxInstanceCount:  uint64(c.maxInstanceCount),
		MaxPrimitiveCount: uint64(c.maxPrimitiveCount),
		MaxPerStageDescriptorAccelerationStructures:                uint32(c.maxPerStageDescriptorAccelerationStructures),
		MaxPerStageDescriptorUpdateAfterBindAccelerationStructures: uint32(c.maxPerStageDescriptorUpdateAfterBindAccelerationStructures),
		MaxDescriptorSetAccelerationStructures:                     uint32(c.maxDescriptorSetAccelerationStructures),
		MaxDescriptorSetUpdateAfterBindAccelerationStructures:      uint32(c.maxDescriptorSetUpdateAfterBindAccelerationStructures),
		MinAccelerationStructureScratchOffsetAlignment:             uint32(c.minAccelerationStructureScratchOffsetAlignment),
	}
}
