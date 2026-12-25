package vulkan

/*
#include <vulkan/vulkan.h>
#include "video_av1_compat.h"
#include <stdlib.h>
#include <string.h>

// Std header version descriptors required by VkVideoSessionCreateInfoKHR.
static VkExtensionProperties make_std_header(const char* name, uint32_t version) {
    VkExtensionProperties p;
    memset(&p, 0, sizeof(p));
    strncpy(p.extensionName, name, VK_MAX_EXTENSION_NAME_SIZE - 1);
    p.specVersion = version;
    return p;
}
static VkExtensionProperties stdHeaderH264Decode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_H264_DECODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_H264_DECODE_SPEC_VERSION);
}
static VkExtensionProperties stdHeaderH265Decode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_H265_DECODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_H265_DECODE_SPEC_VERSION);
}
static VkExtensionProperties stdHeaderH264Encode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_H264_ENCODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_H264_ENCODE_SPEC_VERSION);
}
static VkExtensionProperties stdHeaderH265Encode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_H265_ENCODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_H265_ENCODE_SPEC_VERSION);
}
static VkExtensionProperties stdHeaderAV1Decode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_AV1_DECODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_AV1_DECODE_SPEC_VERSION);
}
static VkExtensionProperties stdHeaderAV1Encode(void) {
    return make_std_header(VK_STD_VULKAN_VIDEO_CODEC_AV1_ENCODE_EXTENSION_NAME, VK_STD_VULKAN_VIDEO_CODEC_AV1_ENCODE_SPEC_VERSION);
}

// Function pointers for video KHR extension functions
// These need to be loaded dynamically at runtime.
//
// IMPORTANT: These are global static pointers. The Go loaders serialize writes with a
// mutex, but the wrappers read them without locking, so loading must have succeeded
// before any concurrent video API usage.
//
// NOTE: Only one Vulkan instance/device with video support is supported at a time.
// Per-device function pointers are not currently supported.
static PFN_vkGetPhysicalDeviceVideoCapabilitiesKHR pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR = NULL;
static PFN_vkCreateVideoSessionKHR pfn_vkCreateVideoSessionKHR = NULL;
static PFN_vkDestroyVideoSessionKHR pfn_vkDestroyVideoSessionKHR = NULL;
static PFN_vkGetVideoSessionMemoryRequirementsKHR pfn_vkGetVideoSessionMemoryRequirementsKHR = NULL;
static PFN_vkBindVideoSessionMemoryKHR pfn_vkBindVideoSessionMemoryKHR = NULL;
static PFN_vkCreateVideoSessionParametersKHR pfn_vkCreateVideoSessionParametersKHR = NULL;
static PFN_vkDestroyVideoSessionParametersKHR pfn_vkDestroyVideoSessionParametersKHR = NULL;
static PFN_vkCmdBeginVideoCodingKHR pfn_vkCmdBeginVideoCodingKHR = NULL;
static PFN_vkCmdEndVideoCodingKHR pfn_vkCmdEndVideoCodingKHR = NULL;
static PFN_vkCmdControlVideoCodingKHR pfn_vkCmdControlVideoCodingKHR = NULL;
static PFN_vkCmdDecodeVideoKHR pfn_vkCmdDecodeVideoKHR = NULL;
static PFN_vkCmdEncodeVideoKHR pfn_vkCmdEncodeVideoKHR = NULL;

// Helper functions to load extension functions
static int loadVideoInstanceFunctions(VkInstance instance) {
    if (instance == VK_NULL_HANDLE) {
        return 0;
    }
    pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR = (PFN_vkGetPhysicalDeviceVideoCapabilitiesKHR)
        vkGetInstanceProcAddr(instance, "vkGetPhysicalDeviceVideoCapabilitiesKHR");
    return pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR != NULL;
}

static int loadVideoDeviceFunctions(VkDevice device) {
    if (device == VK_NULL_HANDLE) {
        return 0;
    }
    pfn_vkCreateVideoSessionKHR = (PFN_vkCreateVideoSessionKHR)
        vkGetDeviceProcAddr(device, "vkCreateVideoSessionKHR");
    pfn_vkDestroyVideoSessionKHR = (PFN_vkDestroyVideoSessionKHR)
        vkGetDeviceProcAddr(device, "vkDestroyVideoSessionKHR");
    pfn_vkGetVideoSessionMemoryRequirementsKHR = (PFN_vkGetVideoSessionMemoryRequirementsKHR)
        vkGetDeviceProcAddr(device, "vkGetVideoSessionMemoryRequirementsKHR");
    pfn_vkBindVideoSessionMemoryKHR = (PFN_vkBindVideoSessionMemoryKHR)
        vkGetDeviceProcAddr(device, "vkBindVideoSessionMemoryKHR");
    pfn_vkCreateVideoSessionParametersKHR = (PFN_vkCreateVideoSessionParametersKHR)
        vkGetDeviceProcAddr(device, "vkCreateVideoSessionParametersKHR");
    pfn_vkDestroyVideoSessionParametersKHR = (PFN_vkDestroyVideoSessionParametersKHR)
        vkGetDeviceProcAddr(device, "vkDestroyVideoSessionParametersKHR");
    pfn_vkCmdBeginVideoCodingKHR = (PFN_vkCmdBeginVideoCodingKHR)
        vkGetDeviceProcAddr(device, "vkCmdBeginVideoCodingKHR");
    pfn_vkCmdEndVideoCodingKHR = (PFN_vkCmdEndVideoCodingKHR)
        vkGetDeviceProcAddr(device, "vkCmdEndVideoCodingKHR");
    pfn_vkCmdControlVideoCodingKHR = (PFN_vkCmdControlVideoCodingKHR)
        vkGetDeviceProcAddr(device, "vkCmdControlVideoCodingKHR");
    pfn_vkCmdDecodeVideoKHR = (PFN_vkCmdDecodeVideoKHR)
        vkGetDeviceProcAddr(device, "vkCmdDecodeVideoKHR");
    pfn_vkCmdEncodeVideoKHR = (PFN_vkCmdEncodeVideoKHR)
        vkGetDeviceProcAddr(device, "vkCmdEncodeVideoKHR");

    // The base functions are mandatory. Decode and encode come from separate
    // extensions, so a device may legitimately support only one of them.
    return pfn_vkCreateVideoSessionKHR != NULL &&
           pfn_vkDestroyVideoSessionKHR != NULL &&
           pfn_vkGetVideoSessionMemoryRequirementsKHR != NULL &&
           pfn_vkBindVideoSessionMemoryKHR != NULL &&
           pfn_vkCreateVideoSessionParametersKHR != NULL &&
           pfn_vkDestroyVideoSessionParametersKHR != NULL &&
           pfn_vkCmdBeginVideoCodingKHR != NULL &&
           pfn_vkCmdEndVideoCodingKHR != NULL &&
           pfn_vkCmdControlVideoCodingKHR != NULL &&
           (pfn_vkCmdDecodeVideoKHR != NULL || pfn_vkCmdEncodeVideoKHR != NULL);
}

static void unloadVideoInstancePointers(void) {
    pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR = NULL;
}

static void unloadVideoDevicePointers(void) {
    pfn_vkCreateVideoSessionKHR = NULL;
    pfn_vkDestroyVideoSessionKHR = NULL;
    pfn_vkGetVideoSessionMemoryRequirementsKHR = NULL;
    pfn_vkBindVideoSessionMemoryKHR = NULL;
    pfn_vkCreateVideoSessionParametersKHR = NULL;
    pfn_vkDestroyVideoSessionParametersKHR = NULL;
    pfn_vkCmdBeginVideoCodingKHR = NULL;
    pfn_vkCmdEndVideoCodingKHR = NULL;
    pfn_vkCmdControlVideoCodingKHR = NULL;
    pfn_vkCmdDecodeVideoKHR = NULL;
    pfn_vkCmdEncodeVideoKHR = NULL;
}

// Wrapper functions that use the dynamically loaded function pointers
static VkResult call_vkGetPhysicalDeviceVideoCapabilitiesKHR(
    VkPhysicalDevice physicalDevice,
    const VkVideoProfileInfoKHR* pVideoProfile,
    VkVideoCapabilitiesKHR* pCapabilities) {
    if (pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn_vkGetPhysicalDeviceVideoCapabilitiesKHR(physicalDevice, pVideoProfile, pCapabilities);
}

static VkResult call_vkCreateVideoSessionKHR(
    VkDevice device,
    const VkVideoSessionCreateInfoKHR* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkVideoSessionKHR* pVideoSession) {
    if (pfn_vkCreateVideoSessionKHR == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn_vkCreateVideoSessionKHR(device, pCreateInfo, pAllocator, pVideoSession);
}

static void call_vkDestroyVideoSessionKHR(
    VkDevice device,
    VkVideoSessionKHR videoSession,
    const VkAllocationCallbacks* pAllocator) {
    if (pfn_vkDestroyVideoSessionKHR != NULL) {
        pfn_vkDestroyVideoSessionKHR(device, videoSession, pAllocator);
    }
}

static VkResult call_vkGetVideoSessionMemoryRequirementsKHR(
    VkDevice device,
    VkVideoSessionKHR videoSession,
    uint32_t* pMemoryRequirementsCount,
    VkVideoSessionMemoryRequirementsKHR* pMemoryRequirements) {
    if (pfn_vkGetVideoSessionMemoryRequirementsKHR == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn_vkGetVideoSessionMemoryRequirementsKHR(device, videoSession, pMemoryRequirementsCount, pMemoryRequirements);
}

static VkResult call_vkBindVideoSessionMemoryKHR(
    VkDevice device,
    VkVideoSessionKHR videoSession,
    uint32_t bindSessionMemoryInfoCount,
    const VkBindVideoSessionMemoryInfoKHR* pBindSessionMemoryInfos) {
    if (pfn_vkBindVideoSessionMemoryKHR == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn_vkBindVideoSessionMemoryKHR(device, videoSession, bindSessionMemoryInfoCount, pBindSessionMemoryInfos);
}

static VkResult call_vkCreateVideoSessionParametersKHR(
    VkDevice device,
    const VkVideoSessionParametersCreateInfoKHR* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkVideoSessionParametersKHR* pVideoSessionParameters) {
    if (pfn_vkCreateVideoSessionParametersKHR == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn_vkCreateVideoSessionParametersKHR(device, pCreateInfo, pAllocator, pVideoSessionParameters);
}

static void call_vkDestroyVideoSessionParametersKHR(
    VkDevice device,
    VkVideoSessionParametersKHR videoSessionParameters,
    const VkAllocationCallbacks* pAllocator) {
    if (pfn_vkDestroyVideoSessionParametersKHR != NULL) {
        pfn_vkDestroyVideoSessionParametersKHR(device, videoSessionParameters, pAllocator);
    }
}

// Command buffer wrapper functions return 1 on success, 0 if function pointer is NULL.
// Callers should check return value to detect if LoadVideoDeviceFunctions was not called.
static int call_vkCmdBeginVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoBeginCodingInfoKHR* pBeginInfo) {
    if (pfn_vkCmdBeginVideoCodingKHR == NULL) {
        return 0;
    }
    pfn_vkCmdBeginVideoCodingKHR(commandBuffer, pBeginInfo);
    return 1;
}

static int call_vkCmdEndVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoEndCodingInfoKHR* pEndCodingInfo) {
    if (pfn_vkCmdEndVideoCodingKHR == NULL) {
        return 0;
    }
    pfn_vkCmdEndVideoCodingKHR(commandBuffer, pEndCodingInfo);
    return 1;
}

static int call_vkCmdControlVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoCodingControlInfoKHR* pCodingControlInfo) {
    if (pfn_vkCmdControlVideoCodingKHR == NULL) {
        return 0;
    }
    pfn_vkCmdControlVideoCodingKHR(commandBuffer, pCodingControlInfo);
    return 1;
}

static int call_vkCmdDecodeVideoKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoDecodeInfoKHR* pDecodeInfo) {
    if (pfn_vkCmdDecodeVideoKHR == NULL) {
        return 0;
    }
    pfn_vkCmdDecodeVideoKHR(commandBuffer, pDecodeInfo);
    return 1;
}

static int call_vkCmdEncodeVideoKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoEncodeInfoKHR* pEncodeInfo) {
    if (pfn_vkCmdEncodeVideoKHR == NULL) {
        return 0;
    }
    pfn_vkCmdEncodeVideoKHR(commandBuffer, pEncodeInfo);
    return 1;
}
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

// The video function pointers are process-wide C globals. The mutex guards
// loading and unloading them; videoInstance and videoDevice name the handle
// they were loaded from, or are nil when nothing is loaded.
var (
	videoFuncsMu  sync.Mutex
	videoInstance Instance
	videoDevice   Device
)

// Video codec extension name constants
const (
	// H.264 (AVC) extensions
	ExtensionNameVideoDecodeH264 = "VK_KHR_video_decode_h264"
	ExtensionNameVideoEncodeH264 = "VK_KHR_video_encode_h264"

	// H.265 (HEVC) extensions
	ExtensionNameVideoDecodeH265 = "VK_KHR_video_decode_h265"
	ExtensionNameVideoEncodeH265 = "VK_KHR_video_encode_h265"

	// AV1 extensions
	ExtensionNameVideoDecodeAV1 = "VK_KHR_video_decode_av1"
	ExtensionNameVideoEncodeAV1 = "VK_KHR_video_encode_av1"

	// Base video extensions
	ExtensionNameVideoQueue        = "VK_KHR_video_queue"
	ExtensionNameVideoDecodeQueue  = "VK_KHR_video_decode_queue"
	ExtensionNameVideoEncodeQueue  = "VK_KHR_video_encode_queue"
	ExtensionNameVideoMaintenance1 = "VK_KHR_video_maintenance1"
)

// VideoCodecOperationFlags represents video codec operations
type VideoCodecOperationFlags uint32

const (
	VideoCodecOperationNone          VideoCodecOperationFlags = 0
	VideoCodecOperationDecodeH264Bit VideoCodecOperationFlags = 0x00000001
	VideoCodecOperationDecodeH265Bit VideoCodecOperationFlags = 0x00000002
	VideoCodecOperationDecodeAV1Bit  VideoCodecOperationFlags = 0x00000004
	VideoCodecOperationEncodeH264Bit VideoCodecOperationFlags = 0x00010000
	VideoCodecOperationEncodeH265Bit VideoCodecOperationFlags = 0x00020000
	VideoCodecOperationEncodeAV1Bit  VideoCodecOperationFlags = 0x00040000
)

// VideoChromaSubsampling represents video chroma subsampling formats
type VideoChromaSubsampling uint32

const (
	VideoChromaSubsamplingInvalid    VideoChromaSubsampling = 0
	VideoChromaSubsamplingMonochrome VideoChromaSubsampling = 0x00000001
	VideoChromaSubsampling420        VideoChromaSubsampling = 0x00000002
	VideoChromaSubsampling422        VideoChromaSubsampling = 0x00000004
	VideoChromaSubsampling444        VideoChromaSubsampling = 0x00000008
)

// VideoComponentBitDepth represents video component bit depths
type VideoComponentBitDepth uint32

const (
	VideoComponentBitDepthInvalid VideoComponentBitDepth = 0
	VideoComponentBitDepth8       VideoComponentBitDepth = 0x00000001
	VideoComponentBitDepth10      VideoComponentBitDepth = 0x00000004
	VideoComponentBitDepth12      VideoComponentBitDepth = 0x00000010
)

// VideoDecodeH264PictureLayoutFlags represents H.264 decode picture layouts
type VideoDecodeH264PictureLayoutFlags uint32

const (
	VideoDecodeH264PictureLayoutProgressive                VideoDecodeH264PictureLayoutFlags = 0
	VideoDecodeH264PictureLayoutInterlacedInterleavedLines VideoDecodeH264PictureLayoutFlags = 0x00000001
	VideoDecodeH264PictureLayoutInterlacedSeparatePlanes   VideoDecodeH264PictureLayoutFlags = 0x00000002
)

// VideoDecodeH264ProfileInfo is the codec-specific profile for H.264 decode
// (VkVideoDecodeH264ProfileInfoKHR).
type VideoDecodeH264ProfileInfo struct {
	StdProfileIdc H264Profile
	PictureLayout VideoDecodeH264PictureLayoutFlags
}

// VideoDecodeH265ProfileInfo is the codec-specific profile for H.265 decode
// (VkVideoDecodeH265ProfileInfoKHR).
type VideoDecodeH265ProfileInfo struct {
	StdProfileIdc H265Profile
}

// VideoEncodeH264ProfileInfo is the codec-specific profile for H.264 encode
// (VkVideoEncodeH264ProfileInfoKHR).
type VideoEncodeH264ProfileInfo struct {
	StdProfileIdc H264Profile
}

// VideoEncodeH265ProfileInfo is the codec-specific profile for H.265 encode
// (VkVideoEncodeH265ProfileInfoKHR).
type VideoEncodeH265ProfileInfo struct {
	StdProfileIdc H265Profile
}

// VideoDecodeAV1ProfileInfo is the codec-specific profile for AV1 decode
// (VkVideoDecodeAV1ProfileInfoKHR). FilmGrainSupport must be set to decode
// pictures with film grain applied by the decoder.
type VideoDecodeAV1ProfileInfo struct {
	StdProfile       AV1Profile
	FilmGrainSupport bool
}

// VideoEncodeAV1ProfileInfo is the codec-specific profile for AV1 encode
// (VkVideoEncodeAV1ProfileInfoKHR).
type VideoEncodeAV1ProfileInfo struct {
	StdProfile AV1Profile
}

// VideoProfileInfo describes a video profile.
//
// The Vulkan spec requires every VkVideoProfileInfoKHR to chain a
// codec-specific profile struct matching VideoCodecOperation. Set the
// matching codec field (e.g. DecodeH264 for VideoCodecOperationDecodeH264Bit)
// to control it; when left nil a documented default is chained instead
// (H.264: High profile, progressive layout; H.265 and AV1: Main profile).
type VideoProfileInfo struct {
	VideoCodecOperation VideoCodecOperationFlags
	ChromaSubsampling   VideoChromaSubsampling
	LumaBitDepth        VideoComponentBitDepth
	ChromaBitDepth      VideoComponentBitDepth

	// Codec-specific profile information; only the field matching
	// VideoCodecOperation is used.
	DecodeH264 *VideoDecodeH264ProfileInfo
	DecodeH265 *VideoDecodeH265ProfileInfo
	DecodeAV1  *VideoDecodeAV1ProfileInfo
	EncodeH264 *VideoEncodeH264ProfileInfo
	EncodeH265 *VideoEncodeH265ProfileInfo
	EncodeAV1  *VideoEncodeAV1ProfileInfo
}

// buildCVideoProfile fills cProfile from profile and chains the mandatory
// codec-specific profile struct (allocated on the Go heap and pinned into
// pinner, which must outlive the C call). Returns an error for codec
// operations it does not know.
func buildCVideoProfile(profile *VideoProfileInfo, pinner *runtime.Pinner, cProfile *C.VkVideoProfileInfoKHR) error {
	cProfile.sType = C.VK_STRUCTURE_TYPE_VIDEO_PROFILE_INFO_KHR
	cProfile.pNext = nil
	cProfile.videoCodecOperation = C.VkVideoCodecOperationFlagBitsKHR(profile.VideoCodecOperation)
	cProfile.chromaSubsampling = C.VkVideoChromaSubsamplingFlagsKHR(profile.ChromaSubsampling)
	cProfile.lumaBitDepth = C.VkVideoComponentBitDepthFlagsKHR(profile.LumaBitDepth)
	cProfile.chromaBitDepth = C.VkVideoComponentBitDepthFlagsKHR(profile.ChromaBitDepth)

	switch profile.VideoCodecOperation {
	case VideoCodecOperationDecodeH264Bit:
		info := profile.DecodeH264
		if info == nil {
			info = &VideoDecodeH264ProfileInfo{StdProfileIdc: H264ProfileHigh, PictureLayout: VideoDecodeH264PictureLayoutProgressive}
		}
		cCodec := new(C.VkVideoDecodeH264ProfileInfoKHR)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_PROFILE_INFO_KHR
		cCodec.pNext = nil
		cCodec.stdProfileIdc = C.StdVideoH264ProfileIdc(info.StdProfileIdc)
		cCodec.pictureLayout = C.VkVideoDecodeH264PictureLayoutFlagBitsKHR(info.PictureLayout)
		pinner.Pin(cCodec)
		cProfile.pNext = unsafe.Pointer(cCodec)

	case VideoCodecOperationDecodeH265Bit:
		info := profile.DecodeH265
		if info == nil {
			info = &VideoDecodeH265ProfileInfo{StdProfileIdc: H265ProfileMain}
		}
		cCodec := new(C.VkVideoDecodeH265ProfileInfoKHR)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_PROFILE_INFO_KHR
		cCodec.pNext = nil
		cCodec.stdProfileIdc = C.StdVideoH265ProfileIdc(info.StdProfileIdc)
		pinner.Pin(cCodec)
		cProfile.pNext = unsafe.Pointer(cCodec)

	case VideoCodecOperationEncodeH264Bit:
		info := profile.EncodeH264
		if info == nil {
			info = &VideoEncodeH264ProfileInfo{StdProfileIdc: H264ProfileHigh}
		}
		cCodec := new(C.VkVideoEncodeH264ProfileInfoKHR)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_PROFILE_INFO_KHR
		cCodec.pNext = nil
		cCodec.stdProfileIdc = C.StdVideoH264ProfileIdc(info.StdProfileIdc)
		pinner.Pin(cCodec)
		cProfile.pNext = unsafe.Pointer(cCodec)

	case VideoCodecOperationEncodeH265Bit:
		info := profile.EncodeH265
		if info == nil {
			info = &VideoEncodeH265ProfileInfo{StdProfileIdc: H265ProfileMain}
		}
		cCodec := new(C.VkVideoEncodeH265ProfileInfoKHR)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_PROFILE_INFO_KHR
		cCodec.pNext = nil
		cCodec.stdProfileIdc = C.StdVideoH265ProfileIdc(info.StdProfileIdc)
		pinner.Pin(cCodec)
		cProfile.pNext = unsafe.Pointer(cCodec)

	case VideoCodecOperationDecodeAV1Bit:
		info := profile.DecodeAV1
		if info == nil {
			info = &VideoDecodeAV1ProfileInfo{StdProfile: AV1ProfileMain}
		}
		cCodec := newPinned[C.VkVideoDecodeAV1ProfileInfoKHR](pinner)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_AV1_PROFILE_INFO_KHR
		cCodec.stdProfile = C.StdVideoAV1Profile(info.StdProfile)
		cCodec.filmGrainSupport = boolToVkBool32(info.FilmGrainSupport)
		cProfile.pNext = unsafe.Pointer(cCodec)

	case VideoCodecOperationEncodeAV1Bit:
		info := profile.EncodeAV1
		if info == nil {
			info = &VideoEncodeAV1ProfileInfo{StdProfile: AV1ProfileMain}
		}
		cCodec := newPinned[C.VkVideoEncodeAV1ProfileInfoKHR](pinner)
		cCodec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_PROFILE_INFO_KHR
		cCodec.stdProfile = C.StdVideoAV1Profile(info.StdProfile)
		cProfile.pNext = unsafe.Pointer(cCodec)

	default:
		return NewValidationError("VideoCodecOperation", "must be a single known codec operation")
	}

	return nil
}

// buildCVideoProfileList returns a pinned profile list, for images, buffers and
// queries that are used with video sessions of these profiles.
func buildCVideoProfileList(profiles []VideoProfileInfo, pinner *runtime.Pinner) (unsafe.Pointer, error) {
	cProfiles := make([]C.VkVideoProfileInfoKHR, len(profiles))
	pinner.Pin(&cProfiles[0])
	for i := range profiles {
		if err := buildCVideoProfile(&profiles[i], pinner, &cProfiles[i]); err != nil {
			return nil, err
		}
	}
	cList := newPinned[C.VkVideoProfileListInfoKHR](pinner)
	cList.sType = C.VK_STRUCTURE_TYPE_VIDEO_PROFILE_LIST_INFO_KHR
	cList.profileCount = C.uint32_t(len(cProfiles))
	cList.pProfiles = &cProfiles[0]
	return unsafe.Pointer(cList), nil
}

// stdHeaderVersionFor returns the codec Std header version descriptor that
// VkVideoSessionCreateInfoKHR.pStdHeaderVersion requires.
func stdHeaderVersionFor(op VideoCodecOperationFlags) (*C.VkExtensionProperties, error) {
	props := new(C.VkExtensionProperties)
	switch op {
	case VideoCodecOperationDecodeH264Bit:
		*props = C.stdHeaderH264Decode()
	case VideoCodecOperationDecodeH265Bit:
		*props = C.stdHeaderH265Decode()
	case VideoCodecOperationEncodeH264Bit:
		*props = C.stdHeaderH264Encode()
	case VideoCodecOperationEncodeH265Bit:
		*props = C.stdHeaderH265Encode()
	case VideoCodecOperationDecodeAV1Bit:
		*props = C.stdHeaderAV1Decode()
	case VideoCodecOperationEncodeAV1Bit:
		*props = C.stdHeaderAV1Encode()
	default:
		return nil, NewValidationError("VideoCodecOperation", "unsupported codec operation for video session creation")
	}
	return props, nil
}

// VideoDecodeCapabilityFlags represents video decode capability flags
type VideoDecodeCapabilityFlags uint32

const (
	VideoDecodeCapabilityDpbAndOutputCoincideBit VideoDecodeCapabilityFlags = 0x00000001
	VideoDecodeCapabilityDpbAndOutputDistinctBit VideoDecodeCapabilityFlags = 0x00000002
)

// VideoDecodeCapabilities holds the decode-specific capabilities
// (VkVideoDecodeCapabilitiesKHR).
type VideoDecodeCapabilities struct {
	Flags VideoDecodeCapabilityFlags
}

// VideoDecodeH264Capabilities holds H.264 decode capabilities
// (VkVideoDecodeH264CapabilitiesKHR).
type VideoDecodeH264Capabilities struct {
	MaxLevelIdc            int32
	FieldOffsetGranularity Offset2D
}

// VideoDecodeH265Capabilities holds H.265 decode capabilities
// (VkVideoDecodeH265CapabilitiesKHR).
type VideoDecodeH265Capabilities struct {
	MaxLevelIdc int32
}

// VideoDecodeAV1Capabilities holds AV1 decode capabilities
// (VkVideoDecodeAV1CapabilitiesKHR).
type VideoDecodeAV1Capabilities struct {
	MaxLevel AV1Level
}

// VideoEncodeCapabilityFlags represents video encode capability flags
// (VkVideoEncodeCapabilityFlagsKHR).
type VideoEncodeCapabilityFlags uint32

const (
	VideoEncodeCapabilityPrecedingExternallyEncodedBytesBit           VideoEncodeCapabilityFlags = 0x00000001
	VideoEncodeCapabilityInsufficientBitstreamBufferRangeDetectionBit VideoEncodeCapabilityFlags = 0x00000002
)

// VideoEncodeFeedbackFlags represents video encode feedback query flags
// (VkVideoEncodeFeedbackFlagsKHR).
type VideoEncodeFeedbackFlags uint32

const (
	VideoEncodeFeedbackBitstreamBufferOffsetBit VideoEncodeFeedbackFlags = 0x00000001
	VideoEncodeFeedbackBitstreamBytesWrittenBit VideoEncodeFeedbackFlags = 0x00000002
	VideoEncodeFeedbackBitstreamHasOverridesBit VideoEncodeFeedbackFlags = 0x00000004
)

// VideoEncodeCapabilities holds the encode-specific capabilities
// (VkVideoEncodeCapabilitiesKHR).
type VideoEncodeCapabilities struct {
	Flags                         VideoEncodeCapabilityFlags
	RateControlModes              VideoEncodeRateControlMode
	MaxRateControlLayers          uint32
	MaxBitrate                    uint64
	MaxQualityLevels              uint32
	EncodeInputPictureGranularity Extent2D
	SupportedEncodeFeedbackFlags  VideoEncodeFeedbackFlags
}

// VideoEncodeH264Capabilities holds H.264 encode capabilities
// (VkVideoEncodeH264CapabilitiesKHR).
type VideoEncodeH264Capabilities struct {
	Flags                            uint32
	MaxLevelIdc                      int32
	MaxSliceCount                    uint32
	MaxPPictureL0ReferenceCount      uint32
	MaxBPictureL0ReferenceCount      uint32
	MaxL1ReferenceCount              uint32
	MaxTemporalLayerCount            uint32
	ExpectDyadicTemporalLayerPattern bool
	MinQp                            int32
	MaxQp                            int32
	PrefersGopRemainingFrames        bool
	RequiresGopRemainingFrames       bool
	StdSyntaxFlags                   uint32
}

// VideoEncodeH265Capabilities holds H.265 encode capabilities
// (VkVideoEncodeH265CapabilitiesKHR).
type VideoEncodeH265Capabilities struct {
	Flags                               uint32
	MaxLevelIdc                         int32
	MaxSliceSegmentCount                uint32
	MaxTiles                            Extent2D
	CtbSizes                            uint32
	TransformBlockSizes                 uint32
	MaxPPictureL0ReferenceCount         uint32
	MaxBPictureL0ReferenceCount         uint32
	MaxL1ReferenceCount                 uint32
	MaxSubLayerCount                    uint32
	ExpectDyadicTemporalSubLayerPattern bool
	MinQp                               int32
	MaxQp                               int32
	PrefersGopRemainingFrames           bool
	RequiresGopRemainingFrames          bool
	StdSyntaxFlags                      uint32
}

// VideoEncodeAV1Capabilities holds AV1 encode capabilities
// (VkVideoEncodeAV1CapabilitiesKHR).
type VideoEncodeAV1Capabilities struct {
	Flags                                         uint32
	MaxLevel                                      AV1Level
	CodedPictureAlignment                         Extent2D
	MaxTiles                                      Extent2D
	MinTileSize                                   Extent2D
	MaxTileSize                                   Extent2D
	SuperblockSizes                               uint32
	MaxSingleReferenceCount                       uint32
	SingleReferenceNameMask                       uint32
	MaxUnidirectionalCompoundReferenceCount       uint32
	MaxUnidirectionalCompoundGroup1ReferenceCount uint32
	UnidirectionalCompoundReferenceNameMask       uint32
	MaxBidirectionalCompoundReferenceCount        uint32
	MaxBidirectionalCompoundGroup1ReferenceCount  uint32
	MaxBidirectionalCompoundGroup2ReferenceCount  uint32
	BidirectionalCompoundReferenceNameMask        uint32
	MaxTemporalLayerCount                         uint32
	MaxSpatialLayerCount                          uint32
	MaxOperatingPoints                            uint32
	MinQIndex                                     uint32
	MaxQIndex                                     uint32
	PrefersGopRemainingFrames                     bool
	RequiresGopRemainingFrames                    bool
	StdSyntaxFlags                                uint32
}

// VideoCapabilities represents video codec capabilities. The codec-specific
// sub-capabilities are populated according to the profile's codec operation.
type VideoCapabilities struct {
	Flags                         uint32
	MinBitstreamBufferOffsetAlign DeviceSize
	MinBitstreamBufferSizeAlign   DeviceSize
	PictureAccessGranularity      Extent2D
	MinCodedExtent                Extent2D
	MaxCodedExtent                Extent2D
	MaxDpbSlots                   uint32
	MaxActiveReferencePictures    uint32

	// Populated for decode profiles.
	Decode     *VideoDecodeCapabilities
	DecodeH264 *VideoDecodeH264Capabilities
	DecodeH265 *VideoDecodeH265Capabilities
	DecodeAV1  *VideoDecodeAV1Capabilities

	// Populated for encode profiles.
	Encode     *VideoEncodeCapabilities
	EncodeH264 *VideoEncodeH264Capabilities
	EncodeH265 *VideoEncodeH265Capabilities
	EncodeAV1  *VideoEncodeAV1Capabilities
}

// VideoSessionCreateInfo contains parameters for video session creation
type VideoSessionCreateInfo struct {
	QueueFamilyIndex       uint32
	VideoProfile           *VideoProfileInfo
	PictureFormat          Format
	MaxCodedExtent         Extent2D
	ReferencePictureFormat Format
	MaxDpbSlots            uint32
	MaxActiveReferences    uint32

	// EncodeMaxLevel limits the codec level of the bitstream an encode session
	// may produce; nil leaves it to the driver.
	EncodeMaxLevel *VideoEncodeMaxLevel
}

// VideoEncodeMaxLevel holds the maximum level of an encode session. Only the
// field matching the codec of the session is used.
type VideoEncodeMaxLevel struct {
	H264 H264Level
	H265 H265Level
	AV1  AV1Level
}

// buildCVideoEncodeMaxLevel returns the pinned codec-specific session create
// info holding the level.
func buildCVideoEncodeMaxLevel(level *VideoEncodeMaxLevel, op VideoCodecOperationFlags, pinner *runtime.Pinner) (unsafe.Pointer, error) {
	switch op {
	case VideoCodecOperationEncodeH264Bit:
		idc, err := level.H264.StdLevelIdc()
		if err != nil {
			return nil, err
		}
		c := newPinned[C.VkVideoEncodeH264SessionCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_SESSION_CREATE_INFO_KHR
		c.useMaxLevelIdc = C.VK_TRUE
		c.maxLevelIdc = C.StdVideoH264LevelIdc(idc)
		return unsafe.Pointer(c), nil
	case VideoCodecOperationEncodeH265Bit:
		idc, err := level.H265.StdLevelIdc()
		if err != nil {
			return nil, err
		}
		c := newPinned[C.VkVideoEncodeH265SessionCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_SESSION_CREATE_INFO_KHR
		c.useMaxLevelIdc = C.VK_TRUE
		c.maxLevelIdc = C.StdVideoH265LevelIdc(idc)
		return unsafe.Pointer(c), nil
	case VideoCodecOperationEncodeAV1Bit:
		c := newPinned[C.VkVideoEncodeAV1SessionCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_SESSION_CREATE_INFO_KHR
		c.useMaxLevel = C.VK_TRUE
		c.maxLevel = C.StdVideoAV1Level(level.AV1)
		return unsafe.Pointer(c), nil
	}
	return nil, NewValidationError("createInfo.EncodeMaxLevel", "is only valid for encode sessions")
}

// LoadVideoInstanceFunctions loads video extension functions that require a Vulkan instance.
//
// This function MUST be called after creating a Vulkan instance and before using any video-related
// functionality. If this function is not called, all video API calls will fail.
//
// This function is thread-safe. Once loading has succeeded, subsequent calls return true without
// loading again; a failed load is retried. Note that only one instance is supported at a time.
// The functions are unloaded automatically when that instance is destroyed.
// If you need to reload for a different instance, use ResetVideoInstanceFunctions first.
//
// Returns false if the video extension functions could not be loaded (e.g., if the Vulkan
// implementation does not support the VK_KHR_video_queue extension).
func LoadVideoInstanceFunctions(instance Instance) bool {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	if videoInstance != nil {
		return true
	}
	if instance == nil {
		return false
	}
	if C.loadVideoInstanceFunctions(C.VkInstance(instance)) == 0 {
		C.unloadVideoInstancePointers()
		return false
	}
	videoInstance = instance
	return true
}

// unloadVideoInstanceFunctions drops the function pointers if they belong to
// an instance that is being destroyed.
func unloadVideoInstanceFunctions(instance Instance) {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	if instance != nil && videoInstance == instance {
		C.unloadVideoInstancePointers()
		videoInstance = nil
	}
}

// ResetVideoInstanceFunctions resets the instance function loader so that
// LoadVideoInstanceFunctions can be called again with a different instance.
// It must not be called concurrently with any video API calls.
func ResetVideoInstanceFunctions() {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	C.unloadVideoInstancePointers()
	videoInstance = nil
}

// LoadVideoDeviceFunctions loads video extension functions that require a Vulkan device.
//
// This function MUST be called after creating a logical device and before using any video-related
// functionality. If this function is not called, all video API calls will fail.
//
// This function is thread-safe. Once loading has succeeded, subsequent calls return true without
// loading again; a failed load is retried. Note that only one device is supported at a time.
// The functions are unloaded automatically when that device is destroyed.
// If you need to reload for a different device, use ResetVideoDeviceFunctions first.
//
// Returns false if the device was not created with VK_KHR_video_queue and at least one of
// VK_KHR_video_decode_queue and VK_KHR_video_encode_queue.
func LoadVideoDeviceFunctions(device Device) bool {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	if videoDevice != nil {
		return true
	}
	if device == nil {
		return false
	}
	if C.loadVideoDeviceFunctions(C.VkDevice(device)) == 0 {
		C.unloadVideoDevicePointers()
		return false
	}
	videoDevice = device
	return true
}

// unloadVideoSessionFunctions drops the function pointers if they belong to a
// device that is being destroyed.
func unloadVideoSessionFunctions(device Device) {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	if device != nil && videoDevice == device {
		C.unloadVideoDevicePointers()
		videoDevice = nil
	}
}

// ResetVideoDeviceFunctions resets the device function loader so that
// LoadVideoDeviceFunctions can be called again with a different device.
// It must not be called concurrently with any video API calls.
func ResetVideoDeviceFunctions() {
	videoFuncsMu.Lock()
	defer videoFuncsMu.Unlock()
	C.unloadVideoDevicePointers()
	videoDevice = nil
}

func extent2DFromC(c C.VkExtent2D) Extent2D {
	return Extent2D{Width: uint32(c.width), Height: uint32(c.height)}
}

// GetVideoCapabilities retrieves video codec capabilities for a physical device
func GetVideoCapabilities(physicalDevice PhysicalDevice, videoProfile *VideoProfileInfo) (*VideoCapabilities, error) {
	if physicalDevice == nil {
		return nil, NewValidationError("physicalDevice", "cannot be nil")
	}
	if videoProfile == nil {
		return nil, NewValidationError("videoProfile", "cannot be nil")
	}

	// Create C structures for video profile with the mandatory codec chain.
	var pinner runtime.Pinner
	defer pinner.Unpin()

	var cVideoProfile C.VkVideoProfileInfoKHR
	if err := buildCVideoProfile(videoProfile, &pinner, &cVideoProfile); err != nil {
		return nil, err
	}

	var cCaps C.VkVideoCapabilitiesKHR
	cCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_CAPABILITIES_KHR
	cCaps.pNext = nil

	// Decode profiles must chain VkVideoDecodeCapabilitiesKHR plus the codec
	// capabilities struct; encode profiles must chain VkVideoEncodeCapabilitiesKHR
	// plus the codec capabilities struct. All live on the Go heap and are pinned.
	var cDecodeCaps *C.VkVideoDecodeCapabilitiesKHR
	var cDecodeH264Caps *C.VkVideoDecodeH264CapabilitiesKHR
	var cDecodeH265Caps *C.VkVideoDecodeH265CapabilitiesKHR
	var cDecodeAV1Caps *C.VkVideoDecodeAV1CapabilitiesKHR
	var cEncodeCaps *C.VkVideoEncodeCapabilitiesKHR
	var cEncodeH264Caps *C.VkVideoEncodeH264CapabilitiesKHR
	var cEncodeH265Caps *C.VkVideoEncodeH265CapabilitiesKHR
	var cEncodeAV1Caps *C.VkVideoEncodeAV1CapabilitiesKHR
	switch videoProfile.VideoCodecOperation {
	case VideoCodecOperationDecodeH264Bit:
		cDecodeH264Caps = new(C.VkVideoDecodeH264CapabilitiesKHR)
		cDecodeH264Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_CAPABILITIES_KHR
		pinner.Pin(cDecodeH264Caps)

		cDecodeCaps = new(C.VkVideoDecodeCapabilitiesKHR)
		cDecodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_CAPABILITIES_KHR
		cDecodeCaps.pNext = unsafe.Pointer(cDecodeH264Caps)
		pinner.Pin(cDecodeCaps)
		cCaps.pNext = unsafe.Pointer(cDecodeCaps)
	case VideoCodecOperationDecodeH265Bit:
		cDecodeH265Caps = new(C.VkVideoDecodeH265CapabilitiesKHR)
		cDecodeH265Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_CAPABILITIES_KHR
		pinner.Pin(cDecodeH265Caps)

		cDecodeCaps = new(C.VkVideoDecodeCapabilitiesKHR)
		cDecodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_CAPABILITIES_KHR
		cDecodeCaps.pNext = unsafe.Pointer(cDecodeH265Caps)
		pinner.Pin(cDecodeCaps)
		cCaps.pNext = unsafe.Pointer(cDecodeCaps)
	case VideoCodecOperationEncodeH264Bit:
		cEncodeH264Caps = new(C.VkVideoEncodeH264CapabilitiesKHR)
		cEncodeH264Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_CAPABILITIES_KHR
		pinner.Pin(cEncodeH264Caps)

		cEncodeCaps = new(C.VkVideoEncodeCapabilitiesKHR)
		cEncodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_CAPABILITIES_KHR
		cEncodeCaps.pNext = unsafe.Pointer(cEncodeH264Caps)
		pinner.Pin(cEncodeCaps)
		cCaps.pNext = unsafe.Pointer(cEncodeCaps)
	case VideoCodecOperationEncodeH265Bit:
		cEncodeH265Caps = new(C.VkVideoEncodeH265CapabilitiesKHR)
		cEncodeH265Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_CAPABILITIES_KHR
		pinner.Pin(cEncodeH265Caps)

		cEncodeCaps = new(C.VkVideoEncodeCapabilitiesKHR)
		cEncodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_CAPABILITIES_KHR
		cEncodeCaps.pNext = unsafe.Pointer(cEncodeH265Caps)
		pinner.Pin(cEncodeCaps)
		cCaps.pNext = unsafe.Pointer(cEncodeCaps)
	case VideoCodecOperationDecodeAV1Bit:
		cDecodeAV1Caps = newPinned[C.VkVideoDecodeAV1CapabilitiesKHR](&pinner)
		cDecodeAV1Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_AV1_CAPABILITIES_KHR

		cDecodeCaps = newPinned[C.VkVideoDecodeCapabilitiesKHR](&pinner)
		cDecodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_CAPABILITIES_KHR
		cDecodeCaps.pNext = unsafe.Pointer(cDecodeAV1Caps)
		cCaps.pNext = unsafe.Pointer(cDecodeCaps)
	case VideoCodecOperationEncodeAV1Bit:
		cEncodeAV1Caps = newPinned[C.VkVideoEncodeAV1CapabilitiesKHR](&pinner)
		cEncodeAV1Caps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_CAPABILITIES_KHR

		cEncodeCaps = newPinned[C.VkVideoEncodeCapabilitiesKHR](&pinner)
		cEncodeCaps.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_CAPABILITIES_KHR
		cEncodeCaps.pNext = unsafe.Pointer(cEncodeAV1Caps)
		cCaps.pNext = unsafe.Pointer(cEncodeCaps)
	}

	result := Result(C.call_vkGetPhysicalDeviceVideoCapabilitiesKHR(
		C.VkPhysicalDevice(physicalDevice),
		&cVideoProfile,
		&cCaps,
	))

	if result != Success {
		return nil, NewVulkanError(result, "GetVideoCapabilities", "failed to get video capabilities")
	}

	caps := &VideoCapabilities{
		Flags:                         uint32(cCaps.flags),
		MinBitstreamBufferOffsetAlign: DeviceSize(cCaps.minBitstreamBufferOffsetAlignment),
		MinBitstreamBufferSizeAlign:   DeviceSize(cCaps.minBitstreamBufferSizeAlignment),
		PictureAccessGranularity: Extent2D{
			Width:  uint32(cCaps.pictureAccessGranularity.width),
			Height: uint32(cCaps.pictureAccessGranularity.height),
		},
		MinCodedExtent: Extent2D{
			Width:  uint32(cCaps.minCodedExtent.width),
			Height: uint32(cCaps.minCodedExtent.height),
		},
		MaxCodedExtent: Extent2D{
			Width:  uint32(cCaps.maxCodedExtent.width),
			Height: uint32(cCaps.maxCodedExtent.height),
		},
		MaxDpbSlots:                uint32(cCaps.maxDpbSlots),
		MaxActiveReferencePictures: uint32(cCaps.maxActiveReferencePictures),
	}

	if cDecodeCaps != nil {
		caps.Decode = &VideoDecodeCapabilities{Flags: VideoDecodeCapabilityFlags(cDecodeCaps.flags)}
	}
	if cDecodeH264Caps != nil {
		caps.DecodeH264 = &VideoDecodeH264Capabilities{
			MaxLevelIdc: int32(cDecodeH264Caps.maxLevelIdc),
			FieldOffsetGranularity: Offset2D{
				X: int32(cDecodeH264Caps.fieldOffsetGranularity.x),
				Y: int32(cDecodeH264Caps.fieldOffsetGranularity.y),
			},
		}
	}
	if cDecodeH265Caps != nil {
		caps.DecodeH265 = &VideoDecodeH265Capabilities{MaxLevelIdc: int32(cDecodeH265Caps.maxLevelIdc)}
	}
	if cDecodeAV1Caps != nil {
		caps.DecodeAV1 = &VideoDecodeAV1Capabilities{MaxLevel: AV1Level(cDecodeAV1Caps.maxLevel)}
	}
	if cEncodeAV1Caps != nil {
		caps.EncodeAV1 = &VideoEncodeAV1Capabilities{
			Flags:                                   uint32(cEncodeAV1Caps.flags),
			MaxLevel:                                AV1Level(cEncodeAV1Caps.maxLevel),
			CodedPictureAlignment:                   extent2DFromC(cEncodeAV1Caps.codedPictureAlignment),
			MaxTiles:                                extent2DFromC(cEncodeAV1Caps.maxTiles),
			MinTileSize:                             extent2DFromC(cEncodeAV1Caps.minTileSize),
			MaxTileSize:                             extent2DFromC(cEncodeAV1Caps.maxTileSize),
			SuperblockSizes:                         uint32(cEncodeAV1Caps.superblockSizes),
			MaxSingleReferenceCount:                 uint32(cEncodeAV1Caps.maxSingleReferenceCount),
			SingleReferenceNameMask:                 uint32(cEncodeAV1Caps.singleReferenceNameMask),
			MaxUnidirectionalCompoundReferenceCount: uint32(cEncodeAV1Caps.maxUnidirectionalCompoundReferenceCount),
			MaxUnidirectionalCompoundGroup1ReferenceCount: uint32(cEncodeAV1Caps.maxUnidirectionalCompoundGroup1ReferenceCount),
			UnidirectionalCompoundReferenceNameMask:       uint32(cEncodeAV1Caps.unidirectionalCompoundReferenceNameMask),
			MaxBidirectionalCompoundReferenceCount:        uint32(cEncodeAV1Caps.maxBidirectionalCompoundReferenceCount),
			MaxBidirectionalCompoundGroup1ReferenceCount:  uint32(cEncodeAV1Caps.maxBidirectionalCompoundGroup1ReferenceCount),
			MaxBidirectionalCompoundGroup2ReferenceCount:  uint32(cEncodeAV1Caps.maxBidirectionalCompoundGroup2ReferenceCount),
			BidirectionalCompoundReferenceNameMask:        uint32(cEncodeAV1Caps.bidirectionalCompoundReferenceNameMask),
			MaxTemporalLayerCount:                         uint32(cEncodeAV1Caps.maxTemporalLayerCount),
			MaxSpatialLayerCount:                          uint32(cEncodeAV1Caps.maxSpatialLayerCount),
			MaxOperatingPoints:                            uint32(cEncodeAV1Caps.maxOperatingPoints),
			MinQIndex:                                     uint32(cEncodeAV1Caps.minQIndex),
			MaxQIndex:                                     uint32(cEncodeAV1Caps.maxQIndex),
			PrefersGopRemainingFrames:                     vkBool32ToBool(cEncodeAV1Caps.prefersGopRemainingFrames),
			RequiresGopRemainingFrames:                    vkBool32ToBool(cEncodeAV1Caps.requiresGopRemainingFrames),
			StdSyntaxFlags:                                uint32(cEncodeAV1Caps.stdSyntaxFlags),
		}
	}
	if cEncodeCaps != nil {
		caps.Encode = &VideoEncodeCapabilities{
			Flags:                VideoEncodeCapabilityFlags(cEncodeCaps.flags),
			RateControlModes:     VideoEncodeRateControlMode(cEncodeCaps.rateControlModes),
			MaxRateControlLayers: uint32(cEncodeCaps.maxRateControlLayers),
			MaxBitrate:           uint64(cEncodeCaps.maxBitrate),
			MaxQualityLevels:     uint32(cEncodeCaps.maxQualityLevels),
			EncodeInputPictureGranularity: Extent2D{
				Width:  uint32(cEncodeCaps.encodeInputPictureGranularity.width),
				Height: uint32(cEncodeCaps.encodeInputPictureGranularity.height),
			},
			SupportedEncodeFeedbackFlags: VideoEncodeFeedbackFlags(cEncodeCaps.supportedEncodeFeedbackFlags),
		}
	}
	if cEncodeH264Caps != nil {
		caps.EncodeH264 = &VideoEncodeH264Capabilities{
			Flags:                            uint32(cEncodeH264Caps.flags),
			MaxLevelIdc:                      int32(cEncodeH264Caps.maxLevelIdc),
			MaxSliceCount:                    uint32(cEncodeH264Caps.maxSliceCount),
			MaxPPictureL0ReferenceCount:      uint32(cEncodeH264Caps.maxPPictureL0ReferenceCount),
			MaxBPictureL0ReferenceCount:      uint32(cEncodeH264Caps.maxBPictureL0ReferenceCount),
			MaxL1ReferenceCount:              uint32(cEncodeH264Caps.maxL1ReferenceCount),
			MaxTemporalLayerCount:            uint32(cEncodeH264Caps.maxTemporalLayerCount),
			ExpectDyadicTemporalLayerPattern: cEncodeH264Caps.expectDyadicTemporalLayerPattern != 0,
			MinQp:                            int32(cEncodeH264Caps.minQp),
			MaxQp:                            int32(cEncodeH264Caps.maxQp),
			PrefersGopRemainingFrames:        cEncodeH264Caps.prefersGopRemainingFrames != 0,
			RequiresGopRemainingFrames:       cEncodeH264Caps.requiresGopRemainingFrames != 0,
			StdSyntaxFlags:                   uint32(cEncodeH264Caps.stdSyntaxFlags),
		}
	}
	if cEncodeH265Caps != nil {
		caps.EncodeH265 = &VideoEncodeH265Capabilities{
			Flags:                uint32(cEncodeH265Caps.flags),
			MaxLevelIdc:          int32(cEncodeH265Caps.maxLevelIdc),
			MaxSliceSegmentCount: uint32(cEncodeH265Caps.maxSliceSegmentCount),
			MaxTiles: Extent2D{
				Width:  uint32(cEncodeH265Caps.maxTiles.width),
				Height: uint32(cEncodeH265Caps.maxTiles.height),
			},
			CtbSizes:                            uint32(cEncodeH265Caps.ctbSizes),
			TransformBlockSizes:                 uint32(cEncodeH265Caps.transformBlockSizes),
			MaxPPictureL0ReferenceCount:         uint32(cEncodeH265Caps.maxPPictureL0ReferenceCount),
			MaxBPictureL0ReferenceCount:         uint32(cEncodeH265Caps.maxBPictureL0ReferenceCount),
			MaxL1ReferenceCount:                 uint32(cEncodeH265Caps.maxL1ReferenceCount),
			MaxSubLayerCount:                    uint32(cEncodeH265Caps.maxSubLayerCount),
			ExpectDyadicTemporalSubLayerPattern: cEncodeH265Caps.expectDyadicTemporalSubLayerPattern != 0,
			MinQp:                               int32(cEncodeH265Caps.minQp),
			MaxQp:                               int32(cEncodeH265Caps.maxQp),
			PrefersGopRemainingFrames:           cEncodeH265Caps.prefersGopRemainingFrames != 0,
			RequiresGopRemainingFrames:          cEncodeH265Caps.requiresGopRemainingFrames != 0,
			StdSyntaxFlags:                      uint32(cEncodeH265Caps.stdSyntaxFlags),
		}
	}

	return caps, nil
}

// CreateVideoSession creates a video session for encoding or decoding
func CreateVideoSession(device Device, createInfo *VideoSessionCreateInfo) (VideoSession, error) {
	if device == nil {
		return VideoSession(NullHandle), NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return VideoSession(NullHandle), NewValidationError("createInfo", "cannot be nil")
	}
	if createInfo.VideoProfile == nil {
		return VideoSession(NullHandle), NewValidationError("createInfo.VideoProfile", "cannot be nil")
	}

	// Create C video profile structure with the mandatory codec chain. It must
	// be pinned because its address is stored inside cCreateInfo, which is Go
	// memory passed to C.
	var pinner runtime.Pinner
	defer pinner.Unpin()

	var cVideoProfile C.VkVideoProfileInfoKHR
	if err := buildCVideoProfile(createInfo.VideoProfile, &pinner, &cVideoProfile); err != nil {
		return VideoSession(NullHandle), err
	}
	pinner.Pin(&cVideoProfile)

	// The spec requires pStdHeaderVersion to name the codec Std header the
	// application was built against.
	cStdHeader, err := stdHeaderVersionFor(createInfo.VideoProfile.VideoCodecOperation)
	if err != nil {
		return VideoSession(NullHandle), err
	}
	pinner.Pin(cStdHeader)

	// Create C video session create info
	var cCreateInfo C.VkVideoSessionCreateInfoKHR
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_VIDEO_SESSION_CREATE_INFO_KHR
	cCreateInfo.pNext = nil
	cCreateInfo.flags = 0
	cCreateInfo.queueFamilyIndex = C.uint32_t(createInfo.QueueFamilyIndex)
	cCreateInfo.pVideoProfile = &cVideoProfile
	cCreateInfo.pictureFormat = C.VkFormat(createInfo.PictureFormat)
	cCreateInfo.maxCodedExtent.width = C.uint32_t(createInfo.MaxCodedExtent.Width)
	cCreateInfo.maxCodedExtent.height = C.uint32_t(createInfo.MaxCodedExtent.Height)
	cCreateInfo.referencePictureFormat = C.VkFormat(createInfo.ReferencePictureFormat)
	cCreateInfo.maxDpbSlots = C.uint32_t(createInfo.MaxDpbSlots)
	cCreateInfo.maxActiveReferencePictures = C.uint32_t(createInfo.MaxActiveReferences)
	cCreateInfo.pStdHeaderVersion = cStdHeader
	if createInfo.EncodeMaxLevel != nil {
		cCreateInfo.pNext, err = buildCVideoEncodeMaxLevel(createInfo.EncodeMaxLevel, createInfo.VideoProfile.VideoCodecOperation, &pinner)
		if err != nil {
			return VideoSession(NullHandle), err
		}
	}

	var videoSession C.VkVideoSessionKHR
	result := Result(C.call_vkCreateVideoSessionKHR(
		C.VkDevice(device),
		&cCreateInfo,
		nil,
		&videoSession,
	))

	if result != Success {
		return VideoSession(NullHandle), NewVulkanError(result, "CreateVideoSession", "failed to create video session")
	}

	trackResource("VideoSession", unsafe.Pointer(videoSession))
	return VideoSession(videoSession), nil
}

// DestroyVideoSession destroys a video session
func DestroyVideoSession(device Device, videoSession VideoSession) {
	if device == nil || videoSession == VideoSession(NullHandle) {
		return
	}
	untrackResource("VideoSession", unsafe.Pointer(videoSession))
	C.call_vkDestroyVideoSessionKHR(C.VkDevice(device), C.VkVideoSessionKHR(videoSession), nil)
}

// VideoSessionMemoryRequirements pairs a video session memory binding index
// with its memory requirements (VkVideoSessionMemoryRequirementsKHR).
type VideoSessionMemoryRequirements struct {
	MemoryBindIndex    uint32
	MemoryRequirements MemoryRequirements
}

// GetVideoSessionMemoryRequirements gets memory requirements for a video session.
//
// Deprecated: this variant drops the memoryBindIndex reported by the driver,
// forcing callers to assume bind indices equal slice positions, which the
// Vulkan spec does not guarantee. Use GetVideoSessionMemoryBindRequirements
// and pass each element's MemoryBindIndex to BindVideoSessionMemory instead.
func GetVideoSessionMemoryRequirements(device Device, videoSession VideoSession) ([]MemoryRequirements, error) {
	bindReqs, err := GetVideoSessionMemoryBindRequirements(device, videoSession)
	if err != nil {
		return nil, err
	}
	memReqs := make([]MemoryRequirements, len(bindReqs))
	for i := range bindReqs {
		memReqs[i] = bindReqs[i].MemoryRequirements
	}
	return memReqs, nil
}

// GetVideoSessionMemoryBindRequirements gets the memory requirements of each
// memory binding of a video session, including the binding index that must be
// passed back via VideoBindMemoryInfo.MemoryBindIndex when binding memory.
func GetVideoSessionMemoryBindRequirements(device Device, videoSession VideoSession) ([]VideoSessionMemoryRequirements, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if videoSession == VideoSession(NullHandle) {
		return nil, NewValidationError("videoSession", "cannot be null")
	}

	cMemReqs, err := enumerateVk("GetVideoSessionMemoryRequirements", "memory requirements",
		func(req *C.VkVideoSessionMemoryRequirementsKHR) {
			req.sType = C.VK_STRUCTURE_TYPE_VIDEO_SESSION_MEMORY_REQUIREMENTS_KHR
		},
		func(count *C.uint32_t, items *C.VkVideoSessionMemoryRequirementsKHR) Result {
			return Result(C.call_vkGetVideoSessionMemoryRequirementsKHR(
				C.VkDevice(device), C.VkVideoSessionKHR(videoSession), count, items))
		})
	if err != nil {
		return nil, err
	}

	memReqs := make([]VideoSessionMemoryRequirements, len(cMemReqs))
	for i := range memReqs {
		memReqs[i] = VideoSessionMemoryRequirements{
			MemoryBindIndex: uint32(cMemReqs[i].memoryBindIndex),
			MemoryRequirements: MemoryRequirements{
				Size:           DeviceSize(cMemReqs[i].memoryRequirements.size),
				Alignment:      DeviceSize(cMemReqs[i].memoryRequirements.alignment),
				MemoryTypeBits: uint32(cMemReqs[i].memoryRequirements.memoryTypeBits),
			},
		}
	}

	return memReqs, nil
}

// BindVideoSessionMemory binds memory to a video session
func BindVideoSessionMemory(device Device, videoSession VideoSession, bindInfos []VideoBindMemoryInfo) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if videoSession == VideoSession(NullHandle) {
		return NewValidationError("videoSession", "cannot be null")
	}
	if len(bindInfos) == 0 {
		return NewValidationError("bindInfos", "must have at least one bind info")
	}

	cBindInfos := make([]C.VkBindVideoSessionMemoryInfoKHR, len(bindInfos))
	for i, info := range bindInfos {
		cBindInfos[i].sType = C.VK_STRUCTURE_TYPE_BIND_VIDEO_SESSION_MEMORY_INFO_KHR
		cBindInfos[i].pNext = nil
		cBindInfos[i].memoryBindIndex = C.uint32_t(info.MemoryBindIndex)
		cBindInfos[i].memory = C.VkDeviceMemory(info.Memory)
		cBindInfos[i].memoryOffset = C.VkDeviceSize(info.MemoryOffset)
		cBindInfos[i].memorySize = C.VkDeviceSize(info.MemorySize)
	}

	result := Result(C.call_vkBindVideoSessionMemoryKHR(
		C.VkDevice(device),
		C.VkVideoSessionKHR(videoSession),
		C.uint32_t(len(bindInfos)),
		&cBindInfos[0],
	))

	if result != Success {
		return NewVulkanError(result, "BindVideoSessionMemory", "failed to bind video session memory")
	}

	return nil
}

// VideoBindMemoryInfo contains video session memory binding information
type VideoBindMemoryInfo struct {
	MemoryBindIndex uint32
	Memory          DeviceMemory
	MemoryOffset    DeviceSize
	MemorySize      DeviceSize
}

// CreateVideoSessionParameters creates video session parameters
func CreateVideoSessionParameters(device Device, createInfo *VideoSessionParametersCreateInfo) (VideoSessionParameters, error) {
	if device == nil {
		return VideoSessionParameters(NullHandle), NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return VideoSessionParameters(NullHandle), NewValidationError("createInfo", "cannot be nil")
	}

	// The codec-specific structs live on the Go heap and must be pinned for the
	// duration of the call.
	var pinner runtime.Pinner
	defer pinner.Unpin()
	cCreateInfo, err := buildCVideoSessionParametersCreateInfo(createInfo, &pinner)
	if err != nil {
		return VideoSessionParameters(NullHandle), err
	}

	var videoSessionParams C.VkVideoSessionParametersKHR
	result := Result(C.call_vkCreateVideoSessionParametersKHR(
		C.VkDevice(device),
		&cCreateInfo,
		nil,
		&videoSessionParams,
	))

	if result != Success {
		return VideoSessionParameters(NullHandle), NewVulkanError(result, "CreateVideoSessionParameters", "failed to create video session parameters")
	}

	trackResource("VideoSessionParameters", unsafe.Pointer(videoSessionParams))
	return VideoSessionParameters(videoSessionParams), nil
}

// DestroyVideoSessionParameters destroys video session parameters
func DestroyVideoSessionParameters(device Device, videoSessionParameters VideoSessionParameters) {
	if device == nil || videoSessionParameters == VideoSessionParameters(NullHandle) {
		return
	}
	untrackResource("VideoSessionParameters", unsafe.Pointer(videoSessionParameters))
	C.call_vkDestroyVideoSessionParametersKHR(C.VkDevice(device), C.VkVideoSessionParametersKHR(videoSessionParameters), nil)
}

// CmdBeginVideoCoding begins video coding operations in a command buffer.
// Returns an error if LoadVideoDeviceFunctions was not called or video extensions are not supported.
//
// A session must be reset with CmdControlVideoCodingReset (or
// VideoCodingControlResetBit) in the first scope that uses it.
func CmdBeginVideoCoding(commandBuffer CommandBuffer, beginInfo *VideoBeginCodingInfo) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if beginInfo == nil {
		return NewValidationError("beginInfo", "cannot be nil")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cBeginInfo, err := buildCVideoBeginCodingInfo(beginInfo, &pinner)
	if err != nil {
		return err
	}

	if C.call_vkCmdBeginVideoCodingKHR(C.VkCommandBuffer(commandBuffer), &cBeginInfo) == 0 {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdBeginVideoCoding", "video extension not loaded - call LoadVideoDeviceFunctions first")
	}
	return nil
}

// CmdEndVideoCoding ends video coding operations in a command buffer.
// Returns an error if LoadVideoDeviceFunctions was not called or video extensions are not supported.
func CmdEndVideoCoding(commandBuffer CommandBuffer) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}

	var cEndInfo C.VkVideoEndCodingInfoKHR
	cEndInfo.sType = C.VK_STRUCTURE_TYPE_VIDEO_END_CODING_INFO_KHR
	cEndInfo.pNext = nil
	cEndInfo.flags = 0

	if C.call_vkCmdEndVideoCodingKHR(C.VkCommandBuffer(commandBuffer), &cEndInfo) == 0 {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdEndVideoCoding", "video extension not loaded - call LoadVideoDeviceFunctions first")
	}
	return nil
}

// CmdControlVideoCoding resets a video session or changes the rate control or
// quality level of an encode session.
// Returns an error if LoadVideoDeviceFunctions was not called or video extensions are not supported.
func CmdControlVideoCoding(commandBuffer CommandBuffer, controlInfo *VideoCodingControlInfo) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if controlInfo == nil {
		return NewValidationError("controlInfo", "cannot be nil")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cControlInfo, err := buildCVideoCodingControlInfo(controlInfo, &pinner)
	if err != nil {
		return err
	}

	if C.call_vkCmdControlVideoCodingKHR(C.VkCommandBuffer(commandBuffer), &cControlInfo) == 0 {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdControlVideoCoding", "video extension not loaded - call LoadVideoDeviceFunctions first")
	}
	return nil
}

// CmdDecodeVideo performs video decode operation in a command buffer.
// Returns an error if LoadVideoDeviceFunctions was not called or video extensions are not supported.
//
// It must be recorded between CmdBeginVideoCoding and CmdEndVideoCoding.
func CmdDecodeVideo(commandBuffer CommandBuffer, decodeInfo *VideoDecodeInfo) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if decodeInfo == nil {
		return NewValidationError("decodeInfo", "cannot be nil")
	}

	// The nested structs live on the Go heap and must be pinned for the
	// duration of the call.
	var pinner runtime.Pinner
	defer pinner.Unpin()
	cDecodeInfo, err := buildCVideoDecodeInfo(decodeInfo, &pinner)
	if err != nil {
		return err
	}

	if C.call_vkCmdDecodeVideoKHR(C.VkCommandBuffer(commandBuffer), &cDecodeInfo) == 0 {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdDecodeVideo", "video extension not loaded - call LoadVideoDeviceFunctions first")
	}
	return nil
}

// CmdEncodeVideo performs video encode operation in a command buffer.
// Returns an error if LoadVideoDeviceFunctions was not called or video extensions are not supported.
//
// It must be recorded between CmdBeginVideoCoding and CmdEndVideoCoding.
func CmdEncodeVideo(commandBuffer CommandBuffer, encodeInfo *VideoEncodeInfo) error {
	if commandBuffer == nil {
		return NewValidationError("commandBuffer", "cannot be nil")
	}
	if encodeInfo == nil {
		return NewValidationError("encodeInfo", "cannot be nil")
	}

	// The nested structs live on the Go heap and must be pinned for the
	// duration of the call.
	var pinner runtime.Pinner
	defer pinner.Unpin()
	cEncodeInfo, err := buildCVideoEncodeInfo(encodeInfo, &pinner)
	if err != nil {
		return err
	}

	if C.call_vkCmdEncodeVideoKHR(C.VkCommandBuffer(commandBuffer), &cEncodeInfo) == 0 {
		return NewVulkanError(ErrorExtensionNotPresent, "CmdEncodeVideo", "video extension not loaded - call LoadVideoDeviceFunctions first")
	}
	return nil
}

// GetSupportedVideoCodecs returns a list of supported video codecs on the system
func GetSupportedVideoCodecs(physicalDevice PhysicalDevice) ([]string, error) {
	// Get available device extensions
	extensions, err := EnumerateDeviceExtensionProperties(physicalDevice, "")
	if err != nil {
		return nil, err
	}

	supportedCodecs := []string{}

	// Check H.264 support
	if IsExtensionSupported(ExtensionNameVideoDecodeH264, extensions) {
		supportedCodecs = append(supportedCodecs, "H.264 (AVC) Decode")
	}
	if IsExtensionSupported(ExtensionNameVideoEncodeH264, extensions) {
		supportedCodecs = append(supportedCodecs, "H.264 (AVC) Encode")
	}

	// Check H.265 support
	if IsExtensionSupported(ExtensionNameVideoDecodeH265, extensions) {
		supportedCodecs = append(supportedCodecs, "H.265 (HEVC) Decode")
	}
	if IsExtensionSupported(ExtensionNameVideoEncodeH265, extensions) {
		supportedCodecs = append(supportedCodecs, "H.265 (HEVC) Encode")
	}

	// Check AV1 support
	if IsExtensionSupported(ExtensionNameVideoDecodeAV1, extensions) {
		supportedCodecs = append(supportedCodecs, "AV1 Decode")
	}
	if IsExtensionSupported(ExtensionNameVideoEncodeAV1, extensions) {
		supportedCodecs = append(supportedCodecs, "AV1 Encode")
	}

	return supportedCodecs, nil
}
