package vulkan

/*
#include <vulkan/vulkan.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// toC converts the features to C; pNext is left nil.
func (f *PhysicalDeviceVulkan11Features) toC() C.VkPhysicalDeviceVulkan11Features {
	var c C.VkPhysicalDeviceVulkan11Features
	c.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_1_FEATURES
	c.storageBuffer16BitAccess = boolToVkBool32(f.StorageBuffer16BitAccess)
	c.uniformAndStorageBuffer16BitAccess = boolToVkBool32(f.UniformAndStorageBuffer16BitAccess)
	c.storagePushConstant16 = boolToVkBool32(f.StoragePushConstant16)
	c.storageInputOutput16 = boolToVkBool32(f.StorageInputOutput16)
	c.multiview = boolToVkBool32(f.Multiview)
	c.multiviewGeometryShader = boolToVkBool32(f.MultiviewGeometryShader)
	c.multiviewTessellationShader = boolToVkBool32(f.MultiviewTessellationShader)
	c.variablePointersStorageBuffer = boolToVkBool32(f.VariablePointersStorageBuffer)
	c.variablePointers = boolToVkBool32(f.VariablePointers)
	c.protectedMemory = boolToVkBool32(f.ProtectedMemory)
	c.samplerYcbcrConversion = boolToVkBool32(f.SamplerYcbcrConversion)
	c.shaderDrawParameters = boolToVkBool32(f.ShaderDrawParameters)
	return c
}

func physicalDeviceVulkan11FeaturesFromC(c *C.VkPhysicalDeviceVulkan11Features) PhysicalDeviceVulkan11Features {
	return PhysicalDeviceVulkan11Features{
		StorageBuffer16BitAccess:           vkBool32ToBool(c.storageBuffer16BitAccess),
		UniformAndStorageBuffer16BitAccess: vkBool32ToBool(c.uniformAndStorageBuffer16BitAccess),
		StoragePushConstant16:              vkBool32ToBool(c.storagePushConstant16),
		StorageInputOutput16:               vkBool32ToBool(c.storageInputOutput16),
		Multiview:                          vkBool32ToBool(c.multiview),
		MultiviewGeometryShader:            vkBool32ToBool(c.multiviewGeometryShader),
		MultiviewTessellationShader:        vkBool32ToBool(c.multiviewTessellationShader),
		VariablePointersStorageBuffer:      vkBool32ToBool(c.variablePointersStorageBuffer),
		VariablePointers:                   vkBool32ToBool(c.variablePointers),
		ProtectedMemory:                    vkBool32ToBool(c.protectedMemory),
		SamplerYcbcrConversion:             vkBool32ToBool(c.samplerYcbcrConversion),
		ShaderDrawParameters:               vkBool32ToBool(c.shaderDrawParameters),
	}
}

// toC converts the features to C; pNext is left nil.
func (f *PhysicalDeviceVulkan12Features) toC() C.VkPhysicalDeviceVulkan12Features {
	var c C.VkPhysicalDeviceVulkan12Features
	c.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_2_FEATURES
	c.samplerMirrorClampToEdge = boolToVkBool32(f.SamplerMirrorClampToEdge)
	c.drawIndirectCount = boolToVkBool32(f.DrawIndirectCount)
	c.storageBuffer8BitAccess = boolToVkBool32(f.StorageBuffer8BitAccess)
	c.uniformAndStorageBuffer8BitAccess = boolToVkBool32(f.UniformAndStorageBuffer8BitAccess)
	c.storagePushConstant8 = boolToVkBool32(f.StoragePushConstant8)
	c.shaderBufferInt64Atomics = boolToVkBool32(f.ShaderBufferInt64Atomics)
	c.shaderSharedInt64Atomics = boolToVkBool32(f.ShaderSharedInt64Atomics)
	c.shaderFloat16 = boolToVkBool32(f.ShaderFloat16)
	c.shaderInt8 = boolToVkBool32(f.ShaderInt8)
	c.descriptorIndexing = boolToVkBool32(f.DescriptorIndexing)
	c.shaderInputAttachmentArrayDynamicIndexing = boolToVkBool32(f.ShaderInputAttachmentArrayDynamicIndexing)
	c.shaderUniformTexelBufferArrayDynamicIndexing = boolToVkBool32(f.ShaderUniformTexelBufferArrayDynamicIndexing)
	c.shaderStorageTexelBufferArrayDynamicIndexing = boolToVkBool32(f.ShaderStorageTexelBufferArrayDynamicIndexing)
	c.shaderUniformBufferArrayNonUniformIndexing = boolToVkBool32(f.ShaderUniformBufferArrayNonUniformIndexing)
	c.shaderSampledImageArrayNonUniformIndexing = boolToVkBool32(f.ShaderSampledImageArrayNonUniformIndexing)
	c.shaderStorageBufferArrayNonUniformIndexing = boolToVkBool32(f.ShaderStorageBufferArrayNonUniformIndexing)
	c.shaderStorageImageArrayNonUniformIndexing = boolToVkBool32(f.ShaderStorageImageArrayNonUniformIndexing)
	c.shaderInputAttachmentArrayNonUniformIndexing = boolToVkBool32(f.ShaderInputAttachmentArrayNonUniformIndexing)
	c.shaderUniformTexelBufferArrayNonUniformIndexing = boolToVkBool32(f.ShaderUniformTexelBufferArrayNonUniformIndexing)
	c.shaderStorageTexelBufferArrayNonUniformIndexing = boolToVkBool32(f.ShaderStorageTexelBufferArrayNonUniformIndexing)
	c.descriptorBindingUniformBufferUpdateAfterBind = boolToVkBool32(f.DescriptorBindingUniformBufferUpdateAfterBind)
	c.descriptorBindingSampledImageUpdateAfterBind = boolToVkBool32(f.DescriptorBindingSampledImageUpdateAfterBind)
	c.descriptorBindingStorageImageUpdateAfterBind = boolToVkBool32(f.DescriptorBindingStorageImageUpdateAfterBind)
	c.descriptorBindingStorageBufferUpdateAfterBind = boolToVkBool32(f.DescriptorBindingStorageBufferUpdateAfterBind)
	c.descriptorBindingUniformTexelBufferUpdateAfterBind = boolToVkBool32(f.DescriptorBindingUniformTexelBufferUpdateAfterBind)
	c.descriptorBindingStorageTexelBufferUpdateAfterBind = boolToVkBool32(f.DescriptorBindingStorageTexelBufferUpdateAfterBind)
	c.descriptorBindingUpdateUnusedWhilePending = boolToVkBool32(f.DescriptorBindingUpdateUnusedWhilePending)
	c.descriptorBindingPartiallyBound = boolToVkBool32(f.DescriptorBindingPartiallyBound)
	c.descriptorBindingVariableDescriptorCount = boolToVkBool32(f.DescriptorBindingVariableDescriptorCount)
	c.runtimeDescriptorArray = boolToVkBool32(f.RuntimeDescriptorArray)
	c.samplerFilterMinmax = boolToVkBool32(f.SamplerFilterMinmax)
	c.scalarBlockLayout = boolToVkBool32(f.ScalarBlockLayout)
	c.imagelessFramebuffer = boolToVkBool32(f.ImagelessFramebuffer)
	c.uniformBufferStandardLayout = boolToVkBool32(f.UniformBufferStandardLayout)
	c.shaderSubgroupExtendedTypes = boolToVkBool32(f.ShaderSubgroupExtendedTypes)
	c.separateDepthStencilLayouts = boolToVkBool32(f.SeparateDepthStencilLayouts)
	c.hostQueryReset = boolToVkBool32(f.HostQueryReset)
	c.timelineSemaphore = boolToVkBool32(f.TimelineSemaphore)
	c.bufferDeviceAddress = boolToVkBool32(f.BufferDeviceAddress)
	c.bufferDeviceAddressCaptureReplay = boolToVkBool32(f.BufferDeviceAddressCaptureReplay)
	c.bufferDeviceAddressMultiDevice = boolToVkBool32(f.BufferDeviceAddressMultiDevice)
	c.vulkanMemoryModel = boolToVkBool32(f.VulkanMemoryModel)
	c.vulkanMemoryModelDeviceScope = boolToVkBool32(f.VulkanMemoryModelDeviceScope)
	c.vulkanMemoryModelAvailabilityVisibilityChains = boolToVkBool32(f.VulkanMemoryModelAvailabilityVisibilityChains)
	c.shaderOutputViewportIndex = boolToVkBool32(f.ShaderOutputViewportIndex)
	c.shaderOutputLayer = boolToVkBool32(f.ShaderOutputLayer)
	c.subgroupBroadcastDynamicId = boolToVkBool32(f.SubgroupBroadcastDynamicId)
	return c
}

func physicalDeviceVulkan12FeaturesFromC(c *C.VkPhysicalDeviceVulkan12Features) PhysicalDeviceVulkan12Features {
	return PhysicalDeviceVulkan12Features{
		SamplerMirrorClampToEdge:                           vkBool32ToBool(c.samplerMirrorClampToEdge),
		DrawIndirectCount:                                  vkBool32ToBool(c.drawIndirectCount),
		StorageBuffer8BitAccess:                            vkBool32ToBool(c.storageBuffer8BitAccess),
		UniformAndStorageBuffer8BitAccess:                  vkBool32ToBool(c.uniformAndStorageBuffer8BitAccess),
		StoragePushConstant8:                               vkBool32ToBool(c.storagePushConstant8),
		ShaderBufferInt64Atomics:                           vkBool32ToBool(c.shaderBufferInt64Atomics),
		ShaderSharedInt64Atomics:                           vkBool32ToBool(c.shaderSharedInt64Atomics),
		ShaderFloat16:                                      vkBool32ToBool(c.shaderFloat16),
		ShaderInt8:                                         vkBool32ToBool(c.shaderInt8),
		DescriptorIndexing:                                 vkBool32ToBool(c.descriptorIndexing),
		ShaderInputAttachmentArrayDynamicIndexing:          vkBool32ToBool(c.shaderInputAttachmentArrayDynamicIndexing),
		ShaderUniformTexelBufferArrayDynamicIndexing:       vkBool32ToBool(c.shaderUniformTexelBufferArrayDynamicIndexing),
		ShaderStorageTexelBufferArrayDynamicIndexing:       vkBool32ToBool(c.shaderStorageTexelBufferArrayDynamicIndexing),
		ShaderUniformBufferArrayNonUniformIndexing:         vkBool32ToBool(c.shaderUniformBufferArrayNonUniformIndexing),
		ShaderSampledImageArrayNonUniformIndexing:          vkBool32ToBool(c.shaderSampledImageArrayNonUniformIndexing),
		ShaderStorageBufferArrayNonUniformIndexing:         vkBool32ToBool(c.shaderStorageBufferArrayNonUniformIndexing),
		ShaderStorageImageArrayNonUniformIndexing:          vkBool32ToBool(c.shaderStorageImageArrayNonUniformIndexing),
		ShaderInputAttachmentArrayNonUniformIndexing:       vkBool32ToBool(c.shaderInputAttachmentArrayNonUniformIndexing),
		ShaderUniformTexelBufferArrayNonUniformIndexing:    vkBool32ToBool(c.shaderUniformTexelBufferArrayNonUniformIndexing),
		ShaderStorageTexelBufferArrayNonUniformIndexing:    vkBool32ToBool(c.shaderStorageTexelBufferArrayNonUniformIndexing),
		DescriptorBindingUniformBufferUpdateAfterBind:      vkBool32ToBool(c.descriptorBindingUniformBufferUpdateAfterBind),
		DescriptorBindingSampledImageUpdateAfterBind:       vkBool32ToBool(c.descriptorBindingSampledImageUpdateAfterBind),
		DescriptorBindingStorageImageUpdateAfterBind:       vkBool32ToBool(c.descriptorBindingStorageImageUpdateAfterBind),
		DescriptorBindingStorageBufferUpdateAfterBind:      vkBool32ToBool(c.descriptorBindingStorageBufferUpdateAfterBind),
		DescriptorBindingUniformTexelBufferUpdateAfterBind: vkBool32ToBool(c.descriptorBindingUniformTexelBufferUpdateAfterBind),
		DescriptorBindingStorageTexelBufferUpdateAfterBind: vkBool32ToBool(c.descriptorBindingStorageTexelBufferUpdateAfterBind),
		DescriptorBindingUpdateUnusedWhilePending:          vkBool32ToBool(c.descriptorBindingUpdateUnusedWhilePending),
		DescriptorBindingPartiallyBound:                    vkBool32ToBool(c.descriptorBindingPartiallyBound),
		DescriptorBindingVariableDescriptorCount:           vkBool32ToBool(c.descriptorBindingVariableDescriptorCount),
		RuntimeDescriptorArray:                             vkBool32ToBool(c.runtimeDescriptorArray),
		SamplerFilterMinmax:                                vkBool32ToBool(c.samplerFilterMinmax),
		ScalarBlockLayout:                                  vkBool32ToBool(c.scalarBlockLayout),
		ImagelessFramebuffer:                               vkBool32ToBool(c.imagelessFramebuffer),
		UniformBufferStandardLayout:                        vkBool32ToBool(c.uniformBufferStandardLayout),
		ShaderSubgroupExtendedTypes:                        vkBool32ToBool(c.shaderSubgroupExtendedTypes),
		SeparateDepthStencilLayouts:                        vkBool32ToBool(c.separateDepthStencilLayouts),
		HostQueryReset:                                     vkBool32ToBool(c.hostQueryReset),
		TimelineSemaphore:                                  vkBool32ToBool(c.timelineSemaphore),
		BufferDeviceAddress:                                vkBool32ToBool(c.bufferDeviceAddress),
		BufferDeviceAddressCaptureReplay:                   vkBool32ToBool(c.bufferDeviceAddressCaptureReplay),
		BufferDeviceAddressMultiDevice:                     vkBool32ToBool(c.bufferDeviceAddressMultiDevice),
		VulkanMemoryModel:                                  vkBool32ToBool(c.vulkanMemoryModel),
		VulkanMemoryModelDeviceScope:                       vkBool32ToBool(c.vulkanMemoryModelDeviceScope),
		VulkanMemoryModelAvailabilityVisibilityChains:      vkBool32ToBool(c.vulkanMemoryModelAvailabilityVisibilityChains),
		ShaderOutputViewportIndex:                          vkBool32ToBool(c.shaderOutputViewportIndex),
		ShaderOutputLayer:                                  vkBool32ToBool(c.shaderOutputLayer),
		SubgroupBroadcastDynamicId:                         vkBool32ToBool(c.subgroupBroadcastDynamicId),
	}
}

// toC converts the features to C; pNext is left nil.
func (f *PhysicalDeviceVulkan13Features) toC() C.VkPhysicalDeviceVulkan13Features {
	var c C.VkPhysicalDeviceVulkan13Features
	c.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_3_FEATURES
	c.robustImageAccess = boolToVkBool32(f.RobustImageAccess)
	c.inlineUniformBlock = boolToVkBool32(f.InlineUniformBlock)
	c.descriptorBindingInlineUniformBlockUpdateAfterBind = boolToVkBool32(f.DescriptorBindingInlineUniformBlockUpdateAfterBind)
	c.pipelineCreationCacheControl = boolToVkBool32(f.PipelineCreationCacheControl)
	c.privateData = boolToVkBool32(f.PrivateData)
	c.shaderDemoteToHelperInvocation = boolToVkBool32(f.ShaderDemoteToHelperInvocation)
	c.shaderTerminateInvocation = boolToVkBool32(f.ShaderTerminateInvocation)
	c.subgroupSizeControl = boolToVkBool32(f.SubgroupSizeControl)
	c.computeFullSubgroups = boolToVkBool32(f.ComputeFullSubgroups)
	c.synchronization2 = boolToVkBool32(f.Synchronization2)
	c.textureCompressionASTC_HDR = boolToVkBool32(f.TextureCompressionASTC_HDR)
	c.shaderZeroInitializeWorkgroupMemory = boolToVkBool32(f.ShaderZeroInitializeWorkgroupMemory)
	c.dynamicRendering = boolToVkBool32(f.DynamicRendering)
	c.shaderIntegerDotProduct = boolToVkBool32(f.ShaderIntegerDotProduct)
	c.maintenance4 = boolToVkBool32(f.Maintenance4)
	return c
}

func physicalDeviceVulkan13FeaturesFromC(c *C.VkPhysicalDeviceVulkan13Features) PhysicalDeviceVulkan13Features {
	return PhysicalDeviceVulkan13Features{
		RobustImageAccess:  vkBool32ToBool(c.robustImageAccess),
		InlineUniformBlock: vkBool32ToBool(c.inlineUniformBlock),
		DescriptorBindingInlineUniformBlockUpdateAfterBind: vkBool32ToBool(c.descriptorBindingInlineUniformBlockUpdateAfterBind),
		PipelineCreationCacheControl:                       vkBool32ToBool(c.pipelineCreationCacheControl),
		PrivateData:                                        vkBool32ToBool(c.privateData),
		ShaderDemoteToHelperInvocation:                     vkBool32ToBool(c.shaderDemoteToHelperInvocation),
		ShaderTerminateInvocation:                          vkBool32ToBool(c.shaderTerminateInvocation),
		SubgroupSizeControl:                                vkBool32ToBool(c.subgroupSizeControl),
		ComputeFullSubgroups:                               vkBool32ToBool(c.computeFullSubgroups),
		Synchronization2:                                   vkBool32ToBool(c.synchronization2),
		TextureCompressionASTC_HDR:                         vkBool32ToBool(c.textureCompressionASTC_HDR),
		ShaderZeroInitializeWorkgroupMemory:                vkBool32ToBool(c.shaderZeroInitializeWorkgroupMemory),
		DynamicRendering:                                   vkBool32ToBool(c.dynamicRendering),
		ShaderIntegerDotProduct:                            vkBool32ToBool(c.shaderIntegerDotProduct),
		Maintenance4:                                       vkBool32ToBool(c.maintenance4),
	}
}

// PhysicalDeviceVulkanFeatures groups the per-version core feature structs.
type PhysicalDeviceVulkanFeatures struct {
	Vulkan11 PhysicalDeviceVulkan11Features
	Vulkan12 PhysicalDeviceVulkan12Features
	Vulkan13 PhysicalDeviceVulkan13Features
}

// GetPhysicalDeviceVulkanFeatures queries which core features of Vulkan 1.1,
// 1.2 and 1.3 a physical device supports. Use the result to decide what to
// enable through DeviceCreateInfo.EnabledVulkan11Features and friends.
//
// Feature structs newer than the API version of the device are left zero.
// Vulkan 1.1 features can only be queried on devices supporting Vulkan 1.2.
func GetPhysicalDeviceVulkanFeatures(physicalDevice PhysicalDevice) (PhysicalDeviceVulkanFeatures, error) {
	if physicalDevice == nil {
		return PhysicalDeviceVulkanFeatures{}, NewValidationError("physicalDevice", "cannot be nil")
	}

	apiVersion := GetPhysicalDeviceProperties(physicalDevice).APIVersion
	if apiVersion < Version12 {
		return PhysicalDeviceVulkanFeatures{}, nil
	}

	// The structs are Go memory linked through pNext, so everything that is
	// pointed to must be pinned (cgo pointer rules).
	var pinner runtime.Pinner
	defer pinner.Unpin()

	c11 := new(C.VkPhysicalDeviceVulkan11Features)
	c11.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_1_FEATURES
	pinner.Pin(c11)
	c12 := new(C.VkPhysicalDeviceVulkan12Features)
	c12.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_2_FEATURES
	pinner.Pin(c12)
	c13 := new(C.VkPhysicalDeviceVulkan13Features)
	c13.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VULKAN_1_3_FEATURES
	pinner.Pin(c13)

	c11.pNext = unsafe.Pointer(c12)
	if apiVersion >= Version13 {
		c12.pNext = unsafe.Pointer(c13)
	}

	var cFeatures2 C.VkPhysicalDeviceFeatures2
	cFeatures2.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_FEATURES_2
	cFeatures2.pNext = unsafe.Pointer(c11)
	C.vkGetPhysicalDeviceFeatures2(C.VkPhysicalDevice(physicalDevice), &cFeatures2)

	return PhysicalDeviceVulkanFeatures{
		Vulkan11: physicalDeviceVulkan11FeaturesFromC(c11),
		Vulkan12: physicalDeviceVulkan12FeaturesFromC(c12),
		Vulkan13: physicalDeviceVulkan13FeaturesFromC(c13),
	}, nil
}
