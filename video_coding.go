package vulkan

/*
#include <vulkan/vulkan.h>
#include "video_av1_compat.h"
*/
import "C"

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

// ============================================================================
// Pinning helpers
// ============================================================================

// newPinned allocates a zero T that may be referenced from Go memory passed to
// C until the pinner is unpinned.
func newPinned[T any](pinner *runtime.Pinner) *T {
	p := new(T)
	pinner.Pin(p)
	return p
}

// pinStd pins a StdVideo struct and everything reachable through its pointer
// fields, as the cgo pointer rules require. A nil pointer is allowed.
func pinStd[T any](pinner *runtime.Pinner, p *T) {
	if p != nil {
		pinStdValue(pinner, reflect.ValueOf(p))
	}
}

// pinStdSlice is pinStd for every element of a slice.
func pinStdSlice[T any](pinner *runtime.Pinner, s []T) {
	for i := range s {
		pinStdValue(pinner, reflect.ValueOf(&s[i]))
	}
}

func pinStdValue(pinner *runtime.Pinner, p reflect.Value) {
	pinner.Pin(p.Interface())
	if p.Elem().Kind() != reflect.Struct {
		return
	}
	for i := 0; i < p.Elem().NumField(); i++ {
		if field := p.Elem().Field(i); field.Kind() == reflect.Pointer && !field.IsNil() {
			pinStdValue(pinner, field)
		}
	}
}

// pinUint32s copies values to pinned C memory layout. It returns nil for an
// empty slice.
func pinUint32s(pinner *runtime.Pinner, values []uint32) *C.uint32_t {
	if len(values) == 0 {
		return nil
	}
	c := make([]C.uint32_t, len(values))
	for i, v := range values {
		c[i] = C.uint32_t(v)
	}
	pinner.Pin(&c[0])
	return &c[0]
}

// ============================================================================
// Pictures and reference slots
// ============================================================================

// VideoPictureResource contains video picture resource information.
//
// ImageLayout is informational: Vulkan does not take the layout as a parameter,
// but expects the image to be in ImageLayoutVideoDecodeDstKHR,
// ImageLayoutVideoDecodeDpbKHR, ImageLayoutVideoEncodeSrcKHR or
// ImageLayoutVideoEncodeDpbKHR, depending on how the picture is used.
type VideoPictureResource struct {
	ImageView      ImageView
	ImageLayout    ImageLayout
	CodedOffset    Offset2D
	CodedExtent    Extent2D
	BaseArrayLayer uint32
}

func (r *VideoPictureResource) toC() C.VkVideoPictureResourceInfoKHR {
	var c C.VkVideoPictureResourceInfoKHR
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_PICTURE_RESOURCE_INFO_KHR
	c.codedOffset.x = C.int32_t(r.CodedOffset.X)
	c.codedOffset.y = C.int32_t(r.CodedOffset.Y)
	c.codedExtent.width = C.uint32_t(r.CodedExtent.Width)
	c.codedExtent.height = C.uint32_t(r.CodedExtent.Height)
	c.baseArrayLayer = C.uint32_t(r.BaseArrayLayer)
	c.imageViewBinding = C.VkImageView(r.ImageView)
	return c
}

// VideoReferenceSlot describes a slot of the decoded picture buffer (DPB)
// together with the picture it holds.
type VideoReferenceSlot struct {
	// SlotIndex is the index of the DPB slot. In CmdBeginVideoCoding, -1 makes
	// PictureResource available without associating it with a slot yet, as is
	// needed for the picture that a later setup slot activates.
	SlotIndex int32

	// PictureResource is the picture in the slot. It is required for decoding
	// and encoding. In CmdBeginVideoCoding, nil deactivates the slot.
	PictureResource *VideoPictureResource

	// Codec-specific information about the reference picture. The field
	// matching the codec operation is required for decoding and encoding and
	// usually left nil in CmdBeginVideoCoding.
	DecodeH264 *StdVideoDecodeH264ReferenceInfo
	DecodeH265 *StdVideoDecodeH265ReferenceInfo
	DecodeAV1  *StdVideoDecodeAV1ReferenceInfo
	EncodeH264 *StdVideoEncodeH264ReferenceInfo
	EncodeH265 *StdVideoEncodeH265ReferenceInfo
	EncodeAV1  *StdVideoEncodeAV1ReferenceInfo
}

