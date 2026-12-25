package vulkan

/*
#include <vulkan/vulkan.h>
#include "video_av1_compat.h"
*/
import "C"

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"
)

// VideoEncodeRateControlMode represents video encode rate control modes
type VideoEncodeRateControlMode uint32

const (
	VideoEncodeRateControlModeDefault  VideoEncodeRateControlMode = 0
	VideoEncodeRateControlModeDisabled VideoEncodeRateControlMode = 1 // VK_VIDEO_ENCODE_RATE_CONTROL_MODE_DISABLED_BIT_KHR
	VideoEncodeRateControlModeCBR      VideoEncodeRateControlMode = 2 // VK_VIDEO_ENCODE_RATE_CONTROL_MODE_CBR_BIT_KHR
	VideoEncodeRateControlModeVBR      VideoEncodeRateControlMode = 4 // VK_VIDEO_ENCODE_RATE_CONTROL_MODE_VBR_BIT_KHR
)

// VideoEncodeRateControlInfo configures the rate control of an encode session.
// Pass it to CmdControlVideoCoding to apply it, and to every later
// CmdBeginVideoCoding of the session, because Vulkan requires each video coding
// scope to state the rate control that is currently in effect.
//
// For VideoEncodeRateControlModeCBR and VideoEncodeRateControlModeVBR, either
// list the rate control layers in Layers, or leave Layers empty and set the
// bitrate and frame rate fields to describe a single layer. The other modes
// have no layers and ignore those fields.
type VideoEncodeRateControlInfo struct {
	Mode VideoEncodeRateControlMode

	// LayerCount may be left 0; otherwise it must match the number of layers.
	LayerCount uint32

	// Bitrates are in bits per second. A MaxBitrate of 0 means AverageBitrate.
	AverageBitrate       uint64
	MaxBitrate           uint64
	FrameRateNumerator   uint32
	FrameRateDenominator uint32

	// VirtualBufferSize and InitialBufferFill are in milliseconds.
	VirtualBufferSize uint64
	InitialBufferFill uint64

	Layers []VideoEncodeRateControlLayer

	// Codec-specific settings. At most the field matching the session's codec
	// may be set. It is required for GopRemainingFrames and for QP or frame size
	// limits in Layers.
	H264 *VideoEncodeH264RateControlInfo
	H265 *VideoEncodeH265RateControlInfo
	AV1  *VideoEncodeAV1RateControlInfo
}

// VideoEncodeRateControlLayer configures one rate control layer. Layer i
// controls the pictures of temporal layer i.
type VideoEncodeRateControlLayer struct {
	AverageBitrate       uint64
	MaxBitrate           uint64 // 0 means AverageBitrate
	FrameRateNumerator   uint32
	FrameRateDenominator uint32

	// Optional limits; nil leaves them to the driver.
	MinQp        *VideoEncodeQp
	MaxQp        *VideoEncodeQp
	MaxFrameSize *VideoEncodeFrameSize
}

// VideoEncodeQp holds one quantization parameter per picture type. For AV1 the
// values are quantizer indices of the intra, predictive and bipredictive rate
// control groups.
type VideoEncodeQp struct {
	I int32
	P int32
	B int32
}

// VideoEncodeFrameSize holds one size in bytes per picture type. For AV1 the
// types are the intra, predictive and bipredictive rate control groups.
type VideoEncodeFrameSize struct {
	I uint32
	P uint32
	B uint32
}

// VideoEncodeH264RateControlFlags holds H.264 rate control flags.
type VideoEncodeH264RateControlFlags uint32

