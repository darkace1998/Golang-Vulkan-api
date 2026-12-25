package vulkan

/*
#include <vulkan/vulkan.h>
#include "video_av1_compat.h"
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"unsafe"
)

// DeviceQueueCreateInfo contains device queue creation information
type DeviceQueueCreateInfo struct {
	QueueFamilyIndex uint32
	QueuePriorities  []float32
}

// DeviceCreateInfo contains device creation information
type DeviceCreateInfo struct {
	QueueCreateInfos      []DeviceQueueCreateInfo
	EnabledLayerNames     []string
	EnabledExtensionNames []string
	EnabledFeatures       *PhysicalDeviceFeatures

	// EnableTimelineSemaphores enables the timelineSemaphore feature (Vulkan
	// 1.2+). Required before using CreateTimelineSemaphore, WaitSemaphores, or
	// SignalSemaphore on the created device. It can be combined with
	// EnabledVulkan12Features, whose TimelineSemaphore field is equivalent.
	EnableTimelineSemaphores bool

	// EnabledVulkan11Features and EnabledVulkan12Features enable core features
	// of Vulkan 1.1 and 1.2; both require a Vulkan 1.2 device.
	EnabledVulkan11Features *PhysicalDeviceVulkan11Features
	EnabledVulkan12Features *PhysicalDeviceVulkan12Features

	// EnabledVulkan13Features enables core features of Vulkan 1.3. It is
	// required for QueueSubmit2 (Synchronization2), CmdBeginRendering
	// (DynamicRendering), private data slots (PrivateData) and the
	// GetDevice*MemoryRequirements functions (Maintenance4).
	EnabledVulkan13Features *PhysicalDeviceVulkan13Features

	// EnableAccelerationStructure enables the accelerationStructure feature of
	// VK_KHR_acceleration_structure. The extension also requires
	// VK_KHR_deferred_host_operations and the BufferDeviceAddress feature.
	EnableAccelerationStructure bool

	// EnableRayTracingPipeline enables the rayTracingPipeline feature of
	// VK_KHR_ray_tracing_pipeline, which requires
	// VK_KHR_acceleration_structure.
	EnableRayTracingPipeline bool

	// EnabledMeshShaderFeatures enables features of VK_EXT_mesh_shader. It is
	// required for the CmdDrawMeshTasks functions.
	EnabledMeshShaderFeatures *PhysicalDeviceMeshShaderFeaturesEXT

	// EnableVideoEncodeAV1 enables the videoEncodeAV1 feature of
	// VK_KHR_video_encode_av1.
	EnableVideoEncodeAV1 bool
}

// PhysicalDeviceFeatures contains physical device features
type PhysicalDeviceFeatures struct {
	RobustBufferAccess                      bool
	FullDrawIndexUint32                     bool
	ImageCubeArray                          bool
	IndependentBlend                        bool
	GeometryShader                          bool
	TessellationShader                      bool
	SampleRateShading                       bool
	DualSrcBlend                            bool
	LogicOp                                 bool
	MultiDrawIndirect                       bool
	DrawIndirectFirstInstance               bool
	DepthClamp                              bool
	DepthBiasClamp                          bool
	FillModeNonSolid                        bool
	DepthBounds                             bool
	WideLines                               bool
	LargePoints                             bool
	AlphaToOne                              bool
	MultiViewport                           bool
	SamplerAnisotropy                       bool
	TextureCompressionETC2                  bool
	TextureCompressionASTC_LDR              bool
	TextureCompressionBC                    bool
	OcclusionQueryPrecise                   bool
	PipelineStatisticsQuery                 bool
	VertexPipelineStoresAndAtomics          bool
	FragmentStoresAndAtomics                bool
	ShaderTessellationAndGeometryPointSize  bool
	ShaderImageGatherExtended               bool
	ShaderStorageImageExtendedFormats       bool
	ShaderStorageImageMultisample           bool
	ShaderStorageImageReadWithoutFormat     bool
	ShaderStorageImageWriteWithoutFormat    bool
	ShaderUniformBufferArrayDynamicIndexing bool
	ShaderSampledImageArrayDynamicIndexing  bool
	ShaderStorageBufferArrayDynamicIndexing bool
	ShaderStorageImageArrayDynamicIndexing  bool
	ShaderClipDistance                      bool
	ShaderCullDistance                      bool
	ShaderFloat64                           bool
	ShaderInt64                             bool
	ShaderInt16                             bool
	ShaderResourceResidency                 bool
	ShaderResourceMinLod                    bool
	SparseBinding                           bool
	SparseResidencyBuffer                   bool
	SparseResidencyImage2D                  bool
	SparseResidencyImage3D                  bool
	SparseResidency2Samples                 bool
	SparseResidency4Samples                 bool
	SparseResidency8Samples                 bool
	SparseResidency16Samples                bool
	SparseResidencyAliased                  bool
	VariableMultisampleRate                 bool
	InheritedQueries                        bool
}

// PhysicalDeviceMeshShaderFeaturesEXT represents the VK_EXT_mesh_shader features
type PhysicalDeviceMeshShaderFeaturesEXT struct {
	TaskShader                             Bool32
	MeshShader                             Bool32
	MultiviewMeshShader                    Bool32
	PrimitiveFragmentShadingRateMeshShader Bool32
	MeshShaderQueries                      Bool32
}

// PhysicalDeviceMeshShaderPropertiesEXT represents the VK_EXT_mesh_shader properties
type PhysicalDeviceMeshShaderPropertiesEXT struct {
	MaxTaskWorkGroupTotalCount            uint32
	MaxTaskWorkGroupCount                 [3]uint32
	MaxTaskWorkGroupInvocations           uint32
	MaxTaskWorkGroupSize                  [3]uint32
	MaxTaskPayloadSize                    uint32
	MaxTaskSharedMemorySize               uint32
	MaxTaskPayloadAndSharedMemorySize     uint32
	MaxMeshWorkGroupTotalCount            uint32
	MaxMeshWorkGroupCount                 [3]uint32
	MaxMeshWorkGroupInvocations           uint32
	MaxMeshWorkGroupSize                  [3]uint32
	MaxMeshSharedMemorySize               uint32
	MaxMeshPayloadAndSharedMemorySize     uint32
	MaxMeshOutputMemorySize               uint32
	MaxMeshPayloadAndOutputMemorySize     uint32
	MaxMeshOutputComponents               uint32
	MaxMeshOutputVertices                 uint32
	MaxMeshOutputPrimitives               uint32
	MaxMeshOutputLayers                   uint32
	MaxMeshMultiviewViewCount             uint32
	MeshOutputPerVertexGranularity        uint32
	MeshOutputPerPrimitiveGranularity     uint32
	MaxPreferredTaskWorkGroupInvocations  uint32
	MaxPreferredMeshWorkGroupInvocations  uint32
	PrefersLocalInvocationVertexOutput    Bool32
	PrefersLocalInvocationPrimitiveOutput Bool32
	PrefersCompactVertexOutput            Bool32
	PrefersCompactPrimitiveOutput         Bool32
}

// PhysicalDeviceMemoryProperties contains memory properties
type PhysicalDeviceMemoryProperties struct {
	MemoryTypeCount uint32
	MemoryTypes     [MaxMemoryTypes]MemoryType
	MemoryHeapCount uint32
	MemoryHeaps     [MaxMemoryHeaps]MemoryHeap
}

// MemoryType contains memory type information
type MemoryType struct {
	PropertyFlags MemoryPropertyFlags
	HeapIndex     uint32
}

// MemoryHeap contains memory heap information
type MemoryHeap struct {
	Size  DeviceSize
	Flags MemoryHeapFlags
}

// MemoryPropertyFlags represents memory property flags
type MemoryPropertyFlags uint32

const (
	MemoryPropertyDeviceLocalBit     MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_DEVICE_LOCAL_BIT
	MemoryPropertyHostVisibleBit     MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT
	MemoryPropertyHostCoherentBit    MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_HOST_COHERENT_BIT
	MemoryPropertyHostCachedBit      MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_HOST_CACHED_BIT
	MemoryPropertyLazilyAllocatedBit MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_LAZILY_ALLOCATED_BIT
	MemoryPropertyProtectedBit       MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_PROTECTED_BIT
	MemoryPropertyDeviceCoherentBit  MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_DEVICE_COHERENT_BIT_AMD
	MemoryPropertyDeviceUncachedBit  MemoryPropertyFlags = C.VK_MEMORY_PROPERTY_DEVICE_UNCACHED_BIT_AMD
)

// MemoryHeapFlags represents memory heap flags
type MemoryHeapFlags uint32

const (
	MemoryHeapDeviceLocalBit   MemoryHeapFlags = C.VK_MEMORY_HEAP_DEVICE_LOCAL_BIT
	MemoryHeapMultiInstanceBit MemoryHeapFlags = C.VK_MEMORY_HEAP_MULTI_INSTANCE_BIT
)

// validateDeviceCreateInfo validates the device create info
func validateDeviceCreateInfo(physicalDevice PhysicalDevice, createInfo *DeviceCreateInfo) error {
	if physicalDevice == nil {
		return NewValidationError("physicalDevice", "cannot be nil")
	}
	if createInfo == nil {
		return NewValidationError("createInfo", "cannot be nil")
	}
	if err := validateQueueCreateInfos(createInfo.QueueCreateInfos); err != nil {
		return err
	}
	if err := validateDeviceLayersAndExtensions(createInfo); err != nil {
		return err
	}
	return nil
}

// validateQueueCreateInfos validates queue create infos
func validateQueueCreateInfos(queueCreateInfos []DeviceQueueCreateInfo) error {
	if len(queueCreateInfos) == 0 {
		return NewValidationError("QueueCreateInfos", "must contain at least one queue create info")
	}
	const maxQueues = 16
	if len(queueCreateInfos) > maxQueues {
		return NewValidationError("QueueCreateInfos", "exceeds maximum of 16 queue families")
	}
	for _, qci := range queueCreateInfos {
		if len(qci.QueuePriorities) == 0 {
			return NewValidationError("QueueCreateInfos", "queue family must have at least one queue")
		}
		const maxQueuesPerFamily = 16
		if len(qci.QueuePriorities) > maxQueuesPerFamily {
			return NewValidationError("QueueCreateInfos", "queue family exceeds maximum of 16 queues")
		}
		for _, priority := range qci.QueuePriorities {
			// Written so that NaN is rejected as well.
			if !(priority >= 0.0 && priority <= 1.0) {
				return NewValidationError("QueueCreateInfos", "queue priority must be between 0.0 and 1.0")
			}
		}
	}
	return nil
}

// validateDeviceLayersAndExtensions validates layers and extensions
func validateDeviceLayersAndExtensions(createInfo *DeviceCreateInfo) error {
	const maxLayers = 64
	if len(createInfo.EnabledLayerNames) > maxLayers {
		return NewValidationError("EnabledLayerNames", "exceeds maximum of 64 layers")
	}
	for _, layer := range createInfo.EnabledLayerNames {
		if len(layer) > 256 {
			return NewValidationError("EnabledLayerNames", "layer name exceeds maximum length of 256 characters")
		}
	}
	const maxExtensions = 256
	if len(createInfo.EnabledExtensionNames) > maxExtensions {
		return NewValidationError("EnabledExtensionNames", "exceeds maximum of 256 extensions")
	}
	for _, ext := range createInfo.EnabledExtensionNames {
		if len(ext) > 256 {
			return NewValidationError("EnabledExtensionNames", "extension name exceeds maximum length of 256 characters")
		}
	}
	return nil
}

// buildFeatureChain converts the optional feature structs of a device create
// info to a pNext chain in C memory. The result must be released with
// freeFeatureChain, even if an error is returned.
func buildFeatureChain(createInfo *DeviceCreateInfo) (*C.VkBaseOutStructure, error) {
	enabledVulkan12 := createInfo.EnabledVulkan12Features
	if createInfo.EnableTimelineSemaphores && enabledVulkan12 != nil {
		// The standalone timeline struct and the Vulkan 1.2 struct must not
		// both be chained, so merge the request.
		merged := *enabledVulkan12
		merged.TimelineSemaphore = true
		enabledVulkan12 = &merged
	}

	var chain *C.VkBaseOutStructure
	ok := true
	if createInfo.EnableTimelineSemaphores && enabledVulkan12 == nil {
		ok = ok && chainFeatures(&chain, C.VkPhysicalDeviceTimelineSemaphoreFeatures{
			sType:             C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TIMELINE_SEMAPHORE_FEATURES,
			timelineSemaphore: C.VK_TRUE,
		})
	}
	if createInfo.EnabledVulkan11Features != nil {
		ok = ok && chainFeatures(&chain, createInfo.EnabledVulkan11Features.toC())
	}
	if enabledVulkan12 != nil {
		ok = ok && chainFeatures(&chain, enabledVulkan12.toC())
	}
	if createInfo.EnabledVulkan13Features != nil {
		ok = ok && chainFeatures(&chain, createInfo.EnabledVulkan13Features.toC())
	}
	if createInfo.EnableAccelerationStructure {
		ok = ok && chainFeatures(&chain, C.VkPhysicalDeviceAccelerationStructureFeaturesKHR{
			sType:                 C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_ACCELERATION_STRUCTURE_FEATURES_KHR,
			accelerationStructure: C.VK_TRUE,
		})
	}
	if createInfo.EnableRayTracingPipeline {
		ok = ok && chainFeatures(&chain, C.VkPhysicalDeviceRayTracingPipelineFeaturesKHR{
			sType:              C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_RAY_TRACING_PIPELINE_FEATURES_KHR,
			rayTracingPipeline: C.VK_TRUE,
		})
	}
	if createInfo.EnableVideoEncodeAV1 {
		ok = ok && chainFeatures(&chain, C.VkPhysicalDeviceVideoEncodeAV1FeaturesKHR{
			sType:          C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_VIDEO_ENCODE_AV1_FEATURES_KHR,
			videoEncodeAV1: C.VK_TRUE,
		})
	}
	if f := createInfo.EnabledMeshShaderFeatures; f != nil {
		ok = ok && chainFeatures(&chain, C.VkPhysicalDeviceMeshShaderFeaturesEXT{
			sType:                                  C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_MESH_SHADER_FEATURES_EXT,
			taskShader:                             C.VkBool32(f.TaskShader),
			meshShader:                             C.VkBool32(f.MeshShader),
			multiviewMeshShader:                    C.VkBool32(f.MultiviewMeshShader),
			primitiveFragmentShadingRateMeshShader: C.VkBool32(f.PrimitiveFragmentShadingRateMeshShader),
			meshShaderQueries:                      C.VkBool32(f.MeshShaderQueries),
		})
	}
	if !ok {
		return chain, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for device features")
	}
	return chain, nil
}

// chainFeatures copies a feature struct, which must have a nil pNext, to C
// memory and prepends it to the chain. It returns false if out of memory.
func chainFeatures[T any](chain **C.VkBaseOutStructure, features T) bool {
	p := C.malloc(C.size_t(unsafe.Sizeof(features)))
	if p == nil {
		return false
	}
	*(*T)(p) = features
	base := (*C.VkBaseOutStructure)(p)
	base.pNext = *chain
	*chain = base
	return true
}

func freeFeatureChain(chain *C.VkBaseOutStructure) {
	for chain != nil {
		next := chain.pNext
		C.free(unsafe.Pointer(chain))
		chain = next
	}
}

// CreateDevice creates a logical device
func CreateDevice(physicalDevice PhysicalDevice, createInfo *DeviceCreateInfo) (Device, error) {
	if err := validateDeviceCreateInfo(physicalDevice, createInfo); err != nil {
		return nil, err
	}

	// Allocate create info in C memory to avoid Go pointer issues
	cCreateInfoPtr := (*C.VkDeviceCreateInfo)(C.malloc(C.sizeof_VkDeviceCreateInfo))
	if cCreateInfoPtr == nil {
		return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for device create info")
	}
	defer C.free(unsafe.Pointer(cCreateInfoPtr))

	// Zero-initialize the entire structure
	C.memset(unsafe.Pointer(cCreateInfoPtr), 0, C.sizeof_VkDeviceCreateInfo)

	cCreateInfoPtr.sType = C.VK_STRUCTURE_TYPE_DEVICE_CREATE_INFO
	cCreateInfoPtr.pNext = nil
	cCreateInfoPtr.flags = 0

	// Optional feature structs chained via pNext, allocated in C memory like
	// the rest of the create info.
	featureChain, err := buildFeatureChain(createInfo)
	defer freeFeatureChain(featureChain)
	if err != nil {
		return nil, err
	}
	cCreateInfoPtr.pNext = unsafe.Pointer(featureChain)

	// Queue create infos - allocate in C memory
	var cQueueCreateInfosPtr *C.VkDeviceQueueCreateInfo
	var cAllPrioritiesPtr *C.float

	if len(createInfo.QueueCreateInfos) > 0 {
		cQueueCreateInfosPtr = (*C.VkDeviceQueueCreateInfo)(C.malloc(C.size_t(len(createInfo.QueueCreateInfos)) * C.sizeof_VkDeviceQueueCreateInfo))
		if cQueueCreateInfosPtr == nil {
			return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for queue create infos")
		}
		defer C.free(unsafe.Pointer(cQueueCreateInfosPtr))

		// Zero-initialize the queue create info structures
		C.memset(unsafe.Pointer(cQueueCreateInfosPtr), 0, C.size_t(len(createInfo.QueueCreateInfos))*C.sizeof_VkDeviceQueueCreateInfo)

		// Calculate total number of priorities across all queues
		totalPriorities := 0
		for _, qci := range createInfo.QueueCreateInfos {
			totalPriorities += len(qci.QueuePriorities)
		}

		if totalPriorities > 0 {
			cAllPrioritiesPtr = (*C.float)(C.malloc(C.size_t(totalPriorities) * C.sizeof_float))
			if cAllPrioritiesPtr == nil {
				return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for queue priorities")
			}
			C.memset(unsafe.Pointer(cAllPrioritiesPtr), 0, C.size_t(totalPriorities)*C.sizeof_float)
		}

		// Create Go slices backed by the C arrays for safe indexed access
		cQueueInfos := unsafe.Slice(cQueueCreateInfosPtr, len(createInfo.QueueCreateInfos))
		var cPriorities []C.float
		if cAllPrioritiesPtr != nil {
			cPriorities = unsafe.Slice(cAllPrioritiesPtr, totalPriorities)
		}

		offset := 0
		for i, qci := range createInfo.QueueCreateInfos {
			cQueueInfos[i].sType = C.VK_STRUCTURE_TYPE_DEVICE_QUEUE_CREATE_INFO
			cQueueInfos[i].pNext = nil
			cQueueInfos[i].flags = 0
			cQueueInfos[i].queueFamilyIndex = C.uint32_t(qci.QueueFamilyIndex)
			cQueueInfos[i].queueCount = C.uint32_t(len(qci.QueuePriorities))

			if len(qci.QueuePriorities) > 0 {
				cQueueInfos[i].pQueuePriorities = &cPriorities[offset]
				for j, priority := range qci.QueuePriorities {
					cPriorities[offset+j] = C.float(priority)
				}
				offset += len(qci.QueuePriorities)
			} else {
				cQueueInfos[i].pQueuePriorities = nil
			}
		}
		cCreateInfoPtr.queueCreateInfoCount = C.uint32_t(len(createInfo.QueueCreateInfos))
		cCreateInfoPtr.pQueueCreateInfos = cQueueCreateInfosPtr
	}

	// Defer cleanup of priority array
	defer func() {
		if cAllPrioritiesPtr != nil {
			C.free(unsafe.Pointer(cAllPrioritiesPtr))
		}
	}()

	// Enabled layers
	var cLayers **C.char
	if len(createInfo.EnabledLayerNames) > 0 {
		cLayers = stringSliceToCharArray(createInfo.EnabledLayerNames)
		if cLayers == nil {
			return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for layer names")
		}
		defer freeStringArray(cLayers, len(createInfo.EnabledLayerNames))
		cCreateInfoPtr.enabledLayerCount = C.uint32_t(len(createInfo.EnabledLayerNames))
		cCreateInfoPtr.ppEnabledLayerNames = cLayers
	}

	// Enabled extensions
	var cExtensions **C.char
	if len(createInfo.EnabledExtensionNames) > 0 {
		cExtensions = stringSliceToCharArray(createInfo.EnabledExtensionNames)
		if cExtensions == nil {
			return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for extension names")
		}
		defer freeStringArray(cExtensions, len(createInfo.EnabledExtensionNames))
		cCreateInfoPtr.enabledExtensionCount = C.uint32_t(len(createInfo.EnabledExtensionNames))
		cCreateInfoPtr.ppEnabledExtensionNames = cExtensions
	}

	// Enabled features - allocate in C memory
	var cFeaturesPtr *C.VkPhysicalDeviceFeatures
	if createInfo.EnabledFeatures != nil {
		cFeaturesPtr = (*C.VkPhysicalDeviceFeatures)(C.malloc(C.sizeof_VkPhysicalDeviceFeatures))
		if cFeaturesPtr == nil {
			return nil, NewVulkanError(ErrorOutOfHostMemory, "CreateDevice", "failed to allocate memory for physical device features")
		}
		*cFeaturesPtr = physicalDeviceFeaturesToC(createInfo.EnabledFeatures)
		cCreateInfoPtr.pEnabledFeatures = cFeaturesPtr

		// Defer cleanup of features
		defer C.free(unsafe.Pointer(cFeaturesPtr))
	}

	var device C.VkDevice
	result := Result(C.vkCreateDevice(C.VkPhysicalDevice(physicalDevice), cCreateInfoPtr, nil, &device))

	if result != Success {
		return nil, NewVulkanError(result, "CreateDevice", "Vulkan device creation failed")
	}

	trackResource("Device", unsafe.Pointer(device))
	return Device(device), nil
}

// DestroyDevice destroys a logical device
func DestroyDevice(device Device) {
	if device == nil {
		return
	}
	untrackResource("Device", unsafe.Pointer(device))

	// Drop any cached device-level extension function pointers. This happens
	// before the device is destroyed because its handle may be reused by a
	// device created concurrently.
	unloadMeshShaderFunctions(device)
	unloadRayTracingFunctions(device)
	unloadAccelerationStructureFunctions(device)
	unloadVideoDeviceFunctions(device)
	unloadVideoSessionFunctions(device)

	C.vkDestroyDevice(C.VkDevice(device), nil)
}

// GetDeviceQueue gets a device queue
func GetDeviceQueue(device Device, queueFamilyIndex, queueIndex uint32) Queue {
	if device == nil {
		return nil
	}

	var queue C.VkQueue
	C.vkGetDeviceQueue(C.VkDevice(device), C.uint32_t(queueFamilyIndex), C.uint32_t(queueIndex), &queue)
	return Queue(queue)
}

// QueueWaitIdle waits for a queue to become idle
func QueueWaitIdle(queue Queue) error {
	if queue == nil {
		return NewValidationError("queue", "cannot be nil")
	}

	result := Result(C.vkQueueWaitIdle(C.VkQueue(queue)))
	if result != Success {
		return NewVulkanError(result, "QueueWaitIdle", "Vulkan queue wait idle failed")
	}
	return nil
}

// DeviceWaitIdle waits for a device to become idle
func DeviceWaitIdle(device Device) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}

	result := Result(C.vkDeviceWaitIdle(C.VkDevice(device)))
	if result != Success {
		return NewVulkanError(result, "DeviceWaitIdle", "Vulkan device wait idle failed")
	}
	return nil
}

// GetPhysicalDeviceFeatures gets physical device features
func GetPhysicalDeviceFeatures(physicalDevice PhysicalDevice) PhysicalDeviceFeatures {
	if physicalDevice == nil {
		return PhysicalDeviceFeatures{}
	}

	var cFeatures C.VkPhysicalDeviceFeatures
	C.vkGetPhysicalDeviceFeatures(C.VkPhysicalDevice(physicalDevice), &cFeatures)
	return physicalDeviceFeaturesFromC(&cFeatures)
}

// GetPhysicalDeviceMemoryProperties gets physical device memory properties
func GetPhysicalDeviceMemoryProperties(physicalDevice PhysicalDevice) PhysicalDeviceMemoryProperties {
	if physicalDevice == nil {
		return PhysicalDeviceMemoryProperties{}
	}

	var cProps C.VkPhysicalDeviceMemoryProperties
	C.vkGetPhysicalDeviceMemoryProperties(C.VkPhysicalDevice(physicalDevice), &cProps)

	props := PhysicalDeviceMemoryProperties{
		MemoryTypeCount: uint32(cProps.memoryTypeCount),
		MemoryHeapCount: uint32(cProps.memoryHeapCount),
	}

	for i := uint32(0); i < props.MemoryTypeCount; i++ {
		props.MemoryTypes[i] = MemoryType{
			PropertyFlags: MemoryPropertyFlags(cProps.memoryTypes[i].propertyFlags),
			HeapIndex:     uint32(cProps.memoryTypes[i].heapIndex),
		}
	}

	for i := uint32(0); i < props.MemoryHeapCount; i++ {
		props.MemoryHeaps[i] = MemoryHeap{
			Size:  DeviceSize(cProps.memoryHeaps[i].size),
			Flags: MemoryHeapFlags(cProps.memoryHeaps[i].flags),
		}
	}

	return props
}

// EnumerateDeviceExtensionProperties enumerates device extension properties
func EnumerateDeviceExtensionProperties(physicalDevice PhysicalDevice, layerName string) ([]ExtensionProperties, error) {
	if physicalDevice == nil {
		return nil, NewValidationError("physicalDevice", "cannot be nil")
	}

	var cLayerName *C.char
	if layerName != "" {
		cLayerName = C.CString(layerName)
		defer C.free(unsafe.Pointer(cLayerName))
	}

	cProperties, err := enumerateVk("EnumerateDeviceExtensionProperties", "extensions", nil,
		func(count *C.uint32_t, items *C.VkExtensionProperties) Result {
			return Result(C.vkEnumerateDeviceExtensionProperties(C.VkPhysicalDevice(physicalDevice), cLayerName, count, items))
		})
	if err != nil || len(cProperties) == 0 {
		return nil, err
	}

	properties := make([]ExtensionProperties, len(cProperties))
	for i := range properties {
		properties[i].ExtensionName = C.GoString(&cProperties[i].extensionName[0])
		properties[i].SpecVersion = uint32(cProperties[i].specVersion)
	}

	return properties, nil
}

// Helper function to convert Go PhysicalDeviceFeatures to C VkPhysicalDeviceFeatures
func physicalDeviceFeaturesToC(features *PhysicalDeviceFeatures) C.VkPhysicalDeviceFeatures {
	var cFeatures C.VkPhysicalDeviceFeatures
	cFeatures.robustBufferAccess = boolToVkBool32(features.RobustBufferAccess)
	cFeatures.fullDrawIndexUint32 = boolToVkBool32(features.FullDrawIndexUint32)
	cFeatures.imageCubeArray = boolToVkBool32(features.ImageCubeArray)
	cFeatures.independentBlend = boolToVkBool32(features.IndependentBlend)
	cFeatures.geometryShader = boolToVkBool32(features.GeometryShader)
	cFeatures.tessellationShader = boolToVkBool32(features.TessellationShader)
	cFeatures.sampleRateShading = boolToVkBool32(features.SampleRateShading)
	cFeatures.dualSrcBlend = boolToVkBool32(features.DualSrcBlend)
	cFeatures.logicOp = boolToVkBool32(features.LogicOp)
	cFeatures.multiDrawIndirect = boolToVkBool32(features.MultiDrawIndirect)
	cFeatures.drawIndirectFirstInstance = boolToVkBool32(features.DrawIndirectFirstInstance)
	cFeatures.depthClamp = boolToVkBool32(features.DepthClamp)
	cFeatures.depthBiasClamp = boolToVkBool32(features.DepthBiasClamp)
	cFeatures.fillModeNonSolid = boolToVkBool32(features.FillModeNonSolid)
	cFeatures.depthBounds = boolToVkBool32(features.DepthBounds)
	cFeatures.wideLines = boolToVkBool32(features.WideLines)
	cFeatures.largePoints = boolToVkBool32(features.LargePoints)
	cFeatures.alphaToOne = boolToVkBool32(features.AlphaToOne)
	cFeatures.multiViewport = boolToVkBool32(features.MultiViewport)
	cFeatures.samplerAnisotropy = boolToVkBool32(features.SamplerAnisotropy)
	cFeatures.textureCompressionETC2 = boolToVkBool32(features.TextureCompressionETC2)
	cFeatures.textureCompressionASTC_LDR = boolToVkBool32(features.TextureCompressionASTC_LDR)
	cFeatures.textureCompressionBC = boolToVkBool32(features.TextureCompressionBC)
	cFeatures.occlusionQueryPrecise = boolToVkBool32(features.OcclusionQueryPrecise)
	cFeatures.pipelineStatisticsQuery = boolToVkBool32(features.PipelineStatisticsQuery)
	cFeatures.vertexPipelineStoresAndAtomics = boolToVkBool32(features.VertexPipelineStoresAndAtomics)
	cFeatures.fragmentStoresAndAtomics = boolToVkBool32(features.FragmentStoresAndAtomics)
	cFeatures.shaderTessellationAndGeometryPointSize = boolToVkBool32(features.ShaderTessellationAndGeometryPointSize)
	cFeatures.shaderImageGatherExtended = boolToVkBool32(features.ShaderImageGatherExtended)
	cFeatures.shaderStorageImageExtendedFormats = boolToVkBool32(features.ShaderStorageImageExtendedFormats)
	cFeatures.shaderStorageImageMultisample = boolToVkBool32(features.ShaderStorageImageMultisample)
	cFeatures.shaderStorageImageReadWithoutFormat = boolToVkBool32(features.ShaderStorageImageReadWithoutFormat)
	cFeatures.shaderStorageImageWriteWithoutFormat = boolToVkBool32(features.ShaderStorageImageWriteWithoutFormat)
	cFeatures.shaderUniformBufferArrayDynamicIndexing = boolToVkBool32(features.ShaderUniformBufferArrayDynamicIndexing)
	cFeatures.shaderSampledImageArrayDynamicIndexing = boolToVkBool32(features.ShaderSampledImageArrayDynamicIndexing)
	cFeatures.shaderStorageBufferArrayDynamicIndexing = boolToVkBool32(features.ShaderStorageBufferArrayDynamicIndexing)
	cFeatures.shaderStorageImageArrayDynamicIndexing = boolToVkBool32(features.ShaderStorageImageArrayDynamicIndexing)
	cFeatures.shaderClipDistance = boolToVkBool32(features.ShaderClipDistance)
	cFeatures.shaderCullDistance = boolToVkBool32(features.ShaderCullDistance)
	cFeatures.shaderFloat64 = boolToVkBool32(features.ShaderFloat64)
	cFeatures.shaderInt64 = boolToVkBool32(features.ShaderInt64)
	cFeatures.shaderInt16 = boolToVkBool32(features.ShaderInt16)
	cFeatures.shaderResourceResidency = boolToVkBool32(features.ShaderResourceResidency)
	cFeatures.shaderResourceMinLod = boolToVkBool32(features.ShaderResourceMinLod)
	cFeatures.sparseBinding = boolToVkBool32(features.SparseBinding)
	cFeatures.sparseResidencyBuffer = boolToVkBool32(features.SparseResidencyBuffer)
	cFeatures.sparseResidencyImage2D = boolToVkBool32(features.SparseResidencyImage2D)
	cFeatures.sparseResidencyImage3D = boolToVkBool32(features.SparseResidencyImage3D)
	cFeatures.sparseResidency2Samples = boolToVkBool32(features.SparseResidency2Samples)
	cFeatures.sparseResidency4Samples = boolToVkBool32(features.SparseResidency4Samples)
	cFeatures.sparseResidency8Samples = boolToVkBool32(features.SparseResidency8Samples)
	cFeatures.sparseResidency16Samples = boolToVkBool32(features.SparseResidency16Samples)
	cFeatures.sparseResidencyAliased = boolToVkBool32(features.SparseResidencyAliased)
	cFeatures.variableMultisampleRate = boolToVkBool32(features.VariableMultisampleRate)
	cFeatures.inheritedQueries = boolToVkBool32(features.InheritedQueries)
	return cFeatures
}

// Helper function to convert C VkPhysicalDeviceFeatures to Go PhysicalDeviceFeatures
func physicalDeviceFeaturesFromC(cFeatures *C.VkPhysicalDeviceFeatures) PhysicalDeviceFeatures {
	return PhysicalDeviceFeatures{
		RobustBufferAccess:                      vkBool32ToBool(cFeatures.robustBufferAccess),
		FullDrawIndexUint32:                     vkBool32ToBool(cFeatures.fullDrawIndexUint32),
		ImageCubeArray:                          vkBool32ToBool(cFeatures.imageCubeArray),
		IndependentBlend:                        vkBool32ToBool(cFeatures.independentBlend),
		GeometryShader:                          vkBool32ToBool(cFeatures.geometryShader),
		TessellationShader:                      vkBool32ToBool(cFeatures.tessellationShader),
		SampleRateShading:                       vkBool32ToBool(cFeatures.sampleRateShading),
		DualSrcBlend:                            vkBool32ToBool(cFeatures.dualSrcBlend),
		LogicOp:                                 vkBool32ToBool(cFeatures.logicOp),
		MultiDrawIndirect:                       vkBool32ToBool(cFeatures.multiDrawIndirect),
		DrawIndirectFirstInstance:               vkBool32ToBool(cFeatures.drawIndirectFirstInstance),
		DepthClamp:                              vkBool32ToBool(cFeatures.depthClamp),
		DepthBiasClamp:                          vkBool32ToBool(cFeatures.depthBiasClamp),
		FillModeNonSolid:                        vkBool32ToBool(cFeatures.fillModeNonSolid),
		DepthBounds:                             vkBool32ToBool(cFeatures.depthBounds),
		WideLines:                               vkBool32ToBool(cFeatures.wideLines),
		LargePoints:                             vkBool32ToBool(cFeatures.largePoints),
		AlphaToOne:                              vkBool32ToBool(cFeatures.alphaToOne),
		MultiViewport:                           vkBool32ToBool(cFeatures.multiViewport),
		SamplerAnisotropy:                       vkBool32ToBool(cFeatures.samplerAnisotropy),
		TextureCompressionETC2:                  vkBool32ToBool(cFeatures.textureCompressionETC2),
		TextureCompressionASTC_LDR:              vkBool32ToBool(cFeatures.textureCompressionASTC_LDR),
		TextureCompressionBC:                    vkBool32ToBool(cFeatures.textureCompressionBC),
		OcclusionQueryPrecise:                   vkBool32ToBool(cFeatures.occlusionQueryPrecise),
		PipelineStatisticsQuery:                 vkBool32ToBool(cFeatures.pipelineStatisticsQuery),
		VertexPipelineStoresAndAtomics:          vkBool32ToBool(cFeatures.vertexPipelineStoresAndAtomics),
		FragmentStoresAndAtomics:                vkBool32ToBool(cFeatures.fragmentStoresAndAtomics),
		ShaderTessellationAndGeometryPointSize:  vkBool32ToBool(cFeatures.shaderTessellationAndGeometryPointSize),
		ShaderImageGatherExtended:               vkBool32ToBool(cFeatures.shaderImageGatherExtended),
		ShaderStorageImageExtendedFormats:       vkBool32ToBool(cFeatures.shaderStorageImageExtendedFormats),
		ShaderStorageImageMultisample:           vkBool32ToBool(cFeatures.shaderStorageImageMultisample),
		ShaderStorageImageReadWithoutFormat:     vkBool32ToBool(cFeatures.shaderStorageImageReadWithoutFormat),
		ShaderStorageImageWriteWithoutFormat:    vkBool32ToBool(cFeatures.shaderStorageImageWriteWithoutFormat),
		ShaderUniformBufferArrayDynamicIndexing: vkBool32ToBool(cFeatures.shaderUniformBufferArrayDynamicIndexing),
		ShaderSampledImageArrayDynamicIndexing:  vkBool32ToBool(cFeatures.shaderSampledImageArrayDynamicIndexing),
		ShaderStorageBufferArrayDynamicIndexing: vkBool32ToBool(cFeatures.shaderStorageBufferArrayDynamicIndexing),
		ShaderStorageImageArrayDynamicIndexing:  vkBool32ToBool(cFeatures.shaderStorageImageArrayDynamicIndexing),
		ShaderClipDistance:                      vkBool32ToBool(cFeatures.shaderClipDistance),
		ShaderCullDistance:                      vkBool32ToBool(cFeatures.shaderCullDistance),
		ShaderFloat64:                           vkBool32ToBool(cFeatures.shaderFloat64),
		ShaderInt64:                             vkBool32ToBool(cFeatures.shaderInt64),
		ShaderInt16:                             vkBool32ToBool(cFeatures.shaderInt16),
		ShaderResourceResidency:                 vkBool32ToBool(cFeatures.shaderResourceResidency),
		ShaderResourceMinLod:                    vkBool32ToBool(cFeatures.shaderResourceMinLod),
		SparseBinding:                           vkBool32ToBool(cFeatures.sparseBinding),
		SparseResidencyBuffer:                   vkBool32ToBool(cFeatures.sparseResidencyBuffer),
		SparseResidencyImage2D:                  vkBool32ToBool(cFeatures.sparseResidencyImage2D),
		SparseResidencyImage3D:                  vkBool32ToBool(cFeatures.sparseResidencyImage3D),
		SparseResidency2Samples:                 vkBool32ToBool(cFeatures.sparseResidency2Samples),
		SparseResidency4Samples:                 vkBool32ToBool(cFeatures.sparseResidency4Samples),
		SparseResidency8Samples:                 vkBool32ToBool(cFeatures.sparseResidency8Samples),
		SparseResidency16Samples:                vkBool32ToBool(cFeatures.sparseResidency16Samples),
		SparseResidencyAliased:                  vkBool32ToBool(cFeatures.sparseResidencyAliased),
		VariableMultisampleRate:                 vkBool32ToBool(cFeatures.variableMultisampleRate),
		InheritedQueries:                        vkBool32ToBool(cFeatures.inheritedQueries),
	}
}

// Helper function to convert Go bool to VkBool32
func boolToVkBool32(b bool) C.VkBool32 {
	if b {
		return C.VK_TRUE
	}
	return C.VK_FALSE
}

// Helper function to convert VkBool32 to Go bool
func vkBool32ToBool(b C.VkBool32) bool {
	return b == C.VK_TRUE
}
