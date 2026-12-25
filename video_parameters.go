package vulkan

/*
#include <vulkan/vulkan.h>
#include "video_av1_compat.h"

static PFN_vkGetEncodedVideoSessionParametersKHR load_vkGetEncodedVideoSessionParametersKHR(VkDevice device) {
    return (PFN_vkGetEncodedVideoSessionParametersKHR)vkGetDeviceProcAddr(device, "vkGetEncodedVideoSessionParametersKHR");
}

static VkResult call_vkGetEncodedVideoSessionParametersKHR(
    PFN_vkGetEncodedVideoSessionParametersKHR pfn,
    VkDevice device,
    const VkVideoEncodeSessionParametersGetInfoKHR* pInfo,
    VkVideoEncodeSessionParametersFeedbackInfoKHR* pFeedbackInfo,
    size_t* pDataSize,
    void* pData) {
    if (pfn == NULL) {
        return VK_ERROR_EXTENSION_NOT_PRESENT;
    }
    return pfn(device, pInfo, pFeedbackInfo, pDataSize, pData);
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func loadGetEncodedVideoSessionParameters(device Device) C.PFN_vkGetEncodedVideoSessionParametersKHR {
	return C.load_vkGetEncodedVideoSessionParametersKHR(C.VkDevice(device))
}

// VideoH264ParameterSets holds H.264 parameter sets to store in a video session
// parameters object.
type VideoH264ParameterSets struct {
	StdSPSs []StdVideoH264SequenceParameterSet
	StdPPSs []StdVideoH264PictureParameterSet
}

// VideoH265ParameterSets holds H.265 parameter sets to store in a video session
// parameters object.
type VideoH265ParameterSets struct {
	StdVPSs []StdVideoH265VideoParameterSet
	StdSPSs []StdVideoH265SequenceParameterSet
	StdPPSs []StdVideoH265PictureParameterSet
}

// VideoDecodeH264SessionParametersCreateInfo configures an H.264 decode
// parameter object (VkVideoDecodeH264SessionParametersCreateInfoKHR). The
// maximum counts limit how many parameter sets the object can hold, including
// later updates; 0 means just the sets in Parameters.
type VideoDecodeH264SessionParametersCreateInfo struct {
	MaxStdSPSCount uint32
	MaxStdPPSCount uint32
	Parameters     VideoH264ParameterSets
}

// VideoDecodeH265SessionParametersCreateInfo configures an H.265 decode
// parameter object (VkVideoDecodeH265SessionParametersCreateInfoKHR). The
// maximum counts limit how many parameter sets the object can hold, including
// later updates; 0 means just the sets in Parameters.
type VideoDecodeH265SessionParametersCreateInfo struct {
	MaxStdVPSCount uint32
	MaxStdSPSCount uint32
	MaxStdPPSCount uint32
	Parameters     VideoH265ParameterSets
}

// VideoDecodeAV1SessionParametersCreateInfo configures an AV1 decode parameter
// object (VkVideoDecodeAV1SessionParametersCreateInfoKHR). Such objects cannot
// be updated; create a new one for a new sequence header.
type VideoDecodeAV1SessionParametersCreateInfo struct {
	StdSequenceHeader *StdVideoAV1SequenceHeader
}

// VideoEncodeH264SessionParametersCreateInfo configures an H.264 encode
// parameter object (VkVideoEncodeH264SessionParametersCreateInfoKHR). The
// maximum counts limit how many parameter sets the object can hold, including
// later updates; 0 means just the sets in Parameters.
type VideoEncodeH264SessionParametersCreateInfo struct {
	MaxStdSPSCount uint32
	MaxStdPPSCount uint32
	Parameters     VideoH264ParameterSets
}

// VideoEncodeH265SessionParametersCreateInfo configures an H.265 encode
// parameter object (VkVideoEncodeH265SessionParametersCreateInfoKHR). The
// maximum counts limit how many parameter sets the object can hold, including
// later updates; 0 means just the sets in Parameters.
type VideoEncodeH265SessionParametersCreateInfo struct {
	MaxStdVPSCount uint32
	MaxStdSPSCount uint32
	MaxStdPPSCount uint32
	Parameters     VideoH265ParameterSets
}

// VideoEncodeAV1SessionParametersCreateInfo configures an AV1 encode parameter
// object (VkVideoEncodeAV1SessionParametersCreateInfoKHR). Such objects cannot
// be updated; create a new one for a new sequence header.
type VideoEncodeAV1SessionParametersCreateInfo struct {
	StdSequenceHeader   *StdVideoAV1SequenceHeader
	StdDecoderModelInfo *StdVideoEncodeAV1DecoderModelInfo // optional
	StdOperatingPoints  []StdVideoEncodeAV1OperatingPointInfo
}

// VideoSessionParametersCreateInfo contains parameters for video session
// parameters. Exactly one of the codec fields must be set, matching the codec
// operation of the video session.
type VideoSessionParametersCreateInfo struct {
	VideoSession VideoSession

	// VideoSessionParameters is an optional template whose parameter sets are
	// copied unless they are overridden.
	VideoSessionParameters VideoSessionParameters

	DecodeH264 *VideoDecodeH264SessionParametersCreateInfo
	DecodeH265 *VideoDecodeH265SessionParametersCreateInfo
	DecodeAV1  *VideoDecodeAV1SessionParametersCreateInfo
	EncodeH264 *VideoEncodeH264SessionParametersCreateInfo
	EncodeH265 *VideoEncodeH265SessionParametersCreateInfo
	EncodeAV1  *VideoEncodeAV1SessionParametersCreateInfo

	// EncodeQualityLevel is the quality level the parameters are optimized for.
	// It must match the level set with CmdControlVideoCoding. Encoding only.
	EncodeQualityLevel uint32
}

func stdSlicePtr[T any](pinner *runtime.Pinner, s []T) unsafe.Pointer {
	if len(s) == 0 {
		return nil
	}
	pinStdSlice(pinner, s)
	return unsafe.Pointer(&s[0])
}

// buildC returns the pinned add info for a decode or encode session.
func (sets *VideoH264ParameterSets) buildC(encode bool, pinner *runtime.Pinner) unsafe.Pointer {
	spss := (*C.StdVideoH264SequenceParameterSet)(stdSlicePtr(pinner, sets.StdSPSs))
	ppss := (*C.StdVideoH264PictureParameterSet)(stdSlicePtr(pinner, sets.StdPPSs))
	if encode {
		c := newPinned[C.VkVideoEncodeH264SessionParametersAddInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_SESSION_PARAMETERS_ADD_INFO_KHR
		c.stdSPSCount, c.pStdSPSs = C.uint32_t(len(sets.StdSPSs)), spss
		c.stdPPSCount, c.pStdPPSs = C.uint32_t(len(sets.StdPPSs)), ppss
		return unsafe.Pointer(c)
	}
	c := newPinned[C.VkVideoDecodeH264SessionParametersAddInfoKHR](pinner)
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_SESSION_PARAMETERS_ADD_INFO_KHR
	c.stdSPSCount, c.pStdSPSs = C.uint32_t(len(sets.StdSPSs)), spss
	c.stdPPSCount, c.pStdPPSs = C.uint32_t(len(sets.StdPPSs)), ppss
	return unsafe.Pointer(c)
}

// buildC returns the pinned add info for a decode or encode session.
func (sets *VideoH265ParameterSets) buildC(encode bool, pinner *runtime.Pinner) unsafe.Pointer {
	vpss := (*C.StdVideoH265VideoParameterSet)(stdSlicePtr(pinner, sets.StdVPSs))
	spss := (*C.StdVideoH265SequenceParameterSet)(stdSlicePtr(pinner, sets.StdSPSs))
	ppss := (*C.StdVideoH265PictureParameterSet)(stdSlicePtr(pinner, sets.StdPPSs))
	if encode {
		c := newPinned[C.VkVideoEncodeH265SessionParametersAddInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_SESSION_PARAMETERS_ADD_INFO_KHR
		c.stdVPSCount, c.pStdVPSs = C.uint32_t(len(sets.StdVPSs)), vpss
		c.stdSPSCount, c.pStdSPSs = C.uint32_t(len(sets.StdSPSs)), spss
		c.stdPPSCount, c.pStdPPSs = C.uint32_t(len(sets.StdPPSs)), ppss
		return unsafe.Pointer(c)
	}
	c := newPinned[C.VkVideoDecodeH265SessionParametersAddInfoKHR](pinner)
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_SESSION_PARAMETERS_ADD_INFO_KHR
	c.stdVPSCount, c.pStdVPSs = C.uint32_t(len(sets.StdVPSs)), vpss
	c.stdSPSCount, c.pStdSPSs = C.uint32_t(len(sets.StdSPSs)), spss
	c.stdPPSCount, c.pStdPPSs = C.uint32_t(len(sets.StdPPSs)), ppss
	return unsafe.Pointer(c)
}

// parameterSetCapacity returns the capacity for a kind of parameter set, given
// the requested maximum and the number of sets supplied.
func parameterSetCapacity(field string, maxCount uint32, supplied int) (C.uint32_t, error) {
	if maxCount == 0 {
		return C.uint32_t(supplied), nil
	}
	if uint64(maxCount) < uint64(supplied) {
		return 0, NewValidationError(field, "is smaller than the number of parameter sets supplied")
	}
	return C.uint32_t(maxCount), nil
}

// buildCCodecInfo returns the pinned codec-specific create info.
func (createInfo *VideoSessionParametersCreateInfo) buildCCodecInfo(pinner *runtime.Pinner) (unsafe.Pointer, error) {
	set := 0
	for _, isSet := range []bool{
		createInfo.DecodeH264 != nil, createInfo.DecodeH265 != nil, createInfo.DecodeAV1 != nil,
		createInfo.EncodeH264 != nil, createInfo.EncodeH265 != nil, createInfo.EncodeAV1 != nil,
	} {
		if isSet {
			set++
		}
	}
	if set != 1 {
		return nil, NewValidationError("createInfo", "must set exactly one codec-specific field")
	}

	var err error
	switch {
	case createInfo.DecodeH264 != nil:
		info := createInfo.DecodeH264
		c := newPinned[C.VkVideoDecodeH264SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_SESSION_PARAMETERS_CREATE_INFO_KHR
		if c.maxStdSPSCount, err = parameterSetCapacity("createInfo.DecodeH264.MaxStdSPSCount", info.MaxStdSPSCount, len(info.Parameters.StdSPSs)); err != nil {
			return nil, err
		}
		if c.maxStdPPSCount, err = parameterSetCapacity("createInfo.DecodeH264.MaxStdPPSCount", info.MaxStdPPSCount, len(info.Parameters.StdPPSs)); err != nil {
			return nil, err
		}
		c.pParametersAddInfo = (*C.VkVideoDecodeH264SessionParametersAddInfoKHR)(info.Parameters.buildC(false, pinner))
		return unsafe.Pointer(c), nil

	case createInfo.EncodeH264 != nil:
		info := createInfo.EncodeH264
		c := newPinned[C.VkVideoEncodeH264SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_SESSION_PARAMETERS_CREATE_INFO_KHR
		if c.maxStdSPSCount, err = parameterSetCapacity("createInfo.EncodeH264.MaxStdSPSCount", info.MaxStdSPSCount, len(info.Parameters.StdSPSs)); err != nil {
			return nil, err
		}
		if c.maxStdPPSCount, err = parameterSetCapacity("createInfo.EncodeH264.MaxStdPPSCount", info.MaxStdPPSCount, len(info.Parameters.StdPPSs)); err != nil {
			return nil, err
		}
		c.pParametersAddInfo = (*C.VkVideoEncodeH264SessionParametersAddInfoKHR)(info.Parameters.buildC(true, pinner))
		return unsafe.Pointer(c), nil

	case createInfo.DecodeH265 != nil:
		info := createInfo.DecodeH265
		c := newPinned[C.VkVideoDecodeH265SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_SESSION_PARAMETERS_CREATE_INFO_KHR
		if c.maxStdVPSCount, err = parameterSetCapacity("createInfo.DecodeH265.MaxStdVPSCount", info.MaxStdVPSCount, len(info.Parameters.StdVPSs)); err != nil {
			return nil, err
		}
		if c.maxStdSPSCount, err = parameterSetCapacity("createInfo.DecodeH265.MaxStdSPSCount", info.MaxStdSPSCount, len(info.Parameters.StdSPSs)); err != nil {
			return nil, err
		}
		if c.maxStdPPSCount, err = parameterSetCapacity("createInfo.DecodeH265.MaxStdPPSCount", info.MaxStdPPSCount, len(info.Parameters.StdPPSs)); err != nil {
			return nil, err
		}
		c.pParametersAddInfo = (*C.VkVideoDecodeH265SessionParametersAddInfoKHR)(info.Parameters.buildC(false, pinner))
		return unsafe.Pointer(c), nil

	case createInfo.EncodeH265 != nil:
		info := createInfo.EncodeH265
		c := newPinned[C.VkVideoEncodeH265SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_SESSION_PARAMETERS_CREATE_INFO_KHR
		if c.maxStdVPSCount, err = parameterSetCapacity("createInfo.EncodeH265.MaxStdVPSCount", info.MaxStdVPSCount, len(info.Parameters.StdVPSs)); err != nil {
			return nil, err
		}
		if c.maxStdSPSCount, err = parameterSetCapacity("createInfo.EncodeH265.MaxStdSPSCount", info.MaxStdSPSCount, len(info.Parameters.StdSPSs)); err != nil {
			return nil, err
		}
		if c.maxStdPPSCount, err = parameterSetCapacity("createInfo.EncodeH265.MaxStdPPSCount", info.MaxStdPPSCount, len(info.Parameters.StdPPSs)); err != nil {
			return nil, err
		}
		c.pParametersAddInfo = (*C.VkVideoEncodeH265SessionParametersAddInfoKHR)(info.Parameters.buildC(true, pinner))
		return unsafe.Pointer(c), nil

	case createInfo.DecodeAV1 != nil:
		info := createInfo.DecodeAV1
		if info.StdSequenceHeader == nil {
			return nil, NewValidationError("createInfo.DecodeAV1.StdSequenceHeader", "cannot be nil")
		}
		c := newPinned[C.VkVideoDecodeAV1SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_AV1_SESSION_PARAMETERS_CREATE_INFO_KHR
		c.pStdSequenceHeader = (*C.StdVideoAV1SequenceHeader)(unsafe.Pointer(info.StdSequenceHeader))
		pinStd(pinner, info.StdSequenceHeader)
		return unsafe.Pointer(c), nil

	default:
		info := createInfo.EncodeAV1
		if info.StdSequenceHeader == nil {
			return nil, NewValidationError("createInfo.EncodeAV1.StdSequenceHeader", "cannot be nil")
		}
		c := newPinned[C.VkVideoEncodeAV1SessionParametersCreateInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_SESSION_PARAMETERS_CREATE_INFO_KHR
		c.pStdSequenceHeader = (*C.StdVideoAV1SequenceHeader)(unsafe.Pointer(info.StdSequenceHeader))
		pinStd(pinner, info.StdSequenceHeader)
		c.pStdDecoderModelInfo = (*C.StdVideoEncodeAV1DecoderModelInfo)(unsafe.Pointer(info.StdDecoderModelInfo))
		pinStd(pinner, info.StdDecoderModelInfo)
		c.stdOperatingPointCount = C.uint32_t(len(info.StdOperatingPoints))
		c.pStdOperatingPoints = (*C.StdVideoEncodeAV1OperatingPointInfo)(stdSlicePtr(pinner, info.StdOperatingPoints))
		return unsafe.Pointer(c), nil
	}
}

// buildCVideoSessionParametersCreateInfo converts createInfo; everything it
// refers to is pinned.
func buildCVideoSessionParametersCreateInfo(createInfo *VideoSessionParametersCreateInfo, pinner *runtime.Pinner) (C.VkVideoSessionParametersCreateInfoKHR, error) {
	var c C.VkVideoSessionParametersCreateInfoKHR
	codecInfo, err := createInfo.buildCCodecInfo(pinner)
	if err != nil {
		return c, err
	}
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_SESSION_PARAMETERS_CREATE_INFO_KHR
	c.pNext = codecInfo
	c.videoSessionParametersTemplate = C.VkVideoSessionParametersKHR(createInfo.VideoSessionParameters)
	c.videoSession = C.VkVideoSessionKHR(createInfo.VideoSession)
	if createInfo.EncodeQualityLevel != 0 {
		if createInfo.EncodeH264 == nil && createInfo.EncodeH265 == nil && createInfo.EncodeAV1 == nil {
			return c, NewValidationError("createInfo.EncodeQualityLevel", "is only valid for encode sessions")
		}
		quality := newPinned[C.VkVideoEncodeQualityLevelInfoKHR](pinner)
		quality.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_QUALITY_LEVEL_INFO_KHR
		quality.qualityLevel = C.uint32_t(createInfo.EncodeQualityLevel)
		quality.pNext = c.pNext
		c.pNext = unsafe.Pointer(quality)
	}
	return c, nil
}

// VideoSessionParametersUpdateInfo contains update information for video
// session parameters. At most one codec field may be set, matching the codec
// operation of the video session. AV1 parameter objects cannot be updated.
type VideoSessionParametersUpdateInfo struct {
	// UpdateSequenceCount must be 1 for the first update of an object and
	// increase by 1 with every further one.
	UpdateSequenceCount uint32

	// The parameter sets to add; their IDs must not be in use yet.
	DecodeH264 *VideoH264ParameterSets
	DecodeH265 *VideoH265ParameterSets
	EncodeH264 *VideoH264ParameterSets
	EncodeH265 *VideoH265ParameterSets
}

// buildCVideoSessionParametersUpdateInfo converts updateInfo; everything it
// refers to is pinned.
func buildCVideoSessionParametersUpdateInfo(updateInfo *VideoSessionParametersUpdateInfo, pinner *runtime.Pinner) (C.VkVideoSessionParametersUpdateInfoKHR, error) {
	var c C.VkVideoSessionParametersUpdateInfoKHR
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_SESSION_PARAMETERS_UPDATE_INFO_KHR
	c.updateSequenceCount = C.uint32_t(updateInfo.UpdateSequenceCount)
	set := 0
	if updateInfo.DecodeH264 != nil {
		c.pNext, set = updateInfo.DecodeH264.buildC(false, pinner), set+1
	}
	if updateInfo.DecodeH265 != nil {
		c.pNext, set = updateInfo.DecodeH265.buildC(false, pinner), set+1
	}
	if updateInfo.EncodeH264 != nil {
		c.pNext, set = updateInfo.EncodeH264.buildC(true, pinner), set+1
	}
	if updateInfo.EncodeH265 != nil {
		c.pNext, set = updateInfo.EncodeH265.buildC(true, pinner), set+1
	}
	if set > 1 {
		return c, NewValidationError("updateInfo", "must not set more than one codec-specific field")
	}
	return c, nil
}

// VideoEncodeH264SessionParametersGetInfo selects the H.264 parameter sets to
// encode.
type VideoEncodeH264SessionParametersGetInfo struct {
	WriteStdSPS bool
	WriteStdPPS bool
	StdSPSID    uint32
	StdPPSID    uint32
}

// VideoEncodeH265SessionParametersGetInfo selects the H.265 parameter sets to
// encode.
type VideoEncodeH265SessionParametersGetInfo struct {
	WriteStdVPS bool
	WriteStdSPS bool
	WriteStdPPS bool
	StdVPSID    uint32
	StdSPSID    uint32
	StdPPSID    uint32
}

// VideoEncodeSessionParametersGetInfo selects what
// GetEncodedVideoSessionParameters returns. H264 or H265 must be set for
// sessions of that codec; both stay nil for AV1.
type VideoEncodeSessionParametersGetInfo struct {
	VideoSessionParameters VideoSessionParameters
	H264                   *VideoEncodeH264SessionParametersGetInfo
	H265                   *VideoEncodeH265SessionParametersGetInfo
}

// EncodedVideoSessionParameters holds parameter sets in bitstream form.
type EncodedVideoSessionParameters struct {
	// Data is the bitstream to put in front of the encoded pictures.
	Data []byte

	// HasOverrides reports that the driver changed some parameters. The other
	// fields tell which H.264 or H.265 parameter sets are affected.
	HasOverrides       bool
	HasStdVPSOverrides bool
	HasStdSPSOverrides bool
	HasStdPPSOverrides bool
}

// GetEncodedVideoSessionParameters returns the parameter sets of an encode
// session in the form they must appear in the bitstream. Drivers may override
// parameters, so prefer the result over writing the headers yourself.
func GetEncodedVideoSessionParameters(device Device, getInfo *VideoEncodeSessionParametersGetInfo) (*EncodedVideoSessionParameters, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if getInfo == nil {
		return nil, NewValidationError("getInfo", "cannot be nil")
	}
	if getInfo.VideoSessionParameters == VideoSessionParameters(NullHandle) {
		return nil, NewValidationError("getInfo.VideoSessionParameters", "cannot be null")
	}
	if getInfo.H264 != nil && getInfo.H265 != nil {
		return nil, NewValidationError("getInfo", "must not set both H264 and H265")
	}
	funcs, err := CreateVideoDeviceFunctions(device)
	if err != nil {
		return nil, err
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	var cInfo C.VkVideoEncodeSessionParametersGetInfoKHR
	cInfo.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_SESSION_PARAMETERS_GET_INFO_KHR
	cInfo.videoSessionParameters = C.VkVideoSessionParametersKHR(getInfo.VideoSessionParameters)
	var cFeedback C.VkVideoEncodeSessionParametersFeedbackInfoKHR
	cFeedback.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_SESSION_PARAMETERS_FEEDBACK_INFO_KHR

	var h264Feedback *C.VkVideoEncodeH264SessionParametersFeedbackInfoKHR
	if h := getInfo.H264; h != nil {
		c := newPinned[C.VkVideoEncodeH264SessionParametersGetInfoKHR](&pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_SESSION_PARAMETERS_GET_INFO_KHR
		c.writeStdSPS = boolToVkBool32(h.WriteStdSPS)
		c.writeStdPPS = boolToVkBool32(h.WriteStdPPS)
		c.stdSPSId = C.uint32_t(h.StdSPSID)
		c.stdPPSId = C.uint32_t(h.StdPPSID)
		cInfo.pNext = unsafe.Pointer(c)
		h264Feedback = newPinned[C.VkVideoEncodeH264SessionParametersFeedbackInfoKHR](&pinner)
		h264Feedback.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_SESSION_PARAMETERS_FEEDBACK_INFO_KHR
		cFeedback.pNext = unsafe.Pointer(h264Feedback)
	}
	var h265Feedback *C.VkVideoEncodeH265SessionParametersFeedbackInfoKHR
	if h := getInfo.H265; h != nil {
		c := newPinned[C.VkVideoEncodeH265SessionParametersGetInfoKHR](&pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_SESSION_PARAMETERS_GET_INFO_KHR
		c.writeStdVPS = boolToVkBool32(h.WriteStdVPS)
		c.writeStdSPS = boolToVkBool32(h.WriteStdSPS)
		c.writeStdPPS = boolToVkBool32(h.WriteStdPPS)
		c.stdVPSId = C.uint32_t(h.StdVPSID)
		c.stdSPSId = C.uint32_t(h.StdSPSID)
		c.stdPPSId = C.uint32_t(h.StdPPSID)
		cInfo.pNext = unsafe.Pointer(c)
		h265Feedback = newPinned[C.VkVideoEncodeH265SessionParametersFeedbackInfoKHR](&pinner)
		h265Feedback.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_SESSION_PARAMETERS_FEEDBACK_INFO_KHR
		cFeedback.pNext = unsafe.Pointer(h265Feedback)
	}

	var size C.size_t
	result := Result(C.call_vkGetEncodedVideoSessionParametersKHR(funcs.getEncodedSessionParameters, C.VkDevice(device), &cInfo, nil, &size, nil))
	if result != Success {
		return nil, NewVulkanError(result, "GetEncodedVideoSessionParameters", "failed to get the size of the encoded parameters")
	}
	data := make([]byte, int(size)+1) // never empty, so that &data[0] is valid
	result = Result(C.call_vkGetEncodedVideoSessionParametersKHR(funcs.getEncodedSessionParameters, C.VkDevice(device), &cInfo, &cFeedback, &size, unsafe.Pointer(&data[0])))
	if result != Success {
		return nil, NewVulkanError(result, "GetEncodedVideoSessionParameters", "failed to get the encoded parameters")
	}

	encoded := &EncodedVideoSessionParameters{Data: data[:size], HasOverrides: vkBool32ToBool(cFeedback.hasOverrides)}
	if h264Feedback != nil {
		encoded.HasStdSPSOverrides = vkBool32ToBool(h264Feedback.hasStdSPSOverrides)
		encoded.HasStdPPSOverrides = vkBool32ToBool(h264Feedback.hasStdPPSOverrides)
	}
	if h265Feedback != nil {
		encoded.HasStdVPSOverrides = vkBool32ToBool(h265Feedback.hasStdVPSOverrides)
		encoded.HasStdSPSOverrides = vkBool32ToBool(h265Feedback.hasStdSPSOverrides)
		encoded.HasStdPPSOverrides = vkBool32ToBool(h265Feedback.hasStdPPSOverrides)
	}
	return encoded, nil
}