// buildCCodecInfo returns the codec-specific struct to chain into the slot and
// the codec operation it belongs to, or nil if no codec field is set.
func (slot *VideoReferenceSlot) buildCCodecInfo(field string, pinner *runtime.Pinner) (unsafe.Pointer, VideoCodecOperationFlags, error) {
	var info unsafe.Pointer
	op := VideoCodecOperationNone
	set := 0
	if s := slot.DecodeH264; s != nil {
		c := newPinned[C.VkVideoDecodeH264DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoDecodeH264ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationDecodeH264Bit, set+1
	}
	if s := slot.DecodeH265; s != nil {
		c := newPinned[C.VkVideoDecodeH265DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoDecodeH265ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationDecodeH265Bit, set+1
	}
	if s := slot.DecodeAV1; s != nil {
		c := newPinned[C.VkVideoDecodeAV1DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_AV1_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoDecodeAV1ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationDecodeAV1Bit, set+1
	}
	if s := slot.EncodeH264; s != nil {
		c := newPinned[C.VkVideoEncodeH264DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoEncodeH264ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationEncodeH264Bit, set+1
	}
	if s := slot.EncodeH265; s != nil {
		c := newPinned[C.VkVideoEncodeH265DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoEncodeH265ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationEncodeH265Bit, set+1
	}
	if s := slot.EncodeAV1; s != nil {
		c := newPinned[C.VkVideoEncodeAV1DpbSlotInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_DPB_SLOT_INFO_KHR
		c.pStdReferenceInfo = (*C.StdVideoEncodeAV1ReferenceInfo)(unsafe.Pointer(s))
		pinStd(pinner, s)
		info, op, set = unsafe.Pointer(c), VideoCodecOperationEncodeAV1Bit, set+1
	}
	if set > 1 {
		return nil, VideoCodecOperationNone, NewValidationError(field, "must not set more than one codec-specific reference info")
	}
	return info, op, nil
}

// buildCVideoReferenceSlots converts slots to a pinned array. With an op other
// than VideoCodecOperationNone, every slot needs a picture and the reference
// info of that codec operation.
func buildCVideoReferenceSlots(slots []VideoReferenceSlot, op VideoCodecOperationFlags, field string, pinner *runtime.Pinner) (*C.VkVideoReferenceSlotInfoKHR, error) {
	if len(slots) == 0 {
		return nil, nil
	}
	cSlots := make([]C.VkVideoReferenceSlotInfoKHR, len(slots))
	pinner.Pin(&cSlots[0])
	for i := range slots {
		slot := &slots[i]
		slotField := fmt.Sprintf("%s[%d]", field, i)
		info, slotOp, err := slot.buildCCodecInfo(slotField, pinner)
		if err != nil {
			return nil, err
		}
		if op != VideoCodecOperationNone {
			if slot.SlotIndex < 0 {
				return nil, NewValidationError(slotField+".SlotIndex", "cannot be negative")
			}
			if slot.PictureResource == nil {
				return nil, NewValidationError(slotField+".PictureResource", "cannot be nil")
			}
			if slotOp != op {
				return nil, NewValidationError(slotField, "must set the reference info matching the codec of the picture")
			}
		}
		cSlots[i].sType = C.VK_STRUCTURE_TYPE_VIDEO_REFERENCE_SLOT_INFO_KHR
		cSlots[i].pNext = info
		cSlots[i].slotIndex = C.int32_t(slot.SlotIndex)
		if slot.PictureResource != nil {
			resource := newPinned[C.VkVideoPictureResourceInfoKHR](pinner)
			*resource = slot.PictureResource.toC()
			cSlots[i].pPictureResource = resource
		}
	}
	return &cSlots[0], nil
}

// buildCVideoSetupSlot converts an optional setup slot.
func buildCVideoSetupSlot(slot *VideoReferenceSlot, op VideoCodecOperationFlags, field string, pinner *runtime.Pinner) (*C.VkVideoReferenceSlotInfoKHR, error) {
	if slot == nil {
		return nil, nil
	}
	return buildCVideoReferenceSlots([]VideoReferenceSlot{*slot}, op, field, pinner)
}

// ============================================================================
// Decoding
// ============================================================================

// VideoDecodeH264PictureInfo holds the H.264 parameters of a picture to decode
// (VkVideoDecodeH264PictureInfoKHR). SliceOffsets are the offsets of the slices
// within the source buffer range.
type VideoDecodeH264PictureInfo struct {
	StdPictureInfo *StdVideoDecodeH264PictureInfo
	SliceOffsets   []uint32
}

// VideoDecodeH265PictureInfo holds the H.265 parameters of a picture to decode
// (VkVideoDecodeH265PictureInfoKHR). SliceSegmentOffsets are the offsets of the
// slice segments within the source buffer range.
type VideoDecodeH265PictureInfo struct {
	StdPictureInfo      *StdVideoDecodeH265PictureInfo
	SliceSegmentOffsets []uint32
}

// VideoAV1ReferencesPerFrame is the number of AV1 reference names
// (VK_MAX_VIDEO_AV1_REFERENCES_PER_FRAME_KHR).
const VideoAV1ReferencesPerFrame = 7

// VideoDecodeAV1PictureInfo holds the AV1 parameters of a picture to decode
// (VkVideoDecodeAV1PictureInfoKHR).
type VideoDecodeAV1PictureInfo struct {
	StdPictureInfo *StdVideoDecodeAV1PictureInfo

	// ReferenceNameSlotIndices maps each reference name, starting with
	// LAST_FRAME, to a DPB slot. Unused names must be -1, not 0.
	ReferenceNameSlotIndices [VideoAV1ReferencesPerFrame]int32

	// FrameHeaderOffset and TileOffsets are offsets within the source buffer
	// range; TileSizes has one entry per tile offset.
	FrameHeaderOffset uint32
	TileOffsets       []uint32
	TileSizes         []uint32
}

// VideoDecodeInfo contains parameters for video decode operations. Exactly one
// of H264, H265 and AV1 must be set, matching the codec of the video session.
type VideoDecodeInfo struct {
	SrcBuffer          Buffer
	SrcBufferOffset    DeviceSize
	SrcBufferRange     DeviceSize
	DstPictureResource VideoPictureResource

	// SetupReferenceSlot is the DPB slot the decoded picture is stored in, so
	// that later pictures can refer to it. Its picture resource must have been
	// listed in CmdBeginVideoCoding. If the decoder can only output to the DPB
	// (VideoDecodeCapabilityDpbAndOutputCoincideBit), it is the same picture as
	// DstPictureResource.
	SetupReferenceSlot *VideoReferenceSlot

	// ReferenceSlots are the pictures this one is predicted from.
	ReferenceSlots []VideoReferenceSlot

	H264 *VideoDecodeH264PictureInfo
	H265 *VideoDecodeH265PictureInfo
	AV1  *VideoDecodeAV1PictureInfo
}

// buildCCodecInfo returns the codec-specific picture info to chain and the
// codec operation it belongs to.
func (info *VideoDecodeInfo) buildCCodecInfo(pinner *runtime.Pinner) (unsafe.Pointer, VideoCodecOperationFlags, error) {
	fail := func(field, reason string) (unsafe.Pointer, VideoCodecOperationFlags, error) {
		return nil, VideoCodecOperationNone, NewValidationError(field, reason)
	}
	switch {
	case info.H264 != nil && info.H265 == nil && info.AV1 == nil:
		p := info.H264
		if p.StdPictureInfo == nil {
			return fail("decodeInfo.H264.StdPictureInfo", "cannot be nil")
		}
		if len(p.SliceOffsets) == 0 {
			return fail("decodeInfo.H264.SliceOffsets", "cannot be empty")
		}
		c := newPinned[C.VkVideoDecodeH264PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H264_PICTURE_INFO_KHR
		c.pStdPictureInfo = (*C.StdVideoDecodeH264PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		c.sliceCount = C.uint32_t(len(p.SliceOffsets))
		c.pSliceOffsets = pinUint32s(pinner, p.SliceOffsets)
		return unsafe.Pointer(c), VideoCodecOperationDecodeH264Bit, nil

	case info.H265 != nil && info.H264 == nil && info.AV1 == nil:
		p := info.H265
		if p.StdPictureInfo == nil {
			return fail("decodeInfo.H265.StdPictureInfo", "cannot be nil")
		}
		if len(p.SliceSegmentOffsets) == 0 {
			return fail("decodeInfo.H265.SliceSegmentOffsets", "cannot be empty")
		}
		c := newPinned[C.VkVideoDecodeH265PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_H265_PICTURE_INFO_KHR
		c.pStdPictureInfo = (*C.StdVideoDecodeH265PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		c.sliceSegmentCount = C.uint32_t(len(p.SliceSegmentOffsets))
		c.pSliceSegmentOffsets = pinUint32s(pinner, p.SliceSegmentOffsets)
		return unsafe.Pointer(c), VideoCodecOperationDecodeH265Bit, nil

	case info.AV1 != nil && info.H264 == nil && info.H265 == nil:
		p := info.AV1
		if p.StdPictureInfo == nil {
			return fail("decodeInfo.AV1.StdPictureInfo", "cannot be nil")
		}
		if len(p.TileOffsets) == 0 {
			return fail("decodeInfo.AV1.TileOffsets", "cannot be empty")
		}
		if len(p.TileSizes) != len(p.TileOffsets) {
			return fail("decodeInfo.AV1.TileSizes", "must have one entry per tile offset")
		}
		c := newPinned[C.VkVideoDecodeAV1PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_AV1_PICTURE_INFO_KHR
		c.pStdPictureInfo = (*C.StdVideoDecodeAV1PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		for i, slot := range p.ReferenceNameSlotIndices {
			c.referenceNameSlotIndices[i] = C.int32_t(slot)
		}
		c.frameHeaderOffset = C.uint32_t(p.FrameHeaderOffset)
		c.tileCount = C.uint32_t(len(p.TileOffsets))
		c.pTileOffsets = pinUint32s(pinner, p.TileOffsets)
		c.pTileSizes = pinUint32s(pinner, p.TileSizes)
		return unsafe.Pointer(c), VideoCodecOperationDecodeAV1Bit, nil
	}
	return fail("decodeInfo", "must set exactly one of H264, H265 and AV1")
}

// buildCVideoDecodeInfo converts info; everything it refers to is pinned.
func buildCVideoDecodeInfo(info *VideoDecodeInfo, pinner *runtime.Pinner) (C.VkVideoDecodeInfoKHR, error) {
	var c C.VkVideoDecodeInfoKHR
	codecInfo, op, err := info.buildCCodecInfo(pinner)
	if err != nil {
		return c, err
	}
	setupSlot, err := buildCVideoSetupSlot(info.SetupReferenceSlot, op, "decodeInfo.SetupReferenceSlot", pinner)
	if err != nil {
		return c, err
	}
	slots, err := buildCVideoReferenceSlots(info.ReferenceSlots, op, "decodeInfo.ReferenceSlots", pinner)
	if err != nil {
		return c, err
	}
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_DECODE_INFO_KHR
	c.pNext = codecInfo
	c.srcBuffer = C.VkBuffer(info.SrcBuffer)
	c.srcBufferOffset = C.VkDeviceSize(info.SrcBufferOffset)
	c.srcBufferRange = C.VkDeviceSize(info.SrcBufferRange)
	c.dstPictureResource = info.DstPictureResource.toC()
	c.pSetupReferenceSlot = setupSlot
	c.referenceSlotCount = C.uint32_t(len(info.ReferenceSlots))
	c.pReferenceSlots = slots
	return c, nil
}

// ============================================================================
// Encoding
// ============================================================================

// VideoEncodeH264NaluSlice describes one slice to encode. ConstantQp is used
// with VideoEncodeRateControlModeDisabled and must be 0 otherwise.
type VideoEncodeH264NaluSlice struct {
	ConstantQp     int32
	StdSliceHeader *StdVideoEncodeH264SliceHeader
}

// VideoEncodeH264PictureInfo holds the H.264 parameters of a picture to encode
// (VkVideoEncodeH264PictureInfoKHR).
type VideoEncodeH264PictureInfo struct {
	NaluSlices         []VideoEncodeH264NaluSlice
	StdPictureInfo     *StdVideoEncodeH264PictureInfo
	GeneratePrefixNalu bool
}

// VideoEncodeH265NaluSliceSegment describes one slice segment to encode.
// ConstantQp is used with VideoEncodeRateControlModeDisabled and must be 0
// otherwise.
type VideoEncodeH265NaluSliceSegment struct {
	ConstantQp            int32
	StdSliceSegmentHeader *StdVideoEncodeH265SliceSegmentHeader
}

// VideoEncodeH265PictureInfo holds the H.265 parameters of a picture to encode
// (VkVideoEncodeH265PictureInfoKHR).
type VideoEncodeH265PictureInfo struct {
	NaluSliceSegments []VideoEncodeH265NaluSliceSegment
	StdPictureInfo    *StdVideoEncodeH265PictureInfo
}

// VideoEncodeAV1PredictionMode selects how an AV1 picture is predicted.
type VideoEncodeAV1PredictionMode int32

const (
	VideoEncodeAV1PredictionModeIntraOnly              VideoEncodeAV1PredictionMode = C.VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_INTRA_ONLY_KHR
	VideoEncodeAV1PredictionModeSingleReference        VideoEncodeAV1PredictionMode = C.VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_SINGLE_REFERENCE_KHR
	VideoEncodeAV1PredictionModeUnidirectionalCompound VideoEncodeAV1PredictionMode = C.VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_UNIDIRECTIONAL_COMPOUND_KHR
	VideoEncodeAV1PredictionModeBidirectionalCompound  VideoEncodeAV1PredictionMode = C.VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_BIDIRECTIONAL_COMPOUND_KHR
)

// VideoEncodeAV1RateControlGroup selects which rate control parameters apply to
// an AV1 picture.
type VideoEncodeAV1RateControlGroup int32

const (
	VideoEncodeAV1RateControlGroupIntra        VideoEncodeAV1RateControlGroup = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_GROUP_INTRA_KHR
	VideoEncodeAV1RateControlGroupPredictive   VideoEncodeAV1RateControlGroup = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_GROUP_PREDICTIVE_KHR
	VideoEncodeAV1RateControlGroupBipredictive VideoEncodeAV1RateControlGroup = C.VK_VIDEO_ENCODE_AV1_RATE_CONTROL_GROUP_BIPREDICTIVE_KHR
)

// VideoEncodeAV1PictureInfo holds the AV1 parameters of a picture to encode
// (VkVideoEncodeAV1PictureInfoKHR).
type VideoEncodeAV1PictureInfo struct {
	PredictionMode   VideoEncodeAV1PredictionMode
	RateControlGroup VideoEncodeAV1RateControlGroup

	// ConstantQIndex is used with VideoEncodeRateControlModeDisabled and must
	// be 0 otherwise.
	ConstantQIndex uint32
	StdPictureInfo *StdVideoEncodeAV1PictureInfo

	// ReferenceNameSlotIndices maps each reference name, starting with
	// LAST_FRAME, to a DPB slot. Unused names must be -1, not 0.
	ReferenceNameSlotIndices   [VideoAV1ReferencesPerFrame]int32
	PrimaryReferenceCdfOnly    bool
	GenerateObuExtensionHeader bool
}

// VideoEncodeInfo contains parameters for video encode operations. Exactly one
// of H264, H265 and AV1 must be set, matching the codec of the video session.
type VideoEncodeInfo struct {
	SrcPictureResource VideoPictureResource
	DstBuffer          Buffer
	DstBufferOffset    DeviceSize
	DstBufferRange     DeviceSize

	// SetupReferenceSlot is the DPB slot the reconstructed picture is stored
	// in, so that later pictures can refer to it. Its picture resource must
	// have been listed in CmdBeginVideoCoding.
	SetupReferenceSlot *VideoReferenceSlot

	// ReferenceSlots are the pictures this one is predicted from.
	ReferenceSlots []VideoReferenceSlot

	// PrecedingExternallyEncodedBytes is the number of bytes the application
	// adds to the bitstream before this picture, for rate control.
	PrecedingExternallyEncodedBytes uint32

	H264 *VideoEncodeH264PictureInfo
	H265 *VideoEncodeH265PictureInfo
	AV1  *VideoEncodeAV1PictureInfo
}

// buildCCodecInfo returns the codec-specific picture info to chain and the
// codec operation it belongs to.
func (info *VideoEncodeInfo) buildCCodecInfo(pinner *runtime.Pinner) (unsafe.Pointer, VideoCodecOperationFlags, error) {
	fail := func(field, reason string) (unsafe.Pointer, VideoCodecOperationFlags, error) {
		return nil, VideoCodecOperationNone, NewValidationError(field, reason)
	}
	switch {
	case info.H264 != nil && info.H265 == nil && info.AV1 == nil:
		p := info.H264
		if p.StdPictureInfo == nil {
			return fail("encodeInfo.H264.StdPictureInfo", "cannot be nil")
		}
		if len(p.NaluSlices) == 0 {
			return fail("encodeInfo.H264.NaluSlices", "cannot be empty")
		}
		slices := make([]C.VkVideoEncodeH264NaluSliceInfoKHR, len(p.NaluSlices))
		pinner.Pin(&slices[0])
		for i, slice := range p.NaluSlices {
			if slice.StdSliceHeader == nil {
				return fail(fmt.Sprintf("encodeInfo.H264.NaluSlices[%d].StdSliceHeader", i), "cannot be nil")
			}
			slices[i].sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_NALU_SLICE_INFO_KHR
			slices[i].constantQp = C.int32_t(slice.ConstantQp)
			slices[i].pStdSliceHeader = (*C.StdVideoEncodeH264SliceHeader)(unsafe.Pointer(slice.StdSliceHeader))
			pinStd(pinner, slice.StdSliceHeader)
		}
		c := newPinned[C.VkVideoEncodeH264PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H264_PICTURE_INFO_KHR
		c.naluSliceEntryCount = C.uint32_t(len(slices))
		c.pNaluSliceEntries = &slices[0]
		c.pStdPictureInfo = (*C.StdVideoEncodeH264PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		c.generatePrefixNalu = boolToVkBool32(p.GeneratePrefixNalu)
		return unsafe.Pointer(c), VideoCodecOperationEncodeH264Bit, nil

	case info.H265 != nil && info.H264 == nil && info.AV1 == nil:
		p := info.H265
		if p.StdPictureInfo == nil {
			return fail("encodeInfo.H265.StdPictureInfo", "cannot be nil")
		}
		if len(p.NaluSliceSegments) == 0 {
			return fail("encodeInfo.H265.NaluSliceSegments", "cannot be empty")
		}
		segments := make([]C.VkVideoEncodeH265NaluSliceSegmentInfoKHR, len(p.NaluSliceSegments))
		pinner.Pin(&segments[0])
		for i, segment := range p.NaluSliceSegments {
			if segment.StdSliceSegmentHeader == nil {
				return fail(fmt.Sprintf("encodeInfo.H265.NaluSliceSegments[%d].StdSliceSegmentHeader", i), "cannot be nil")
			}
			segments[i].sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_NALU_SLICE_SEGMENT_INFO_KHR
			segments[i].constantQp = C.int32_t(segment.ConstantQp)
			segments[i].pStdSliceSegmentHeader = (*C.StdVideoEncodeH265SliceSegmentHeader)(unsafe.Pointer(segment.StdSliceSegmentHeader))
			pinStd(pinner, segment.StdSliceSegmentHeader)
		}
		c := newPinned[C.VkVideoEncodeH265PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_H265_PICTURE_INFO_KHR
		c.naluSliceSegmentEntryCount = C.uint32_t(len(segments))
		c.pNaluSliceSegmentEntries = &segments[0]
		c.pStdPictureInfo = (*C.StdVideoEncodeH265PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		return unsafe.Pointer(c), VideoCodecOperationEncodeH265Bit, nil

	case info.AV1 != nil && info.H264 == nil && info.H265 == nil:
		p := info.AV1
		if p.StdPictureInfo == nil {
			return fail("encodeInfo.AV1.StdPictureInfo", "cannot be nil")
		}
		c := newPinned[C.VkVideoEncodeAV1PictureInfoKHR](pinner)
		c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_AV1_PICTURE_INFO_KHR
		c.predictionMode = C.VkVideoEncodeAV1PredictionModeKHR(p.PredictionMode)
		c.rateControlGroup = C.VkVideoEncodeAV1RateControlGroupKHR(p.RateControlGroup)
		c.constantQIndex = C.uint32_t(p.ConstantQIndex)
		c.pStdPictureInfo = (*C.StdVideoEncodeAV1PictureInfo)(unsafe.Pointer(p.StdPictureInfo))
		pinStd(pinner, p.StdPictureInfo)
		for i, slot := range p.ReferenceNameSlotIndices {
			c.referenceNameSlotIndices[i] = C.int32_t(slot)
		}
		c.primaryReferenceCdfOnly = boolToVkBool32(p.PrimaryReferenceCdfOnly)
		c.generateObuExtensionHeader = boolToVkBool32(p.GenerateObuExtensionHeader)
		return unsafe.Pointer(c), VideoCodecOperationEncodeAV1Bit, nil
	}
	return fail("encodeInfo", "must set exactly one of H264, H265 and AV1")
}

// buildCVideoEncodeInfo converts info; everything it refers to is pinned.
func buildCVideoEncodeInfo(info *VideoEncodeInfo, pinner *runtime.Pinner) (C.VkVideoEncodeInfoKHR, error) {
	var c C.VkVideoEncodeInfoKHR
	codecInfo, op, err := info.buildCCodecInfo(pinner)
	if err != nil {
		return c, err
	}
	setupSlot, err := buildCVideoSetupSlot(info.SetupReferenceSlot, op, "encodeInfo.SetupReferenceSlot", pinner)
	if err != nil {
		return c, err
	}
	slots, err := buildCVideoReferenceSlots(info.ReferenceSlots, op, "encodeInfo.ReferenceSlots", pinner)
	if err != nil {
		return c, err
	}
	c.sType = C.VK_STRUCTURE_TYPE_VIDEO_ENCODE_INFO_KHR
	c.pNext = codecInfo
	c.dstBuffer = C.VkBuffer(info.DstBuffer)
	c.dstBufferOffset = C.VkDeviceSize(info.DstBufferOffset)
	c.dstBufferRange = C.VkDeviceSize(info.DstBufferRange)
	c.srcPictureResource = info.SrcPictureResource.toC()
	c.pSetupReferenceSlot = setupSlot
	c.referenceSlotCount = C.uint32_t(len(info.ReferenceSlots))
	c.pReferenceSlots = slots
	c.precedingExternallyEncodedBytes = C.uint32_t(info.PrecedingExternallyEncodedBytes)
	return c, nil
}
