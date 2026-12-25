package vulkan

/*
#include <vulkan/vulkan.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

// BufferCreateInfo contains buffer creation information
type BufferCreateInfo struct {
	Flags       BufferCreateFlags
	Size        DeviceSize
	Usage       BufferUsageFlags
	SharingMode SharingMode

	// QueueFamilyIndices lists the queue families that access the buffer. It
	// is required for SharingModeConcurrent and ignored otherwise.
	QueueFamilyIndices []uint32

	// VideoProfiles lists the profiles of the video sessions that use the
	// buffer. It is required for the video usages and may hold at most one
	// decode profile, with any number of encode profiles.
	VideoProfiles []VideoProfileInfo
}

// BufferCreateFlags represents buffer creation flags
type BufferCreateFlags uint32

const (
	BufferCreateSparseBindingBit              BufferCreateFlags = C.VK_BUFFER_CREATE_SPARSE_BINDING_BIT
	BufferCreateSparseResidencyBit            BufferCreateFlags = C.VK_BUFFER_CREATE_SPARSE_RESIDENCY_BIT
	BufferCreateSparseAliasedBit              BufferCreateFlags = C.VK_BUFFER_CREATE_SPARSE_ALIASED_BIT
	BufferCreateProtectedBit                  BufferCreateFlags = C.VK_BUFFER_CREATE_PROTECTED_BIT
	BufferCreateDeviceAddressCaptureReplayBit BufferCreateFlags = C.VK_BUFFER_CREATE_DEVICE_ADDRESS_CAPTURE_REPLAY_BIT
)

// BufferUsageFlags represents buffer usage flags
type BufferUsageFlags uint32

const (
	BufferUsageTransferSrcBit         BufferUsageFlags = C.VK_BUFFER_USAGE_TRANSFER_SRC_BIT
	BufferUsageTransferDstBit         BufferUsageFlags = C.VK_BUFFER_USAGE_TRANSFER_DST_BIT
	BufferUsageUniformTexelBufferBit  BufferUsageFlags = C.VK_BUFFER_USAGE_UNIFORM_TEXEL_BUFFER_BIT
	BufferUsageStorageTexelBufferBit  BufferUsageFlags = C.VK_BUFFER_USAGE_STORAGE_TEXEL_BUFFER_BIT
	BufferUsageUniformBufferBit       BufferUsageFlags = C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT
	BufferUsageStorageBufferBit       BufferUsageFlags = C.VK_BUFFER_USAGE_STORAGE_BUFFER_BIT
	BufferUsageIndexBufferBit         BufferUsageFlags = C.VK_BUFFER_USAGE_INDEX_BUFFER_BIT
	BufferUsageVertexBufferBit        BufferUsageFlags = C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT
	BufferUsageIndirectBufferBit      BufferUsageFlags = C.VK_BUFFER_USAGE_INDIRECT_BUFFER_BIT
	BufferUsageShaderDeviceAddressBit BufferUsageFlags = C.VK_BUFFER_USAGE_SHADER_DEVICE_ADDRESS_BIT

	// Usages for ray tracing (VK_KHR_acceleration_structure and
	// VK_KHR_ray_tracing_pipeline)
	BufferUsageAccelerationStructureBuildInputReadOnlyBitKHR BufferUsageFlags = C.VK_BUFFER_USAGE_ACCELERATION_STRUCTURE_BUILD_INPUT_READ_ONLY_BIT_KHR
	BufferUsageAccelerationStructureStorageBitKHR            BufferUsageFlags = C.VK_BUFFER_USAGE_ACCELERATION_STRUCTURE_STORAGE_BIT_KHR
	BufferUsageShaderBindingTableBitKHR                      BufferUsageFlags = C.VK_BUFFER_USAGE_SHADER_BINDING_TABLE_BIT_KHR

	// Usages for video coding; they require BufferCreateInfo.VideoProfiles
	BufferUsageVideoDecodeSrcBitKHR BufferUsageFlags = C.VK_BUFFER_USAGE_VIDEO_DECODE_SRC_BIT_KHR
	BufferUsageVideoDecodeDstBitKHR BufferUsageFlags = C.VK_BUFFER_USAGE_VIDEO_DECODE_DST_BIT_KHR
	BufferUsageVideoEncodeDstBitKHR BufferUsageFlags = C.VK_BUFFER_USAGE_VIDEO_ENCODE_DST_BIT_KHR
	BufferUsageVideoEncodeSrcBitKHR BufferUsageFlags = C.VK_BUFFER_USAGE_VIDEO_ENCODE_SRC_BIT_KHR
)

// SharingMode represents resource sharing mode
type SharingMode int32

const (
	SharingModeExclusive  SharingMode = C.VK_SHARING_MODE_EXCLUSIVE
	SharingModeConcurrent SharingMode = C.VK_SHARING_MODE_CONCURRENT
)

var (
	allocationTrackerMu sync.RWMutex
	allocationTracker   = make(map[DeviceMemory]DeviceSize)
)

// MemoryAllocateInfo contains memory allocation information
type MemoryAllocateInfo struct {
	AllocationSize  DeviceSize
	MemoryTypeIndex uint32

	// Flags are chained as VkMemoryAllocateFlagsInfo (Vulkan 1.1+) when
	// non-zero. Memory bound to a buffer with BufferUsageShaderDeviceAddressBit
	// must be allocated with MemoryAllocateDeviceAddressBit.
	Flags MemoryAllocateFlags
}

// MemoryAllocateFlags represents memory allocation flags
type MemoryAllocateFlags uint32

const (
	MemoryAllocateDeviceAddressBit              MemoryAllocateFlags = C.VK_MEMORY_ALLOCATE_DEVICE_ADDRESS_BIT
	MemoryAllocateDeviceAddressCaptureReplayBit MemoryAllocateFlags = C.VK_MEMORY_ALLOCATE_DEVICE_ADDRESS_CAPTURE_REPLAY_BIT
)

// MemoryRequirements contains memory requirements
type MemoryRequirements struct {
	Size           DeviceSize
	Alignment      DeviceSize
	MemoryTypeBits uint32
}

// ImageCreateInfo contains image creation information
type ImageCreateInfo struct {
	Flags         ImageCreateFlags
	ImageType     ImageType
	Format        Format
	Extent        Extent3D
	MipLevels     uint32
	ArrayLayers   uint32
	Samples       SampleCountFlags
	Tiling        ImageTiling
	Usage         ImageUsageFlags
	SharingMode   SharingMode
	InitialLayout ImageLayout

	// QueueFamilyIndices lists the queue families that access the image. It
	// is required for SharingModeConcurrent and ignored otherwise.
	QueueFamilyIndices []uint32

	// VideoProfiles lists the profiles of the video sessions that use the
	// image. It is required for the video usages and may hold at most one
	// decode profile, with any number of encode profiles.
	VideoProfiles []VideoProfileInfo
}

// ImageType represents image types
type ImageType int32

const (
	ImageType1D ImageType = C.VK_IMAGE_TYPE_1D
	ImageType2D ImageType = C.VK_IMAGE_TYPE_2D
	ImageType3D ImageType = C.VK_IMAGE_TYPE_3D
)

// ImageCreateFlags represents image creation flags
type ImageCreateFlags uint32

const (
	ImageCreateSparseBindingBit                     ImageCreateFlags = C.VK_IMAGE_CREATE_SPARSE_BINDING_BIT
	ImageCreateSparseResidencyBit                   ImageCreateFlags = C.VK_IMAGE_CREATE_SPARSE_RESIDENCY_BIT
	ImageCreateSparseAliasedBit                     ImageCreateFlags = C.VK_IMAGE_CREATE_SPARSE_ALIASED_BIT
	ImageCreateMutableFormatBit                     ImageCreateFlags = C.VK_IMAGE_CREATE_MUTABLE_FORMAT_BIT
	ImageCreateCubeCompatibleBit                    ImageCreateFlags = C.VK_IMAGE_CREATE_CUBE_COMPATIBLE_BIT
	ImageCreateAliasBit                             ImageCreateFlags = C.VK_IMAGE_CREATE_ALIAS_BIT
	ImageCreateSplitInstanceBindRegionsBit          ImageCreateFlags = C.VK_IMAGE_CREATE_SPLIT_INSTANCE_BIND_REGIONS_BIT
	ImageCreate2DArrayCompatibleBit                 ImageCreateFlags = C.VK_IMAGE_CREATE_2D_ARRAY_COMPATIBLE_BIT
	ImageCreateBlockTexelViewCompatibleBit          ImageCreateFlags = C.VK_IMAGE_CREATE_BLOCK_TEXEL_VIEW_COMPATIBLE_BIT
	ImageCreateExtendedUsageBit                     ImageCreateFlags = C.VK_IMAGE_CREATE_EXTENDED_USAGE_BIT
	ImageCreateProtectedBit                         ImageCreateFlags = C.VK_IMAGE_CREATE_PROTECTED_BIT
	ImageCreateDisjointBit                          ImageCreateFlags = C.VK_IMAGE_CREATE_DISJOINT_BIT
	ImageCreateCornerSampledBitNV                   ImageCreateFlags = C.VK_IMAGE_CREATE_CORNER_SAMPLED_BIT_NV
	ImageCreateSampleLocationsCompatibleDepthBitEXT ImageCreateFlags = C.VK_IMAGE_CREATE_SAMPLE_LOCATIONS_COMPATIBLE_DEPTH_BIT_EXT
	ImageCreateSubsampledBitEXT                     ImageCreateFlags = C.VK_IMAGE_CREATE_SUBSAMPLED_BIT_EXT
)

// Format represents pixel formats
type Format int32

const (
	FormatUndefined           Format = C.VK_FORMAT_UNDEFINED
	FormatR4G4UnormPack8      Format = C.VK_FORMAT_R4G4_UNORM_PACK8
	FormatR4G4B4A4UnormPack16 Format = C.VK_FORMAT_R4G4B4A4_UNORM_PACK16
	FormatB4G4R4A4UnormPack16 Format = C.VK_FORMAT_B4G4R4A4_UNORM_PACK16
	FormatR5G6B5UnormPack16   Format = C.VK_FORMAT_R5G6B5_UNORM_PACK16
	FormatB5G6R5UnormPack16   Format = C.VK_FORMAT_B5G6R5_UNORM_PACK16
	FormatR5G5B5A1UnormPack16 Format = C.VK_FORMAT_R5G5B5A1_UNORM_PACK16
	FormatB5G5R5A1UnormPack16 Format = C.VK_FORMAT_B5G5R5A1_UNORM_PACK16
	FormatA1R5G5B5UnormPack16 Format = C.VK_FORMAT_A1R5G5B5_UNORM_PACK16
	FormatR8Unorm             Format = C.VK_FORMAT_R8_UNORM
	FormatR8Snorm             Format = C.VK_FORMAT_R8_SNORM
	FormatR8Uscaled           Format = C.VK_FORMAT_R8_USCALED
	FormatR8Sscaled           Format = C.VK_FORMAT_R8_SSCALED
	FormatR8Uint              Format = C.VK_FORMAT_R8_UINT
	FormatR8Sint              Format = C.VK_FORMAT_R8_SINT
	FormatR8Srgb              Format = C.VK_FORMAT_R8_SRGB
	FormatR8G8Unorm           Format = C.VK_FORMAT_R8G8_UNORM
	FormatR8G8Snorm           Format = C.VK_FORMAT_R8G8_SNORM
	FormatR8G8Uscaled         Format = C.VK_FORMAT_R8G8_USCALED
	FormatR8G8Sscaled         Format = C.VK_FORMAT_R8G8_SSCALED
	FormatR8G8Uint            Format = C.VK_FORMAT_R8G8_UINT
	FormatR8G8Sint            Format = C.VK_FORMAT_R8G8_SINT
	FormatR8G8Srgb            Format = C.VK_FORMAT_R8G8_SRGB
	FormatR8G8B8Unorm         Format = C.VK_FORMAT_R8G8B8_UNORM
	FormatR8G8B8Snorm         Format = C.VK_FORMAT_R8G8B8_SNORM
	FormatR8G8B8Uscaled       Format = C.VK_FORMAT_R8G8B8_USCALED
	FormatR8G8B8Sscaled       Format = C.VK_FORMAT_R8G8B8_SSCALED
	FormatR8G8B8Uint          Format = C.VK_FORMAT_R8G8B8_UINT
	FormatR8G8B8Sint          Format = C.VK_FORMAT_R8G8B8_SINT
	FormatR8G8B8Srgb          Format = C.VK_FORMAT_R8G8B8_SRGB
	FormatB8G8R8Unorm         Format = C.VK_FORMAT_B8G8R8_UNORM
	FormatB8G8R8Snorm         Format = C.VK_FORMAT_B8G8R8_SNORM
	FormatB8G8R8Uscaled       Format = C.VK_FORMAT_B8G8R8_USCALED
	FormatB8G8R8Sscaled       Format = C.VK_FORMAT_B8G8R8_SSCALED
	FormatB8G8R8Uint          Format = C.VK_FORMAT_B8G8R8_UINT
	FormatB8G8R8Sint          Format = C.VK_FORMAT_B8G8R8_SINT
	FormatB8G8R8Srgb          Format = C.VK_FORMAT_B8G8R8_SRGB
	FormatR8G8B8A8Unorm       Format = C.VK_FORMAT_R8G8B8A8_UNORM
	FormatR8G8B8A8Snorm       Format = C.VK_FORMAT_R8G8B8A8_SNORM
	FormatR8G8B8A8Uscaled     Format = C.VK_FORMAT_R8G8B8A8_USCALED
	FormatR8G8B8A8Sscaled     Format = C.VK_FORMAT_R8G8B8A8_SSCALED
	FormatR8G8B8A8Uint        Format = C.VK_FORMAT_R8G8B8A8_UINT
	FormatR8G8B8A8Sint        Format = C.VK_FORMAT_R8G8B8A8_SINT
	FormatR8G8B8A8Srgb        Format = C.VK_FORMAT_R8G8B8A8_SRGB
	FormatB8G8R8A8Unorm       Format = C.VK_FORMAT_B8G8R8A8_UNORM
	FormatB8G8R8A8Snorm       Format = C.VK_FORMAT_B8G8R8A8_SNORM
	FormatB8G8R8A8Uscaled     Format = C.VK_FORMAT_B8G8R8A8_USCALED
	FormatB8G8R8A8Sscaled     Format = C.VK_FORMAT_B8G8R8A8_SSCALED
	FormatB8G8R8A8Uint        Format = C.VK_FORMAT_B8G8R8A8_UINT
	FormatB8G8R8A8Sint        Format = C.VK_FORMAT_B8G8R8A8_SINT
	FormatB8G8R8A8Srgb        Format = C.VK_FORMAT_B8G8R8A8_SRGB
	FormatR32Sfloat           Format = C.VK_FORMAT_R32_SFLOAT
	FormatR32G32Sfloat        Format = C.VK_FORMAT_R32G32_SFLOAT
	FormatR32G32B32Sfloat     Format = C.VK_FORMAT_R32G32B32_SFLOAT
	FormatR32G32B32A32Sfloat  Format = C.VK_FORMAT_R32G32B32A32_SFLOAT
	FormatD16Unorm            Format = C.VK_FORMAT_D16_UNORM
	FormatX8D24UnormPack32    Format = C.VK_FORMAT_X8_D24_UNORM_PACK32
	FormatD32Sfloat           Format = C.VK_FORMAT_D32_SFLOAT
	FormatS8Uint              Format = C.VK_FORMAT_S8_UINT
	FormatD16UnormS8Uint      Format = C.VK_FORMAT_D16_UNORM_S8_UINT
	FormatD24UnormS8Uint      Format = C.VK_FORMAT_D24_UNORM_S8_UINT
	FormatD32SfloatS8Uint     Format = C.VK_FORMAT_D32_SFLOAT_S8_UINT
	// Additional pack32 formats
	FormatA2R10G10B10UnormPack32 Format = C.VK_FORMAT_A2R10G10B10_UNORM_PACK32
	FormatA2B10G10R10UnormPack32 Format = C.VK_FORMAT_A2B10G10R10_UNORM_PACK32
	// YCbCr formats for video
	FormatG8B8G8R8422Unorm                     Format = C.VK_FORMAT_G8B8G8R8_422_UNORM
	FormatB8G8R8G8422Unorm                     Format = C.VK_FORMAT_B8G8R8G8_422_UNORM
	FormatG8B8R83Plane420Unorm                 Format = C.VK_FORMAT_G8_B8_R8_3PLANE_420_UNORM
	FormatG8B8R82Plane420Unorm                 Format = C.VK_FORMAT_G8_B8R8_2PLANE_420_UNORM
	FormatG8B8R83Plane422Unorm                 Format = C.VK_FORMAT_G8_B8_R8_3PLANE_422_UNORM
	FormatG8B8R82Plane422Unorm                 Format = C.VK_FORMAT_G8_B8R8_2PLANE_422_UNORM
	FormatG8B8R83Plane444Unorm                 Format = C.VK_FORMAT_G8_B8_R8_3PLANE_444_UNORM
	FormatG10X6B10X6G10X6R10X6422Unorm4Pack16  Format = C.VK_FORMAT_G10X6B10X6G10X6R10X6_422_UNORM_4PACK16
	FormatG10X6B10X6R10X62Plane420Unorm3Pack16 Format = C.VK_FORMAT_G10X6_B10X6R10X6_2PLANE_420_UNORM_3PACK16
	FormatG10X6B10X6R10X62Plane422Unorm3Pack16 Format = C.VK_FORMAT_G10X6_B10X6R10X6_2PLANE_422_UNORM_3PACK16
	FormatG16B16R162Plane420Unorm              Format = C.VK_FORMAT_G16_B16R16_2PLANE_420_UNORM
	FormatG16B16R162Plane422Unorm              Format = C.VK_FORMAT_G16_B16R16_2PLANE_422_UNORM
)

// ImageTiling represents image tiling modes
type ImageTiling int32

const (
	ImageTilingOptimal ImageTiling = C.VK_IMAGE_TILING_OPTIMAL
	ImageTilingLinear  ImageTiling = C.VK_IMAGE_TILING_LINEAR
)

// ImageUsageFlags represents image usage flags
type ImageUsageFlags uint32

const (
	ImageUsageTransferSrcBit            ImageUsageFlags = C.VK_IMAGE_USAGE_TRANSFER_SRC_BIT
	ImageUsageTransferDstBit            ImageUsageFlags = C.VK_IMAGE_USAGE_TRANSFER_DST_BIT
	ImageUsageSampledBit                ImageUsageFlags = C.VK_IMAGE_USAGE_SAMPLED_BIT
	ImageUsageStorageBit                ImageUsageFlags = C.VK_IMAGE_USAGE_STORAGE_BIT
	ImageUsageColorAttachmentBit        ImageUsageFlags = C.VK_IMAGE_USAGE_COLOR_ATTACHMENT_BIT
	ImageUsageDepthStencilAttachmentBit ImageUsageFlags = C.VK_IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT
	ImageUsageTransientAttachmentBit    ImageUsageFlags = C.VK_IMAGE_USAGE_TRANSIENT_ATTACHMENT_BIT
	ImageUsageInputAttachmentBit        ImageUsageFlags = C.VK_IMAGE_USAGE_INPUT_ATTACHMENT_BIT

	// Usages for video coding; they require ImageCreateInfo.VideoProfiles
	ImageUsageVideoDecodeDstBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_DECODE_DST_BIT_KHR
	ImageUsageVideoDecodeSrcBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_DECODE_SRC_BIT_KHR
	ImageUsageVideoDecodeDpbBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_DECODE_DPB_BIT_KHR
	ImageUsageVideoEncodeDstBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_ENCODE_DST_BIT_KHR
	ImageUsageVideoEncodeSrcBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_ENCODE_SRC_BIT_KHR
	ImageUsageVideoEncodeDpbBitKHR ImageUsageFlags = C.VK_IMAGE_USAGE_VIDEO_ENCODE_DPB_BIT_KHR
)

// ImageLayout represents image layouts
type ImageLayout int32

const (
	ImageLayoutUndefined                     ImageLayout = C.VK_IMAGE_LAYOUT_UNDEFINED
	ImageLayoutGeneral                       ImageLayout = C.VK_IMAGE_LAYOUT_GENERAL
	ImageLayoutColorAttachmentOptimal        ImageLayout = C.VK_IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL
	ImageLayoutDepthStencilAttachmentOptimal ImageLayout = C.VK_IMAGE_LAYOUT_DEPTH_STENCIL_ATTACHMENT_OPTIMAL
	ImageLayoutDepthStencilReadOnlyOptimal   ImageLayout = C.VK_IMAGE_LAYOUT_DEPTH_STENCIL_READ_ONLY_OPTIMAL
	ImageLayoutShaderReadOnlyOptimal         ImageLayout = C.VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL
	ImageLayoutTransferSrcOptimal            ImageLayout = C.VK_IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL
	ImageLayoutTransferDstOptimal            ImageLayout = C.VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL
	ImageLayoutPreinitialized                ImageLayout = C.VK_IMAGE_LAYOUT_PREINITIALIZED
	ImageLayoutPresentSrcKHR                 ImageLayout = C.VK_IMAGE_LAYOUT_PRESENT_SRC_KHR

	// Layouts for video coding
	ImageLayoutVideoDecodeDstKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_DECODE_DST_KHR
	ImageLayoutVideoDecodeSrcKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_DECODE_SRC_KHR
	ImageLayoutVideoDecodeDpbKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_DECODE_DPB_KHR
	ImageLayoutVideoEncodeDstKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_ENCODE_DST_KHR
	ImageLayoutVideoEncodeSrcKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_ENCODE_SRC_KHR
	ImageLayoutVideoEncodeDpbKHR ImageLayout = C.VK_IMAGE_LAYOUT_VIDEO_ENCODE_DPB_KHR
)

// buildCQueueFamilyIndices validates and copies the queue families of a
// resource. The copy is pinned because its address ends up in a create info
// that is Go memory passed to C (cgo pointer rules).
func buildCQueueFamilyIndices(sharingMode SharingMode, indices []uint32, pinner *runtime.Pinner) (C.uint32_t, *C.uint32_t, error) {
	if sharingMode != SharingModeConcurrent {
		return 0, nil, nil
	}
	if len(indices) < 2 {
		return 0, nil, NewValidationError("QueueFamilyIndices", "must list at least two queue families for SharingModeConcurrent")
	}
	cIndices := make([]C.uint32_t, len(indices))
	for i, index := range indices {
		cIndices[i] = C.uint32_t(index)
	}
	pinner.Pin(&cIndices[0])
	return C.uint32_t(len(cIndices)), &cIndices[0], nil
}

func buildCBufferCreateInfo(createInfo *BufferCreateInfo, pinner *runtime.Pinner) (C.VkBufferCreateInfo, error) {
	var cCreateInfo C.VkBufferCreateInfo
	count, pIndices, err := buildCQueueFamilyIndices(createInfo.SharingMode, createInfo.QueueFamilyIndices, pinner)
	if err != nil {
		return cCreateInfo, err
	}
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_BUFFER_CREATE_INFO
	cCreateInfo.flags = C.VkBufferCreateFlags(createInfo.Flags)
	cCreateInfo.size = C.VkDeviceSize(createInfo.Size)
	cCreateInfo.usage = C.VkBufferUsageFlags(createInfo.Usage)
	cCreateInfo.sharingMode = C.VkSharingMode(createInfo.SharingMode)
	cCreateInfo.queueFamilyIndexCount = count
	cCreateInfo.pQueueFamilyIndices = pIndices
	if len(createInfo.VideoProfiles) > 0 {
		if cCreateInfo.pNext, err = buildCVideoProfileList(createInfo.VideoProfiles, pinner); err != nil {
			return cCreateInfo, err
		}
	}
	return cCreateInfo, nil
}

func buildCImageCreateInfo(createInfo *ImageCreateInfo, pinner *runtime.Pinner) (C.VkImageCreateInfo, error) {
	var cCreateInfo C.VkImageCreateInfo
	count, pIndices, err := buildCQueueFamilyIndices(createInfo.SharingMode, createInfo.QueueFamilyIndices, pinner)
	if err != nil {
		return cCreateInfo, err
	}
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_IMAGE_CREATE_INFO
	cCreateInfo.flags = C.VkImageCreateFlags(createInfo.Flags)
	cCreateInfo.imageType = C.VkImageType(createInfo.ImageType)
	cCreateInfo.format = C.VkFormat(createInfo.Format)
	cCreateInfo.extent.width = C.uint32_t(createInfo.Extent.Width)
	cCreateInfo.extent.height = C.uint32_t(createInfo.Extent.Height)
	cCreateInfo.extent.depth = C.uint32_t(createInfo.Extent.Depth)
	cCreateInfo.mipLevels = C.uint32_t(createInfo.MipLevels)
	cCreateInfo.arrayLayers = C.uint32_t(createInfo.ArrayLayers)
	cCreateInfo.samples = C.VkSampleCountFlagBits(createInfo.Samples)
	cCreateInfo.tiling = C.VkImageTiling(createInfo.Tiling)
	cCreateInfo.usage = C.VkImageUsageFlags(createInfo.Usage)
	cCreateInfo.sharingMode = C.VkSharingMode(createInfo.SharingMode)
	cCreateInfo.queueFamilyIndexCount = count
	cCreateInfo.pQueueFamilyIndices = pIndices
	if len(createInfo.VideoProfiles) > 0 {
		if cCreateInfo.pNext, err = buildCVideoProfileList(createInfo.VideoProfiles, pinner); err != nil {
			return cCreateInfo, err
		}
	}
	cCreateInfo.initialLayout = C.VkImageLayout(createInfo.InitialLayout)
	return cCreateInfo, nil
}

// CreateBuffer creates a buffer
func CreateBuffer(device Device, createInfo *BufferCreateInfo) (Buffer, error) {
	// Input validation
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}

	// Validate buffer size
	if createInfo.Size == 0 {
		return nil, NewValidationError("Size", "buffer size cannot be zero")
	}

	// Validate usage flags (must have at least one usage bit set)
	if createInfo.Usage == 0 {
		return nil, NewValidationError("Usage", "buffer usage flags cannot be zero")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cCreateInfo, err := buildCBufferCreateInfo(createInfo, &pinner)
	if err != nil {
		return nil, err
	}

	var buffer C.VkBuffer
	result := Result(C.vkCreateBuffer(C.VkDevice(device), &cCreateInfo, nil, &buffer))
	if result != Success {
		return nil, NewVulkanError(result, "CreateBuffer", "Vulkan buffer creation failed")
	}

	trackResource("Buffer", unsafe.Pointer(buffer))
	return Buffer(buffer), nil
}

// DestroyBuffer destroys a buffer
func DestroyBuffer(device Device, buffer Buffer) {
	if device == nil || buffer == nil {
		return
	}
	untrackResource("Buffer", unsafe.Pointer(buffer))
	C.vkDestroyBuffer(C.VkDevice(device), C.VkBuffer(buffer), nil)
}

// getBufferMemoryRequirementsFunc is a variable allowing us to mock C.vkGetBufferMemoryRequirements in tests
var getBufferMemoryRequirementsFunc = func(device Device, buffer Buffer) MemoryRequirements {
	var cReqs C.VkMemoryRequirements
	C.vkGetBufferMemoryRequirements(C.VkDevice(device), C.VkBuffer(buffer), &cReqs)

	return MemoryRequirements{
		Size:           DeviceSize(cReqs.size),
		Alignment:      DeviceSize(cReqs.alignment),
		MemoryTypeBits: uint32(cReqs.memoryTypeBits),
	}
}

// GetBufferMemoryRequirements gets buffer memory requirements
func GetBufferMemoryRequirements(device Device, buffer Buffer) MemoryRequirements {
	if device == nil || buffer == nil {
		return MemoryRequirements{}
	}
	return getBufferMemoryRequirementsFunc(device, buffer)
}

// GetBufferDeviceAddress returns the device address of a buffer (Vulkan 1.2+).
//
// The buffer must have been created with BufferUsageShaderDeviceAddressBit, be
// bound to memory allocated with MemoryAllocateDeviceAddressBit, and the
// device must have the BufferDeviceAddress feature enabled.
func GetBufferDeviceAddress(device Device, buffer Buffer) DeviceAddress {
	if device == nil || buffer == nil {
		return 0
	}
	var cInfo C.VkBufferDeviceAddressInfo
	cInfo.sType = C.VK_STRUCTURE_TYPE_BUFFER_DEVICE_ADDRESS_INFO
	cInfo.buffer = C.VkBuffer(buffer)
	return DeviceAddress(C.vkGetBufferDeviceAddress(C.VkDevice(device), &cInfo))
}

// AllocateMemory allocates device memory
func AllocateMemory(device Device, allocateInfo *MemoryAllocateInfo) (DeviceMemory, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if allocateInfo == nil {
		return nil, NewValidationError("allocateInfo", "cannot be nil")
	}

	var cAllocateInfo C.VkMemoryAllocateInfo
	cAllocateInfo.sType = C.VK_STRUCTURE_TYPE_MEMORY_ALLOCATE_INFO
	cAllocateInfo.pNext = nil
	cAllocateInfo.allocationSize = C.VkDeviceSize(allocateInfo.AllocationSize)
	cAllocateInfo.memoryTypeIndex = C.uint32_t(allocateInfo.MemoryTypeIndex)

	// cFlagsInfo must be pinned because its address is stored inside
	// cAllocateInfo, which is Go memory passed to C (cgo pointer rules).
	var pinner runtime.Pinner
	defer pinner.Unpin()
	if allocateInfo.Flags != 0 {
		cFlagsInfo := new(C.VkMemoryAllocateFlagsInfo)
		cFlagsInfo.sType = C.VK_STRUCTURE_TYPE_MEMORY_ALLOCATE_FLAGS_INFO
		cFlagsInfo.flags = C.VkMemoryAllocateFlags(allocateInfo.Flags)
		pinner.Pin(cFlagsInfo)
		cAllocateInfo.pNext = unsafe.Pointer(cFlagsInfo)
	}

	var memory C.VkDeviceMemory
	result := Result(C.vkAllocateMemory(C.VkDevice(device), &cAllocateInfo, nil, &memory))
	if result != Success {
		return nil, NewVulkanError(result, "AllocateMemory", "Vulkan memory allocation failed")
	}

	allocationTrackerMu.Lock()
	allocationTracker[DeviceMemory(memory)] = allocateInfo.AllocationSize
	allocationTrackerMu.Unlock()

	trackResource("DeviceMemory", unsafe.Pointer(memory))
	return DeviceMemory(memory), nil
}

// FreeMemory frees device memory
func FreeMemory(device Device, memory DeviceMemory) {
	if device == nil || memory == nil {
		return
	}

	allocationTrackerMu.Lock()
	delete(allocationTracker, memory)
	allocationTrackerMu.Unlock()

	untrackResource("DeviceMemory", unsafe.Pointer(memory))
	C.vkFreeMemory(C.VkDevice(device), C.VkDeviceMemory(memory), nil)
}

// BindBufferMemory binds buffer memory
func BindBufferMemory(device Device, buffer Buffer, memory DeviceMemory, memoryOffset DeviceSize) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if buffer == nil {
		return NewValidationError("buffer", "cannot be nil")
	}
	if memory == nil {
		return NewValidationError("memory", "cannot be nil")
	}

	result := Result(C.vkBindBufferMemory(C.VkDevice(device), C.VkBuffer(buffer), C.VkDeviceMemory(memory), C.VkDeviceSize(memoryOffset)))
	if result != Success {
		return NewVulkanError(result, "BindBufferMemory", "Vulkan buffer memory bind failed")
	}
	return nil
}

var vkMapMemoryFunc = func(device Device, memory DeviceMemory, offset, size DeviceSize, flags uint32, data *unsafe.Pointer) Result {
	return Result(C.vkMapMemory(C.VkDevice(device), C.VkDeviceMemory(memory), C.VkDeviceSize(offset), C.VkDeviceSize(size), C.VkMemoryMapFlags(flags), data))
}

// MapMemory maps device memory
func MapMemory(device Device, memory DeviceMemory, offset, size DeviceSize, flags uint32) (unsafe.Pointer, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if memory == nil {
		return nil, NewValidationError("memory", "cannot be nil")
	}

	allocationTrackerMu.RLock()
	allocSize, exists := allocationTracker[memory]
	allocationTrackerMu.RUnlock()

	if exists {
		if offset >= allocSize {
			return nil, NewValidationError("offset", "offset exceeds allocation size")
		}

		if size != DeviceSize(WholeSize) {
			if size == 0 {
				return nil, NewValidationError("size", "size must be greater than zero")
			}
			if offset+size > allocSize || offset+size < offset { // check for overflow
				return nil, NewValidationError("size", "offset plus size exceeds allocation size")
			}
		}
	} else if size == 0 {
		return nil, NewValidationError("size", "size must be greater than zero")
	}

	var data unsafe.Pointer
	result := vkMapMemoryFunc(device, memory, offset, size, flags, &data)
	if result != Success {
		return nil, NewVulkanError(result, "MapMemory", "Vulkan memory map failed")
	}
	return data, nil
}

// UnmapMemory unmaps device memory
func UnmapMemory(device Device, memory DeviceMemory) {
	if device == nil || memory == nil {
		return
	}
	C.vkUnmapMemory(C.VkDevice(device), C.VkDeviceMemory(memory))
}

// CreateImage creates an image
func CreateImage(device Device, createInfo *ImageCreateInfo) (Image, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cCreateInfo, err := buildCImageCreateInfo(createInfo, &pinner)
	if err != nil {
		return nil, err
	}

	var image C.VkImage
	result := Result(C.vkCreateImage(C.VkDevice(device), &cCreateInfo, nil, &image))
	if result != Success {
		return nil, NewVulkanError(result, "CreateImage", "Vulkan image creation failed")
	}

	trackResource("Image", unsafe.Pointer(image))
	return Image(image), nil
}

// DestroyImage destroys an image
func DestroyImage(device Device, image Image) {
	if device == nil || image == nil {
		return
	}
	untrackResource("Image", unsafe.Pointer(image))
	C.vkDestroyImage(C.VkDevice(device), C.VkImage(image), nil)
}

// GetImageMemoryRequirements gets image memory requirements
func GetImageMemoryRequirements(device Device, image Image) MemoryRequirements {
	if device == nil || image == nil {
		return MemoryRequirements{}
	}
	var cReqs C.VkMemoryRequirements
	C.vkGetImageMemoryRequirements(C.VkDevice(device), C.VkImage(image), &cReqs)

	return MemoryRequirements{
		Size:           DeviceSize(cReqs.size),
		Alignment:      DeviceSize(cReqs.alignment),
		MemoryTypeBits: uint32(cReqs.memoryTypeBits),
	}
}

// GetDeviceMemoryCommitment queries the current memory commitment of the device
func GetDeviceMemoryCommitment(device Device, memory DeviceMemory) DeviceSize {
	if device == nil || memory == nil {
		return 0
	}

	var cCommitment C.VkDeviceSize
	C.vkGetDeviceMemoryCommitment(C.VkDevice(device), C.VkDeviceMemory(memory), &cCommitment)

	return DeviceSize(cCommitment)
}

// BindImageMemory binds image memory
func BindImageMemory(device Device, image Image, memory DeviceMemory, memoryOffset DeviceSize) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if image == nil {
		return NewValidationError("image", "cannot be nil")
	}
	if memory == nil {
		return NewValidationError("memory", "cannot be nil")
	}

	result := Result(C.vkBindImageMemory(C.VkDevice(device), C.VkImage(image), C.VkDeviceMemory(memory), C.VkDeviceSize(memoryOffset)))
	if result != Success {
		return NewVulkanError(result, "BindImageMemory", "Vulkan image memory bind failed")
	}
	return nil
}

// FindMemoryType finds a suitable memory type
func FindMemoryType(memProperties PhysicalDeviceMemoryProperties, typeFilter uint32, properties MemoryPropertyFlags) (uint32, bool) {
	for i := uint32(0); i < memProperties.MemoryTypeCount; i++ {
		if (typeFilter&(1<<i)) != 0 && (memProperties.MemoryTypes[i].PropertyFlags&properties) == properties {
			return i, true
		}
	}
	return 0, false
}

// ============================================================================
// Memory Management Enhancements
// ============================================================================

// MappedMemoryRange describes a mapped memory range for flush/invalidate operations
type MappedMemoryRange struct {
	Memory DeviceMemory
	Offset DeviceSize
	Size   DeviceSize
}

// buildMappedMemoryRanges converts Go MappedMemoryRange to C VkMappedMemoryRange
func buildMappedMemoryRanges(memoryRanges []MappedMemoryRange) ([]C.VkMappedMemoryRange, error) {
	cRanges := make([]C.VkMappedMemoryRange, len(memoryRanges))
	for i, r := range memoryRanges {
		if r.Memory == nil {
			return nil, NewValidationError("Memory", "memory handle cannot be nil")
		}
		cRanges[i].sType = C.VK_STRUCTURE_TYPE_MAPPED_MEMORY_RANGE
		cRanges[i].pNext = nil
		cRanges[i].memory = C.VkDeviceMemory(r.Memory)
		cRanges[i].offset = C.VkDeviceSize(r.Offset)
		cRanges[i].size = C.VkDeviceSize(r.Size)
	}
	return cRanges, nil
}

// FlushMappedMemoryRanges flushes mapped memory ranges to make host writes visible to device
// This is required for non-coherent memory after the host writes to mapped memory
func FlushMappedMemoryRanges(device Device, memoryRanges []MappedMemoryRange) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if len(memoryRanges) == 0 {
		return nil
	}
	cRanges, err := buildMappedMemoryRanges(memoryRanges)
	if err != nil {
		return err
	}
	result := Result(C.vkFlushMappedMemoryRanges(C.VkDevice(device), C.uint32_t(len(cRanges)), &cRanges[0]))
	if result != Success {
		return NewVulkanError(result, "FlushMappedMemoryRanges", "Vulkan flush mapped memory ranges failed")
	}
	return nil
}

// InvalidateMappedMemoryRanges invalidates mapped memory ranges to make device writes visible to host
// This is required for non-coherent memory before the host reads from mapped memory
func InvalidateMappedMemoryRanges(device Device, memoryRanges []MappedMemoryRange) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if len(memoryRanges) == 0 {
		return nil
	}
	cRanges, err := buildMappedMemoryRanges(memoryRanges)
	if err != nil {
		return err
	}
	result := Result(C.vkInvalidateMappedMemoryRanges(C.VkDevice(device), C.uint32_t(len(cRanges)), &cRanges[0]))
	if result != Success {
		return NewVulkanError(result, "InvalidateMappedMemoryRanges", "Vulkan invalidate mapped memory ranges failed")
	}
	return nil
}

// MemoryUsage represents common memory usage patterns for automatic memory type selection
type MemoryUsage int

const (
	// MemoryUsageGPUOnly - Memory that is only accessible by the GPU (fastest for GPU operations)
	MemoryUsageGPUOnly MemoryUsage = iota
	// MemoryUsageCPUOnly - Memory that is only accessible by the CPU (for staging)
	MemoryUsageCPUOnly
	// MemoryUsageCPUToGPU - Memory for CPU-to-GPU data transfer (upload)
	MemoryUsageCPUToGPU
	// MemoryUsageGPUToCPU - Memory for GPU-to-CPU data transfer (readback)
	MemoryUsageGPUToCPU
)

// FindMemoryTypeForUsage finds a suitable memory type based on common usage patterns
// This provides automatic memory type selection for common use cases
func FindMemoryTypeForUsage(memProperties PhysicalDeviceMemoryProperties, typeFilter uint32, usage MemoryUsage) (uint32, bool) {
	var requiredFlags MemoryPropertyFlags
	var preferredFlags MemoryPropertyFlags

	switch usage {
	case MemoryUsageGPUOnly:
		// Device local memory for GPU-only access (textures, GPU-only buffers)
		requiredFlags = MemoryPropertyDeviceLocalBit
		preferredFlags = 0
	case MemoryUsageCPUOnly:
		// Host visible + coherent for CPU-only staging buffers
		requiredFlags = MemoryPropertyHostVisibleBit | MemoryPropertyHostCoherentBit
		preferredFlags = 0
	case MemoryUsageCPUToGPU:
		// Host visible + coherent, prefer device local for unified memory architectures
		requiredFlags = MemoryPropertyHostVisibleBit | MemoryPropertyHostCoherentBit
		preferredFlags = MemoryPropertyDeviceLocalBit
	case MemoryUsageGPUToCPU:
		// Host visible + cached for efficient readback
		requiredFlags = MemoryPropertyHostVisibleBit
		preferredFlags = MemoryPropertyHostCachedBit
	default:
		return 0, false
	}

	// First try to find memory with both required and preferred flags
	if preferredFlags != 0 {
		for i := uint32(0); i < memProperties.MemoryTypeCount; i++ {
			flags := memProperties.MemoryTypes[i].PropertyFlags
			if (typeFilter&(1<<i)) != 0 && (flags&(requiredFlags|preferredFlags)) == (requiredFlags|preferredFlags) {
				return i, true
			}
		}
	}

	// Fall back to just required flags
	for i := uint32(0); i < memProperties.MemoryTypeCount; i++ {
		if (typeFilter&(1<<i)) != 0 && (memProperties.MemoryTypes[i].PropertyFlags&requiredFlags) == requiredFlags {
			return i, true
		}
	}

	return 0, false
}

// StagingBuffer represents a staging buffer for host-to-device transfers
type StagingBuffer struct {
	Buffer Buffer
	Memory DeviceMemory
	Size   DeviceSize
	Data   unsafe.Pointer // Mapped pointer (nil if not mapped)
}

// CreateStagingBuffer creates a staging buffer for host-to-device transfers
// The buffer is created with TRANSFER_SRC usage and host-visible, coherent memory
func CreateStagingBuffer(device Device, physicalDevice PhysicalDevice, size DeviceSize) (*StagingBuffer, error) {
	// Input validation
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if physicalDevice == nil {
		return nil, NewValidationError("physicalDevice", "cannot be nil")
	}
	if size == 0 {
		return nil, NewValidationError("size", "cannot be zero")
	}

	// Create the staging buffer
	buffer, err := CreateBuffer(device, &BufferCreateInfo{
		Size:        size,
		Usage:       BufferUsageTransferSrcBit,
		SharingMode: SharingModeExclusive,
	})
	if err != nil {
		return nil, err
	}

	// Get memory requirements
	memReqs := GetBufferMemoryRequirements(device, buffer)

	// Find suitable memory type
	memProps := GetPhysicalDeviceMemoryProperties(physicalDevice)
	memTypeIndex, found := FindMemoryTypeForUsage(memProps, memReqs.MemoryTypeBits, MemoryUsageCPUToGPU)
	if !found {
		DestroyBuffer(device, buffer)
		return nil, NewValidationError("memory", "no suitable memory type found for staging buffer")
	}

	// Allocate memory
	memory, err := AllocateMemory(device, &MemoryAllocateInfo{
		AllocationSize:  memReqs.Size,
		MemoryTypeIndex: memTypeIndex,
	})
	if err != nil {
		DestroyBuffer(device, buffer)
		return nil, err
	}

	// Bind memory to buffer
	err = BindBufferMemory(device, buffer, memory, 0)
	if err != nil {
		FreeMemory(device, memory)
		DestroyBuffer(device, buffer)
		return nil, err
	}

	// Map the memory for easy access
	data, err := MapMemory(device, memory, 0, size, 0)
	if err != nil {
		FreeMemory(device, memory)
		DestroyBuffer(device, buffer)
		return nil, err
	}

	return &StagingBuffer{
		Buffer: buffer,
		Memory: memory,
		Size:   size,
		Data:   data,
	}, nil
}

// DestroyStagingBuffer destroys a staging buffer and frees its memory
func DestroyStagingBuffer(device Device, stagingBuffer *StagingBuffer) {
	if device == nil || stagingBuffer == nil {
		return
	}

	if stagingBuffer.Data != nil {
		UnmapMemory(device, stagingBuffer.Memory)
	}
	if stagingBuffer.Memory != nil {
		FreeMemory(device, stagingBuffer.Memory)
	}
	if stagingBuffer.Buffer != nil {
		DestroyBuffer(device, stagingBuffer.Buffer)
	}

	// Clear the handles so that neither a second call nor a later copy can use
	// the destroyed objects.
	*stagingBuffer = StagingBuffer{}
}

// CopyDataToStagingBuffer copies data to a staging buffer
func CopyDataToStagingBuffer(stagingBuffer *StagingBuffer, data []byte) error {
	if stagingBuffer == nil {
		return NewValidationError("stagingBuffer", "cannot be nil")
	}
	if stagingBuffer.Data == nil {
		return NewValidationError("stagingBuffer.Data", "buffer is not mapped")
	}
	if len(data) == 0 {
		return nil // Nothing to copy
	}
	if DeviceSize(len(data)) > stagingBuffer.Size {
		return NewValidationError("data", "data size exceeds staging buffer size")
	}
	// Copy data to the mapped memory
	dest := unsafe.Slice((*byte)(stagingBuffer.Data), len(data))
	copy(dest, data)
	return nil
}

// DefaultMemoryAlignment is the default alignment for memory pool allocations
const DefaultMemoryAlignment DeviceSize = 256

// MemoryPool represents a simple memory pool for efficient allocations.
// It is safe for concurrent use by multiple goroutines.
type MemoryPool struct {
	Device          Device
	Memory          DeviceMemory
	Size            DeviceSize
	MemoryTypeIndex uint32
	Offset          DeviceSize // Current allocation offset
	Alignment       DeviceSize // Minimum allocation alignment
	mu              sync.Mutex // Protects Offset, Memory and destroyed
	destroyed       bool
}

// isPowerOfTwo checks if a value is a power of two
func isPowerOfTwo(n DeviceSize) bool {
	return n > 0 && (n&(n-1)) == 0
}

// CreateMemoryPool creates a memory pool for efficient sub-allocations
func CreateMemoryPool(device Device, size DeviceSize, memoryTypeIndex uint32, alignment DeviceSize) (*MemoryPool, error) {
	// Input validation
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if size == 0 {
		return nil, NewValidationError("size", "cannot be zero")
	}
	if alignment == 0 {
		alignment = DefaultMemoryAlignment
	}
	if !isPowerOfTwo(alignment) {
		return nil, NewValidationError("alignment", "must be a power of two")
	}

	// Allocate the pool memory
	memory, err := AllocateMemory(device, &MemoryAllocateInfo{
		AllocationSize:  size,
		MemoryTypeIndex: memoryTypeIndex,
	})
	if err != nil {
		return nil, err
	}

	return &MemoryPool{
		Device:          device,
		Memory:          memory,
		Size:            size,
		MemoryTypeIndex: memoryTypeIndex,
		Offset:          0,
		Alignment:       alignment,
	}, nil
}

// Allocate allocates memory from the pool
// Returns the offset within the pool memory, or an error if there's not enough space.
// This method is safe for concurrent use.
func (pool *MemoryPool) Allocate(size DeviceSize, alignment DeviceSize) (DeviceSize, error) {
	if pool == nil {
		return 0, NewValidationError("pool", "cannot be nil")
	}
	if size == 0 {
		return 0, NewValidationError("size", "cannot be zero")
	}

	// Use pool's default alignment if not specified
	if alignment == 0 {
		alignment = pool.Alignment
	}
	if !isPowerOfTwo(alignment) {
		return 0, NewValidationError("alignment", "must be a power of two")
	}

	pool.mu.Lock()
	defer pool.mu.Unlock()

	if pool.destroyed {
		return 0, NewValidationError("pool", "has been destroyed")
	}

	// Align the current offset and check that the allocation fits. The checks
	// are written so that they cannot overflow.
	alignedOffset := (pool.Offset + alignment - 1) & ^(alignment - 1)
	if alignedOffset < pool.Offset || alignedOffset > pool.Size || size > pool.Size-alignedOffset {
		return 0, NewValidationError("size", "not enough space in memory pool")
	}

	// Update the pool offset
	pool.Offset = alignedOffset + size

	return alignedOffset, nil
}

// Reset resets the pool for reuse (does not free memory).
// This method is safe for concurrent use.
func (pool *MemoryPool) Reset() {
	if pool != nil {
		pool.mu.Lock()
		pool.Offset = 0
		pool.mu.Unlock()
	}
}

// Destroy destroys the memory pool and frees its memory
func (pool *MemoryPool) Destroy() {
	if pool == nil {
		return
	}
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if pool.Device != nil && pool.Memory != nil {
		FreeMemory(pool.Device, pool.Memory)
		pool.Memory = nil
		pool.destroyed = true
	}
}