const (
	VideoEncodeH264RateControlAttemptHrdComplianceBit       VideoEncodeH264RateControlFlags = C.VK_VIDEO_ENCODE_H264_RATE_CONTROL_ATTEMPT_HRD_COMPLIANCE_BIT_KHR
	VideoEncodeH264RateControlRegularGopBit                 VideoEncodeH264RateControlFlags = C.VK_VIDEO_ENCODE_H264_RATE_CONTROL_REGULAR_GOP_BIT_KHR
	VideoEncodeH264RateControlReferencePatternFlatBit       VideoEncodeH264RateControlFlags = C.VK_VIDEO_ENCODE_H264_RATE_CONTROL_REFERENCE_PATTERN_FLAT_BIT_KHR
	VideoEncodeH264RateControlReferencePatternDyadicBit     VideoEncodeH264RateControlFlags = C.VK_VIDEO_ENCODE_H264_RATE_CONTROL_REFERENCE_PATTERN_DYADIC_BIT_KHR
	VideoEncodeH264RateControlTemporalLayerPatternDyadicBit VideoEncodeH264RateControlFlags = C.VK_VIDEO_ENCODE_H264_RATE_CONTROL_TEMPORAL_LAYER_PATTERN_DYADIC_BIT_KHR
)

// VideoEncodeH264RateControlInfo describes the H.264 GOP structure to the rate
// control (VkVideoEncodeH264RateControlInfoKHR).
type VideoEncodeH264RateControlInfo struct {
	Flags                  VideoEncodeH264RateControlFlags
	GopFrameCount          uint32
	IdrPeriod              uint32
	ConsecutiveBFrameCount uint32
	TemporalLayerCount     uint32
}

// VideoEncodeH265RateControlFlags holds H.265 rate control flags.
type VideoEncodeH265RateControlFlags uint32

const (
	VideoEncodeH265RateControlAttemptHrdComplianceBit          VideoEncodeH265RateControlFlags = C.VK_VIDEO_ENCODE_H265_RATE_CONTROL_ATTEMPT_HRD_COMPLIANCE_BIT_KHR
	VideoEncodeH265RateControlRegularGopBit                    VideoEncodeH265RateControlFlags = C.VK_VIDEO_ENCODE_H265_RATE_CONTROL_REGULAR_GOP_BIT_KHR
	VideoEncodeH265RateControlReferencePatternFlatBit          VideoEncodeH265RateControlFlags = C.VK_VIDEO_ENCODE_H265_RATE_CONTROL_REFERENCE_PATTERN_FLAT_BIT_KHR
	VideoEncodeH265RateControlReferencePatternDyadicBit        VideoEncodeH265RateControlFlags = C.VK_VIDEO_ENCODE_H265_RATE_CONTROL_REFERENCE_PATTERN_DYADIC_BIT_KHR
	VideoEncodeH265RateControlTemporalSubLayerPatternDyadicBit VideoEncodeH265RateControlFlags = C.VK_VIDEO_ENCODE_H265_RATE_CONTROL_TEMPORAL_SUB_LAYER_PATTERN_DYADIC_BIT_KHR
)

// VideoEncodeH265RateControlInfo describes the H.265 GOP structure to the rate
// control (VkVideoEncodeH265RateControlInfoKHR).
type VideoEncodeH265RateControlInfo struct {
	Flags                  VideoEncodeH265RateControlFlags
	GopFrameCount          uint32
	IdrPeriod              uint32
	ConsecutiveBFrameCount uint32
	SubLayerCount          uint32
}

// VideoEncodeAV1RateControlFlags holds AV1 rate control flags.
type VideoEncodeAV1RateControlFlags uint32

const (
	VideoEncodeAV1RateControlRegularGopBit                 VideoEncodeAV1RateControlFlags = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_REGULAR_GOP_BIT_KHR
	VideoEncodeAV1RateControlTemporalLayerPatternDyadicBit VideoEncodeAV1RateControlFlags = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_TEMPORAL_LAYER_PATTERN_DYADIC_BIT_KHR
	VideoEncodeAV1RateControlReferencePatternFlatBit       VideoEncodeAV1RateControlFlags = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_REFERENCE_PATTERN_FLAT_BIT_KHR
	VideoEncodeAV1RateControlReferencePatternDyadicBit     VideoEncodeAV1RateControlFlags = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_REFERENCE_PATTERN_DYADIC_BIT_KHR
)

