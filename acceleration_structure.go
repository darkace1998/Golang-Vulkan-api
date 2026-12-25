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

static VkResult call_vkCreateAccelerationStructureKHR(PFN_vkCreateAccelerationStructureKHR pfn, VkDevice device, const VkAccelerationStructureCreateInfoKHR* pCreateInfo, const VkAllocationCallbacks* pAllocator, VkAccelerationStructureKHR* pAccelerationStructure) {
    return pfn(device, pCreateInfo, pAllocator, pAccelerationStructure);
}

static void call_vkDestroyAccelerationStructureKHR(PFN_vkDestroyAccelerationStructureKHR pfn, VkDevice device, VkAccelerationStructureKHR accelerationStructure, const VkAllocationCallbacks* pAllocator) {
    pfn(device, accelerationStructure, pAllocator);
}
*/
import "C"

import (
	"sync"
	"unsafe"
)

// AccelerationStructureKHR represents the VkAccelerationStructureKHR handle.
type AccelerationStructureKHR unsafe.Pointer

// accelerationStructureFunctions holds the device-level functions of one
// device. Such pointers must not be used with any other device.
type accelerationStructureFunctions struct {
	create  C.PFN_vkCreateAccelerationStructureKHR
	destroy C.PFN_vkDestroyAccelerationStructureKHR
}

var (
	accelerationStructureFuncsMu    sync.Mutex
	accelerationStructureFuncsByDev = make(map[Device]*accelerationStructureFunctions)
)

// LoadAccelerationStructureFunctions loads the device-level acceleration
// structure functions. The functions that need them load them on first use, so
// calling this is optional.
func LoadAccelerationStructureFunctions(device Device) {
	if device != nil {
		accelerationStructureFunctionsForDevice(device)
	}
}

// accelerationStructureFunctionsForDevice returns the functions of a device,
// loading them on first use. Pointers are nil if the extension is not enabled.
func accelerationStructureFunctionsForDevice(device Device) *accelerationStructureFunctions {
	accelerationStructureFuncsMu.Lock()
	defer accelerationStructureFuncsMu.Unlock()

	if funcs := accelerationStructureFuncsByDev[device]; funcs != nil {
		return funcs
	}
	funcs := &accelerationStructureFunctions{
		create:  C.load_vkCreateAccelerationStructureKHR(C.VkDevice(device)),
		destroy: C.load_vkDestroyAccelerationStructureKHR(C.VkDevice(device)),
	}
	accelerationStructureFuncsByDev[device] = funcs
	return funcs
}

// unloadAccelerationStructureFunctions drops the functions of a destroyed
// device.
func unloadAccelerationStructureFunctions(device Device) {
	accelerationStructureFuncsMu.Lock()
	defer accelerationStructureFuncsMu.Unlock()
	delete(accelerationStructureFuncsByDev, device)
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

// AccelerationStructureBuildGeometryInfoKHR represents the VkAccelerationStructureBuildGeometryInfoKHR structure (stubbed for now).
type AccelerationStructureBuildGeometryInfoKHR struct{}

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

	funcs := accelerationStructureFunctionsForDevice(device)
	if funcs.create == nil {
		return nil, NewVulkanError(ErrorExtensionNotPresent, "CreateAccelerationStructureKHR", "vkCreateAccelerationStructureKHR not available (is VK_KHR_acceleration_structure enabled?)")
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
	funcs := accelerationStructureFunctionsForDevice(device)
	if funcs.destroy == nil {
		return
	}
	untrackResource("AccelerationStructure", unsafe.Pointer(accelerationStructure))
	C.call_vkDestroyAccelerationStructureKHR(funcs.destroy, C.VkDevice(device), C.VkAccelerationStructureKHR(accelerationStructure), nil)
}

// CmdBuildAccelerationStructuresKHR is not implemented: it records nothing, so
// the contents of acceleration structures stay undefined.
func CmdBuildAccelerationStructuresKHR(commandBuffer CommandBuffer, infos []AccelerationStructureBuildGeometryInfoKHR) {
	// Note: Fully implementing this requires mapping VkAccelerationStructureBuildGeometryInfoKHR and its geometry slices.
	// AccelerationStructureBuildGeometryInfoKHR is an empty placeholder until then.
}