// VideoEncodeAV1RateControlInfo describes the AV1 GOP structure to the rate
// control (VkVideoEncodeAV1RateControlInfoKHR).
type VideoEncodeAV1RateControlInfo struct {
	Flags                             VideoEncodeAV1RateControlFlags
	GopFrameCount                     uint32
	KeyFramePeriod                    uint32
	ConsecutiveBipredictiveFrameCount uint32
	TemporalLayerCount                uint32
}

// VideoEncodeGopRemainingFrames tells the rate control how many frames of each
// type are left in the current GOP. Some encoders require it (see
// RequiresGopRemainingFrames in the encode capabilities).
type VideoEncodeGopRemainingFrames struct {
	I uint32
	P uint32
	B uint32
}

// codecOperation returns the encode operation of the codec-specific settings,
// or VideoCodecOperationNone if there are none.
func (info *VideoEncodeRateControlInfo) codecOperation(field string) (VideoCodecOperationFlags, error) {
	op := VideoCodecOperationNone
	set := 0
	if info.H264 != nil {
		op, set = VideoCodecOperationEncodeH264Bit, set+1
	}
	if info.H265 != nil {
		op, set = VideoCodecOperationEncodeH265Bit, set+1
	}
	if info.AV1 != nil {
		op, set = VideoCodecOperationEncodeAV1Bit, set+1
	}
	if set > 1 {
		return VideoCodecOperationNone, NewValidationError(field, "must not set more than one of H264, H265 and AV1")
	}
	return op, nil
}

// validateFor checks the settings for use with a session of codec op.
func (info *VideoEncodeRateControlInfo) validateFor(op VideoCodecOperationFlags, field string) error {
	infoOp, err := info.codecOperation(field)
	if err != nil {
		return err
	}
	if infoOp != VideoCodecOperationNone && infoOp != op {
		return NewValidationError(field, "has settings for a different codec than the session")
	}
	_, err = info.layers(field)
	return err
}

// layers returns the validated layers of the rate control mode.
func (info *VideoEncodeRateControlInfo) layers(field string) ([]VideoEncodeRateControlLayer, error) {
	var layers []VideoEncodeRateControlLayer
	switch info.Mode {
	case VideoEncodeRateControlModeDefault, VideoEncodeRateControlModeDisabled:
		if len(info.Layers) > 0 {
			return nil, NewValidationError(field+".Layers", "must be empty for the default and disabled modes")
		}
		return nil, nil
	case VideoEncodeRateControlModeCBR, VideoEncodeRateControlModeVBR:
		layers = append(layers, info.Layers...)
		if len(layers) == 0 {
			layers = []VideoEncodeRateControlLayer{{
				AverageBitrate:       info.AverageBitrate,
				MaxBitrate:           info.MaxBitrate,
				FrameRateNumerator:   info.FrameRateNumerator,
				FrameRateDenominator: info.FrameRateDenominator,
			}}
		}
	default:
		return nil, NewValidationError(field+".Mode", "must be a single rate control mode")
	}

	if info.LayerCount != 0 && info.LayerCount != uint32(len(layers)) {
		return nil, NewValidationError(field+".LayerCount", "does not match the number of layers")
	}
	for i := range layers {
		layer := &layers[i]
		layerField := field
		if len(info.Layers) > 0 {
			layerField = fmt.Sprintf("%s.Layers[%d]", field, i)
		}
		if layer.AverageBitrate == 0 {
			return nil, NewValidationError(layerField+".AverageBitrate", "must be greater than 0")
		}
		if layer.MaxBitrate == 0 {
			layer.MaxBitrate = layer.AverageBitrate
		}
		if layer.MaxBitrate < layer.AverageBitrate {
			return nil, NewValidationError(layerField+".MaxBitrate", "must not be less than AverageBitrate")
		}
		if info.Mode == VideoEncodeRateControlModeCBR && layer.MaxBitrate != layer.AverageBitrate {
			return nil, NewValidationError(layerField+".MaxBitrate", "must equal AverageBitrate for constant bitrate")
		}
		if layer.FrameRateNumerator == 0 || layer.FrameRateDenominator == 0 {
			return nil, NewValidationError(layerField+".FrameRateNumerator", "frame rate must be greater than 0")
		}
	}
	if info.VirtualBufferSize == 0 || info.VirtualBufferSize > math.MaxUint32 {
		return nil, NewValidationError(field+".VirtualBufferSize", "must be greater than 0 and fit in 32 bits (milliseconds)")
	}
	if info.InitialBufferFill > info.VirtualBufferSize {
		return nil, NewValidationError(field+".InitialBufferFill", "must not exceed VirtualBufferSize")
	}
	return layers, nil
}

// buildCLimits returns the pinned codec-specific layer struct holding the QP
// and frame size limits, or nil if the layer has none.
func (layer *VideoEncodeRateControlLayer) buildCLimits(op VideoCodecOperationFlags, pinner *runtime.Pinner) unsafe.Pointer {
	minQp, maxQp, maxFrameSize := layer.MinQp, layer.MaxQp, layer.MaxFrameSize
	switch op {
	case VideoCodecOperationEncodeH264Bit:
		c := newPinned[C.VkVideoEncodeH264RateControlLayerInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_RATE_CONTROL_LAYER_INFO_KHR
		if minQp != nil {
			c.useMinQp = C.VK_TRUE
			c.minQp = C.VkVideoEncodeH264QpKHR{C.int32_t(minQp.I), C.int32_t(minQp.P), C.int32_t(minQp.B)}
		}
		if maxQp != nil {
			c.useMaxQp = C.VK_TRUE
			c.maxQp = C.VkVideoEncodeH264QpKHR{C.int32_t(maxQp.I), C.int32_t(maxQp.P), C.int32_t(maxQp.B)}
		}
		if maxFrameSize != nil {
			c.useMaxFrameSize = C.VK_TRUE
			c.maxFrameSize = C.VkVideoEncodeH264FrameSizeKHR{C.uint32_t(maxFrameSize.I), C.uint32_t(maxFrameSize.P), C.uint32_t(maxFrameSize.B)}
		}
		return unsafe.Pointer(c)
	case VideoCodecOperationEncodeH265Bit:
		c := newPinned[C.VkVideoEncodeH265RateControlLayerInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_RATE_CONTROL_LAYER_INFO_KHR
		if minQp != nil {
			c.useMinQp = C.VK_TRUE
			c.minQp = C.VkVideoEncodeH265QpKHR{C.int32_t(minQp.I), C.int32_t(minQp.P), C.int32_t(minQp.B)}
		}
		if maxQp != nil {
			c.useMaxQp = C.VK_TRUE
			c.maxQp = C.VkVideoEncodeH265QpKHR{C.int32_t(maxQp.I), C.int32_t(maxQp.P), C.int32_t(maxQp.B)}
		}
		if maxFrameSize != nil {
			c.useMaxFrameSize = C.VK_TRUE
			c.maxFrameSize = C.VkVideoEncodeH265FrameSizeKHR{C.uint32_t(maxFrameSize.I), C.uint32_t(maxFrameSize.P), C.uint32_t(maxFrameSize.B)}
		}
		return unsafe.Pointer(c)
	case VideoCodecOperationEncodeAV1Bit:
		c := newPinned[C.VkVideoEncodeAV1RateControlLayerInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_RATE_CONTROL_LAYER_INFO_KHR
		if minQp != nil {
			c.useMinQIndex = C.VK_TRUE
			c.minQIndex = C.VkVideoEncodeAV1QIndexKHR{C.uint32_t(minQp.I), C.uint32_t(minQp.P), C.uint32_t(minQp.B)}
		}
		if maxQp != nil {
			c.useMaxQIndex = C.VK_TRUE
			c.maxQIndex = C.VkVideoEncodeAV1QIndexKHR{C.uint32_t(maxQp.I), C.uint32_t(maxQp.P), C.uint32_t(maxQp.B)}
		}
		if maxFrameSize != nil {
			c.useMaxFrameSize = C.VK_TRUE
			c.maxFrameSize = C.VkVideoEncodeAV1FrameSizeKHR{C.uint32_t(maxFrameSize.I), C.uint32_t(maxFrameSize.P), C.uint32_t(maxFrameSize.B)}
		}
		return unsafe.Pointer(c)
	}
	return nil
}

// buildC returns the pinned rate control struct with its codec-specific chain,
// whose last pNext is next.
func (info *VideoEncodeRateControlInfo) buildC(field string, next unsafe.Pointer, pinner *runtime.Pinner) (*C.VkVideoEncodeRateControlInfoKHR, error) {
	op, err := info.codecOperation(field)
	if err != nil {
		return nil, err
	}
	layers, err := info.layers(field)
	if err != nil {
		return nil, err
	}

	c := newPinned[C.VkVideoEncodeRateControlInfoKHR](pinner)
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_RATE_CONTROL_INFO_KHR
	c.pNext = next
	c.rateControlMode = C.VkVideoEncodeRateControlModeFlagBitsKHR(info.Mode)

	if len(layers) > 0 {
		cLayers := make([]C.VkVideoEncodeRateControlLayerInfoKHR, len(layers))
		pinner.Pin(&cLayers[0])
		for i := range layers {
			layer := &layers[i]
			cLayers[i].sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_RATE_CONTROL_LAYER_INFO_KHR
			cLayers[i].averageBitrate = C.uint64_t(layer.AverageBitrate)
			cLayers[i].maxBitrate = C.uint64_t(layer.MaxBitrate)
			cLayers[i].frameRateNumerator = C.uint32_t(layer.FrameRateNumerator)
			cLayers[i].frameRateDenominator = C.uint32_t(layer.FrameRateDenominator)
			if layer.MinQp != nil || layer.MaxQp != nil || layer.MaxFrameSize != nil {
				if op == VideoCodecOperationNone {
					return nil, NewValidationError(fmt.Sprintf("%s.Layers[%d]", field, i), "QP and frame size limits require H264, H265 or AV1 to be set")
				}
				cLayers[i].pNext = layer.buildCLimits(op, pinner)
			}
		}
		c.layerCount = C.uint32_t(len(cLayers))
		c.pLayers = &cLayers[0]
		c.virtualBufferSizeInMs = C.uint32_t(info.VirtualBufferSize)
		c.initialVirtualBufferSizeInMs = C.uint32_t(info.InitialBufferFill)
	}

	if h := info.H264; h != nil {
		codec := newPinned[C.VkVideoEncodeH264RateControlInfoKHR](pinner)
		codec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_RATE_CONTROL_INFO_KHR
		codec.pNext = c.pNext
		codec.flags = C.VkVideoEncodeH264RateControlFlagsKHR(h.Flags)
		codec.gopFrameCount = C.uint32_t(h.GopFrameCount)
		codec.idrPeriod = C.uint32_t(h.IdrPeriod)
		codec.consecutiveBFrameCount = C.uint32_t(h.ConsecutiveBFrameCount)
		codec.temporalLayerCount = C.uint32_t(h.TemporalLayerCount)
		c.pNext = unsafe.Pointer(codec)
	}
	if h := info.H265; h != nil {
		codec := newPinned[C.VkVideoEncodeH265RateControlInfoKHR](pinner)
		codec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_RATE_CONTROL_INFO_KHR
		codec.pNext = c.pNext
		codec.flags = C.VkVideoEncodeH265RateControlFlagsKHR(h.Flags)
		codec.gopFrameCount = C.uint32_t(h.GopFrameCount)
		codec.idrPeriod = C.uint32_t(h.IdrPeriod)
		codec.consecutiveBFrameCount = C.uint32_t(h.ConsecutiveBFrameCount)
		codec.subLayerCount = C.uint32_t(h.SubLayerCount)
		c.pNext = unsafe.Pointer(codec)
	}
	if a := info.AV1; a != nil {
		codec := newPinned[C.VkVideoEncodeAV1RateControlInfoKHR](pinner)
		codec.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_RATE_CONTROL_INFO_KHR
		codec.pNext = c.pNext
		codec.flags = C.VkVideoEncodeAV1RateControlFlagsKHR(a.Flags)
		codec.gopFrameCount = C.uint32_t(a.GopFrameCount)
		codec.keyFramePeriod = C.uint32_t(a.KeyFramePeriod)
		codec.consecutiveBipredictiveFrameCount = C.uint32_t(a.ConsecutiveBipredictiveFrameCount)
		codec.temporalLayerCount = C.uint32_t(a.TemporalLayerCount)
		c.pNext = unsafe.Pointer(codec)
	}
	return c, nil
}

// buildC returns the pinned struct of the given codec.
func (frames *VideoEncodeGopRemainingFrames) buildC(op VideoCodecOperationFlags, pinner *runtime.Pinner) unsafe.Pointer {
	switch op {
	case VideoCodecOperationEncodeH264Bit:
		c := newPinned[C.VkVideoEncodeH264GopRemainingFrameInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_GOP_REMAINING_FRAME_INFO_KHR
		c.useGopRemainingFrames = C.VK_TRUE
		c.gopRemainingI, c.gopRemainingP, c.gopRemainingB = C.uint32_t(frames.I), C.uint32_t(frames.P), C.uint32_t(frames.B)
		return unsafe.Pointer(c)
	case VideoCodecOperationEncodeH265Bit:
		c := newPinned[C.VkVideoEncodeH265GopRemainingFrameInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_GOP_REMAINING_FRAME_INFO_KHR
		c.useGopRemainingFrames = C.VK_TRUE
		c.gopRemainingI, c.gopRemainingP, c.gopRemainingB = C.uint32_t(frames.I), C.uint32_t(frames.P), C.uint32_t(frames.B)
		return unsafe.Pointer(c)
	case VideoCodecOperationEncodeAV1Bit:
		c := newPinned[C.VkVideoEncodeAV1GopRemainingFrameInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_GOP_REMAINING_FRAME_INFO_KHR
		c.useGopRemainingFrames = C.VK_TRUE
		c.gopRemainingIntra, c.gopRemainingPredictive, c.gopRemainingBipredictive = C.uint32_t(frames.I), C.uint32_t(frames.P), C.uint32_t(frames.B)
		return unsafe.Pointer(c)
	}
	return nil
}

// VideoBeginCodingInfo contains video begin coding information
type VideoBeginCodingInfo struct {
	VideoSession           VideoSession
	VideoSessionParameters VideoSessionParameters

	// ReferenceSlots lists every picture that is used as a reference or
	// reconstructed picture before CmdEndVideoCoding.
	ReferenceSlots []VideoReferenceSlot

	// RateControl is the rate control currently in effect for an encode
	// session. It is required once CmdControlVideoCoding has set a mode other
	// than VideoEncodeRateControlModeDefault, also for the scope that changes it
	// again, and must match what was set.
	RateControl *VideoEncodeRateControlInfo

	// GopRemainingFrames is used with RateControl, which must set H264, H265 or
	// AV1.
	GopRemainingFrames *VideoEncodeGopRemainingFrames
}

// buildCVideoBeginCodingInfo converts info; everything it refers to is pinned.
func buildCVideoBeginCodingInfo(info *VideoBeginCodingInfo, pinner *runtime.Pinner) (C.VkVideoBeginCodingInfoKHR, error) {
	var c C.VkVideoBeginCodingInfoKHR
	slots, err := buildCVideoReferenceSlots(info.ReferenceSlots, VideoCodecOperationNone, "beginInfo.ReferenceSlots", pinner)
	if err != nil {
		return c, err
	}
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_BEGIN_CODING_INFO_KHR
	if info.GopRemainingFrames != nil {
		op := VideoCodecOperationNone
		if info.RateControl != nil {
			if op, err = info.RateControl.codecOperation("beginInfo.RateControl"); err != nil {
				return c, err
			}
		}
		if op == VideoCodecOperationNone {
			return c, NewValidationError("beginInfo.GopRemainingFrames", "requires RateControl with H264, H265 or AV1 set")
		}
		c.pNext = info.GopRemainingFrames.buildC(op, pinner)
	}
	if info.RateControl != nil {
		rateControl, err := info.RateControl.buildC("beginInfo.RateControl", c.pNext, pinner)
		if err != nil {
			return c, err
		}
		c.pNext = unsafe.Pointer(rateControl)
	}
	c.videoSession = C.VkVideoSessionKHR(info.VideoSession)
	c.videoSessionParameters = C.VkVideoSessionParametersKHR(info.VideoSessionParameters)
	c.referenceSlotCount = C.uint32_t(len(info.ReferenceSlots))
	c.pReferenceSlots = slots
	return c, nil
}

// VideoCodingControlInfo contains video coding control information
type VideoCodingControlInfo struct {
	// Flags is a combination of VideoCodingControlFlags. A session must be
	// reset with VideoCodingControlResetBit before its first use.
	Flags uint32

	// RateControl is the new rate control of an encode session. Setting it
	// implies VideoCodingControlEncodeRateControlBit.
	RateControl *VideoEncodeRateControlInfo

	// QualityLevel is the new quality level of an encode session. It is used
	// with VideoCodingControlEncodeQualityLevelBit and must be less than
	// MaxQualityLevels of the encode capabilities. Changing it requires setting
	// the rate control as well, because it resets the rate control.
	QualityLevel uint32
}

// buildCVideoCodingControlInfo converts info; everything it refers to is
// pinned.
func buildCVideoCodingControlInfo(info *VideoCodingControlInfo, pinner *runtime.Pinner) (C.VkVideoCodingControlInfoKHR, error) {
	var c C.VkVideoCodingControlInfoKHR
	flags := VideoCodingControlFlags(info.Flags)
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_CODING_CONTROL_INFO_KHR
	if flags&VideoCodingControlEncodeQualityLevelBit != 0 {
		quality := newPinned[C.VkVideoEncodeQualityLevelInfoKHR](pinner)
		quality.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_QUALITY_LEVEL_INFO_KHR
		quality.qualityLevel = C.uint32_t(info.QualityLevel)
		c.pNext = unsafe.Pointer(quality)
	} else if info.QualityLevel != 0 {
		return c, NewValidationError("controlInfo.QualityLevel", "requires VideoCodingControlEncodeQualityLevelBit")
	}
	if info.RateControl != nil {
		rateControl, err := info.RateControl.buildC("controlInfo.RateControl", c.pNext, pinner)
		if err != nil {
			return c, err
		}
		c.pNext = unsafe.Pointer(rateControl)
		flags |= VideoCodingControlEncodeRateControlBit
	} else if flags&VideoCodingControlEncodeRateControlBit != 0 {
		return c, NewValidationError("controlInfo.RateControl", "is required for VideoCodingControlEncodeRateControlBit")
	}
	c.flags = C.VkVideoCodingControlFlagsKHR(flags)
	return c, nil
}
