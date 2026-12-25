package vulkan

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"testing"
)

// wantFieldError checks that err is a validation error for field.
func wantFieldError(t *testing.T, err error, field string) {
	t.Helper()
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("err = %v, want a validation error for %s", err, field)
	} else if validationErr.Field != field {
		t.Errorf("error is for %q, want %q (%v)", validationErr.Field, field, err)
	}
}

func TestVideoReferenceSlotValidation(t *testing.T) {
	valid := func() VideoReferenceSlot {
		return VideoReferenceSlot{SlotIndex: 3, PictureResource: &VideoPictureResource{}, DecodeH264: &StdVideoDecodeH264ReferenceInfo{}}
	}
	for _, tc := range []struct {
		name  string
		field string
		edit  func(*VideoReferenceSlot)
	}{
		{"valid", "", func(*VideoReferenceSlot) {}},
		{"negative index", "slots[1].SlotIndex", func(s *VideoReferenceSlot) { s.SlotIndex = -1 }},
		{"no picture", "slots[1].PictureResource", func(s *VideoReferenceSlot) { s.PictureResource = nil }},
		{"no codec info", "slots[1]", func(s *VideoReferenceSlot) { s.DecodeH264 = nil }},
		{"other codec", "slots[1]", func(s *VideoReferenceSlot) { s.DecodeH264, s.DecodeH265 = nil, &StdVideoDecodeH265ReferenceInfo{} }},
		{"two codecs", "slots[1]", func(s *VideoReferenceSlot) { s.DecodeH265 = &StdVideoDecodeH265ReferenceInfo{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var pinner runtime.Pinner
			defer pinner.Unpin()
			slots := []VideoReferenceSlot{valid(), valid()}
			tc.edit(&slots[1])
			c, err := buildCVideoReferenceSlots(slots, VideoCodecOperationDecodeH264Bit, "slots", &pinner)
			if tc.field != "" {
				wantFieldError(t, err, tc.field)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.slotIndex != 3 || c.pPictureResource == nil || c.pNext == nil {
				t.Errorf("slot not converted: %+v", *c)
			}
		})
	}
}

// Binding a slot for later use or deactivating one needs no codec info.
func TestVideoBeginCodingSlots(t *testing.T) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	c, err := buildCVideoBeginCodingInfo(&VideoBeginCodingInfo{ReferenceSlots: []VideoReferenceSlot{
		{SlotIndex: -1, PictureResource: &VideoPictureResource{BaseArrayLayer: 2}}, {SlotIndex: 1},
	}}, &pinner)
	if err != nil {
		t.Fatal(err)
	}
	if c.referenceSlotCount != 2 || c.pReferenceSlots.slotIndex != -1 || c.pReferenceSlots.pPictureResource.baseArrayLayer != 2 || c.pReferenceSlots.pNext != nil {
		t.Errorf("begin info not converted: %+v, first slot %+v", c, *c.pReferenceSlots)
	}
}

func TestCmdDecodeVideoValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		info  VideoDecodeInfo
	}{
		{"no codec", "decodeInfo", VideoDecodeInfo{}},
		{"two codecs", "decodeInfo", VideoDecodeInfo{H264: &VideoDecodeH264PictureInfo{}, AV1: &VideoDecodeAV1PictureInfo{}}},
		{"H264 picture", "decodeInfo.H264.StdPictureInfo", VideoDecodeInfo{H264: &VideoDecodeH264PictureInfo{SliceOffsets: []uint32{0}}}},
		{"H264 slices", "decodeInfo.H264.SliceOffsets", VideoDecodeInfo{H264: &VideoDecodeH264PictureInfo{StdPictureInfo: &StdVideoDecodeH264PictureInfo{}}}},
		{"H265 picture", "decodeInfo.H265.StdPictureInfo", VideoDecodeInfo{H265: &VideoDecodeH265PictureInfo{SliceSegmentOffsets: []uint32{0}}}},
		{"H265 slices", "decodeInfo.H265.SliceSegmentOffsets", VideoDecodeInfo{H265: &VideoDecodeH265PictureInfo{StdPictureInfo: &StdVideoDecodeH265PictureInfo{}}}},
		{"AV1 picture", "decodeInfo.AV1.StdPictureInfo", VideoDecodeInfo{AV1: &VideoDecodeAV1PictureInfo{}}},
		{"AV1 tiles", "decodeInfo.AV1.TileOffsets", VideoDecodeInfo{AV1: &VideoDecodeAV1PictureInfo{StdPictureInfo: &StdVideoDecodeAV1PictureInfo{}}}},
		{"AV1 tile sizes", "decodeInfo.AV1.TileSizes", VideoDecodeInfo{AV1: &VideoDecodeAV1PictureInfo{StdPictureInfo: &StdVideoDecodeAV1PictureInfo{}, TileOffsets: []uint32{0, 1}, TileSizes: []uint32{1}}}},
		{"setup slot", "decodeInfo.SetupReferenceSlot[0].PictureResource", VideoDecodeInfo{
			H264:               &VideoDecodeH264PictureInfo{StdPictureInfo: &StdVideoDecodeH264PictureInfo{}, SliceOffsets: []uint32{0}},
			SetupReferenceSlot: &VideoReferenceSlot{DecodeH264: &StdVideoDecodeH264ReferenceInfo{}},
		}},
		{"reference slot", "decodeInfo.ReferenceSlots[0]", VideoDecodeInfo{
			H264:           &VideoDecodeH264PictureInfo{StdPictureInfo: &StdVideoDecodeH264PictureInfo{}, SliceOffsets: []uint32{0}},
			ReferenceSlots: []VideoReferenceSlot{{PictureResource: &VideoPictureResource{}, EncodeH264: &StdVideoEncodeH264ReferenceInfo{}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantFieldError(t, CmdDecodeVideo(fakeCommandBuffer(), &tc.info), tc.field)
		})
	}
}

func TestCmdEncodeVideoValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		info  VideoEncodeInfo
	}{
		{"no codec", "encodeInfo", VideoEncodeInfo{}},
		{"two codecs", "encodeInfo", VideoEncodeInfo{H264: &VideoEncodeH264PictureInfo{}, H265: &VideoEncodeH265PictureInfo{}}},
		{"H264 picture", "encodeInfo.H264.StdPictureInfo", VideoEncodeInfo{H264: &VideoEncodeH264PictureInfo{}}},
		{"H264 slices", "encodeInfo.H264.NaluSlices", VideoEncodeInfo{H264: &VideoEncodeH264PictureInfo{StdPictureInfo: &StdVideoEncodeH264PictureInfo{}}}},
		{"H264 header", "encodeInfo.H264.NaluSlices[0].StdSliceHeader", VideoEncodeInfo{H264: &VideoEncodeH264PictureInfo{StdPictureInfo: &StdVideoEncodeH264PictureInfo{}, NaluSlices: make([]VideoEncodeH264NaluSlice, 1)}}},
		{"H265 picture", "encodeInfo.H265.StdPictureInfo", VideoEncodeInfo{H265: &VideoEncodeH265PictureInfo{}}},
		{"H265 slices", "encodeInfo.H265.NaluSliceSegments", VideoEncodeInfo{H265: &VideoEncodeH265PictureInfo{StdPictureInfo: &StdVideoEncodeH265PictureInfo{}}}},
		{"H265 header", "encodeInfo.H265.NaluSliceSegments[0].StdSliceSegmentHeader", VideoEncodeInfo{H265: &VideoEncodeH265PictureInfo{StdPictureInfo: &StdVideoEncodeH265PictureInfo{}, NaluSliceSegments: make([]VideoEncodeH265NaluSliceSegment, 1)}}},
		{"AV1 picture", "encodeInfo.AV1.StdPictureInfo", VideoEncodeInfo{AV1: &VideoEncodeAV1PictureInfo{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantFieldError(t, CmdEncodeVideo(fakeCommandBuffer(), &tc.info), tc.field)
		})
	}
}

// The structs of every codec must be convertible without a device; the
// integration test covers them on devices with video queues.
func TestVideoBuildersAllCodecs(t *testing.T) {
	for _, test := range videoTestCases() {
		t.Run(test.name, func(t *testing.T) {
			var pinner runtime.Pinner
			defer pinner.Unpin()
			parameters, err := buildCVideoSessionParametersCreateInfo(&test.parameters, &pinner)
			if err != nil || parameters.pNext == nil {
				t.Errorf("session parameters: %+v, %v", parameters, err)
			}
			slot := VideoReferenceSlot{PictureResource: &VideoPictureResource{}}
			test.slotInfo(&slot, 0)
			if test.encode != nil {
				info := &VideoEncodeInfo{ReferenceSlots: []VideoReferenceSlot{slot}, SetupReferenceSlot: &slot, PrecedingExternallyEncodedBytes: 7}
				test.encode(info, 1)
				c, err := buildCVideoEncodeInfo(info, &pinner)
				if err != nil || c.pNext == nil || c.referenceSlotCount != 1 || c.pReferenceSlots == nil || c.pSetupReferenceSlot == nil || c.precedingExternallyEncodedBytes != 7 {
					t.Errorf("encode info: %+v, %v", c, err)
				}
				return
			}
			info := &VideoDecodeInfo{ReferenceSlots: []VideoReferenceSlot{slot}, SetupReferenceSlot: &slot}
			test.decode(info, 1)
			c, err := buildCVideoDecodeInfo(info, &pinner)
			if err != nil || c.pNext == nil || c.referenceSlotCount != 1 || c.pReferenceSlots == nil || c.pSetupReferenceSlot == nil {
				t.Errorf("decode info: %+v, %v", c, err)
			}
		})
	}
}

func TestVideoEncodeRateControlValidation(t *testing.T) {
	layers := func(edit func(*VideoEncodeRateControlLayer)) func(*VideoEncodeRateControlInfo) {
		return func(r *VideoEncodeRateControlInfo) { edit(&r.Layers[0]) }
	}
	for _, tc := range []struct {
		name  string
		field string
		edit  func(*VideoEncodeRateControlInfo)
	}{
		{"valid", "", func(*VideoEncodeRateControlInfo) {}},
		{"layer count", "", func(r *VideoEncodeRateControlInfo) { r.LayerCount = 1 }},
		{"wrong layer count", "rc.LayerCount", func(r *VideoEncodeRateControlInfo) { r.LayerCount = 2 }},
		{"mode combination", "rc.Mode", func(r *VideoEncodeRateControlInfo) { r.Mode = 6 }},
		{"disabled with layers", "rc.Layers", func(r *VideoEncodeRateControlInfo) { r.Mode = VideoEncodeRateControlModeDisabled }},
		{"disabled", "", func(r *VideoEncodeRateControlInfo) { r.Mode, r.Layers = VideoEncodeRateControlModeDisabled, nil }},
		{"no bitrate", "rc.Layers[0].AverageBitrate", layers(func(l *VideoEncodeRateControlLayer) { l.AverageBitrate = 0 })},
		{"max below average", "rc.Layers[0].MaxBitrate", layers(func(l *VideoEncodeRateControlLayer) { l.MaxBitrate = 1 })},
		{"no frame rate", "rc.Layers[0].FrameRateNumerator", layers(func(l *VideoEncodeRateControlLayer) { l.FrameRateDenominator = 0 })},
		{"CBR with peak", "rc.Layers[0].MaxBitrate", func(r *VideoEncodeRateControlInfo) { r.Mode = VideoEncodeRateControlModeCBR }},
		{"no buffer", "rc.VirtualBufferSize", func(r *VideoEncodeRateControlInfo) { r.VirtualBufferSize = 0 }},
		{"huge buffer", "rc.VirtualBufferSize", func(r *VideoEncodeRateControlInfo) { r.VirtualBufferSize = math.MaxUint32 + 1 }},
		{"initial fill", "rc.InitialBufferFill", func(r *VideoEncodeRateControlInfo) { r.InitialBufferFill = 1001 }},
		{"two codecs", "rc", func(r *VideoEncodeRateControlInfo) { r.AV1 = &VideoEncodeAV1RateControlInfo{} }},
		{"limits without codec", "rc.Layers[0]", func(r *VideoEncodeRateControlInfo) { r.H264 = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var pinner runtime.Pinner
			defer pinner.Unpin()
			info := videoTestRateControl()
			info.H264 = &VideoEncodeH264RateControlInfo{}
			tc.edit(info)
			_, err := info.buildC("rc", nil, &pinner)
			if tc.field != "" {
				wantFieldError(t, err, tc.field)
			} else if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestVideoEncodeRateControlSingleLayer(t *testing.T) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	info := &VideoEncodeRateControlInfo{
		Mode: VideoEncodeRateControlModeCBR, AverageBitrate: 5_000_000, FrameRateNumerator: 60, FrameRateDenominator: 1,
		VirtualBufferSize: 1000, InitialBufferFill: 250,
	}
	c, err := info.buildC("rc", nil, &pinner)
	if err != nil {
		t.Fatal(err)
	}
	if c.layerCount != 1 || c.rateControlMode != 2 || c.virtualBufferSizeInMs != 1000 || c.initialVirtualBufferSizeInMs != 250 {
		t.Errorf("rate control not converted: %+v", *c)
	}
	if l := c.pLayers; l.averageBitrate != 5_000_000 || l.maxBitrate != 5_000_000 || l.frameRateNumerator != 60 || l.frameRateDenominator != 1 {
		t.Errorf("layer not converted: %+v", *l)
	}
}

func TestVideoCodingControlInfo(t *testing.T) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	c, err := buildCVideoCodingControlInfo(&VideoCodingControlInfo{
		Flags: uint32(VideoCodingControlResetBit), RateControl: &VideoEncodeRateControlInfo{Mode: VideoEncodeRateControlModeDisabled},
	}, &pinner)
	if err != nil || c.pNext == nil || c.flags != 3 {
		t.Errorf("rate control must be chained and set its flag: %+v, %v", c, err)
	}

	_, err = buildCVideoCodingControlInfo(&VideoCodingControlInfo{Flags: uint32(VideoCodingControlEncodeRateControlBit)}, &pinner)
	wantFieldError(t, err, "controlInfo.RateControl")
	_, err = buildCVideoCodingControlInfo(&VideoCodingControlInfo{QualityLevel: 1}, &pinner)
	wantFieldError(t, err, "controlInfo.QualityLevel")
	_, err = buildCVideoBeginCodingInfo(&VideoBeginCodingInfo{GopRemainingFrames: &VideoEncodeGopRemainingFrames{}}, &pinner)
	wantFieldError(t, err, "beginInfo.GopRemainingFrames")
}

func TestVideoSessionParametersCodecValidation(t *testing.T) {
	h264 := videoTestH264Parameters()
	h264.StdPPSs = append(h264.StdPPSs, h264.StdPPSs[0])
	for _, tc := range []struct {
		name  string
		field string
		info  VideoSessionParametersCreateInfo
	}{
		{"no codec", "createInfo", VideoSessionParametersCreateInfo{}},
		{"two codecs", "createInfo", VideoSessionParametersCreateInfo{DecodeH264: &VideoDecodeH264SessionParametersCreateInfo{}, EncodeH264: &VideoEncodeH264SessionParametersCreateInfo{}}},
		{"too many PPSs", "createInfo.DecodeH264.MaxStdPPSCount", VideoSessionParametersCreateInfo{DecodeH264: &VideoDecodeH264SessionParametersCreateInfo{MaxStdPPSCount: 1, Parameters: h264}}},
		{"no sequence header", "createInfo.DecodeAV1.StdSequenceHeader", VideoSessionParametersCreateInfo{DecodeAV1: &VideoDecodeAV1SessionParametersCreateInfo{}}},
		{"no encode sequence header", "createInfo.EncodeAV1.StdSequenceHeader", VideoSessionParametersCreateInfo{EncodeAV1: &VideoEncodeAV1SessionParametersCreateInfo{}}},
		{"decode quality", "createInfo.EncodeQualityLevel", VideoSessionParametersCreateInfo{EncodeQualityLevel: 1, DecodeH264: &VideoDecodeH264SessionParametersCreateInfo{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.info.VideoSession = VideoSession(fakeHandle())
			_, err := CreateVideoSessionParameters(fakeDevice(), &tc.info)
			wantFieldError(t, err, tc.field)
		})
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	_, err := buildCVideoSessionParametersUpdateInfo(&VideoSessionParametersUpdateInfo{DecodeH264: &h264, EncodeH264: &h264}, &pinner)
	wantFieldError(t, err, "updateInfo")
	if capacity, err := parameterSetCapacity("x", 0, 3); capacity != 3 || err != nil {
		t.Errorf("default capacity = %d, %v; want 3", capacity, err)
	}
}

func TestVideoStdLevels(t *testing.T) {
	for level, want := range map[H264Level]StdVideoH264LevelIdc{
		H264Level1_0: StdVideoH264LevelIdc1_0, H264Level4_1: StdVideoH264LevelIdc4_1, H264Level6_2: StdVideoH264LevelIdc6_2,
	} {
		if got, err := level.StdLevelIdc(); got != want || err != nil {
			t.Errorf("H.264 level %d = %d, %v; want %d", level, got, err, want)
		}
	}
	for level, want := range map[H265Level]StdVideoH265LevelIdc{
		H265Level1_0: StdVideoH265LevelIdc1_0, H265Level4_1: StdVideoH265LevelIdc4_1, H265Level6_2: StdVideoH265LevelIdc6_2,
	} {
		if got, err := level.StdLevelIdc(); got != want || err != nil {
			t.Errorf("H.265 level %d = %d, %v; want %d", level, got, err, want)
		}
	}
	if _, err := H264Level(14).StdLevelIdc(); err == nil {
		t.Error("H.264 level 14 must be rejected")
	}
	if _, err := H265Level(31).StdLevelIdc(); err == nil {
		t.Error("H.265 level 31 must be rejected")
	}
}

func TestVideoSessionHelperSettings(t *testing.T) {
	info := DefaultH264EncodeSessionCreateInfo(1280, 720)
	info.RateControl = &VideoEncodeRateControlInfo{Mode: VideoEncodeRateControlModeDisabled}
	control := info.InitialControlInfo()
	if control.RateControl != info.RateControl || control.Flags != uint32(VideoCodingControlResetBit) {
		t.Errorf("InitialControlInfo = %+v", control)
	}
	if level := info.helperConfig().MaxLevel; level == nil || level.H264 != info.Level {
		t.Errorf("the level is not applied: %+v", level)
	}
	info.RateControl.H265 = &VideoEncodeH265RateControlInfo{}
	_, err := CreateH264EncodeSession(fakeDevice(), info)
	wantFieldError(t, err, "createInfo.RateControl")
}

func TestVideoQueryPoolCreateInfo(t *testing.T) {
	profile := &VideoProfileInfo{VideoCodecOperation: VideoCodecOperationEncodeAV1Bit}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	_, err := buildCQueryPoolCreateInfo(&QueryPoolCreateInfo{QueryType: QueryTypeVideoEncodeFeedbackKHR, VideoEncodeFeedback: 1}, &pinner)
	wantFieldError(t, err, "createInfo.VideoProfile")
	_, err = buildCQueryPoolCreateInfo(&QueryPoolCreateInfo{QueryType: QueryTypeVideoEncodeFeedbackKHR, VideoProfile: profile}, &pinner)
	wantFieldError(t, err, "createInfo.VideoEncodeFeedback")
	c, err := buildCQueryPoolCreateInfo(&QueryPoolCreateInfo{QueryType: QueryTypeVideoEncodeFeedbackKHR, VideoProfile: profile, VideoEncodeFeedback: 3}, &pinner)
	if err != nil || c.pNext == nil {
		t.Errorf("video structs not chained: %+v, %v", c, err)
	}
}

func TestDPBSlotVideoReferenceSlot(t *testing.T) {
	slot := &DPBSlot{SlotIndex: 4, ImageLayout: ImageLayoutVideoDecodeDpbKHR}
	got := slot.VideoReferenceSlot(Extent2D{Width: 64, Height: 32})
	if got.SlotIndex != 4 || got.PictureResource.CodedExtent.Width != 64 || got.PictureResource.ImageLayout != slot.ImageLayout {
		t.Errorf("VideoReferenceSlot = %+v", got)
	}
}

func TestAV1ProfilesAreSupported(t *testing.T) {
	for _, op := range []VideoCodecOperationFlags{VideoCodecOperationDecodeAV1Bit, VideoCodecOperationEncodeAV1Bit} {
		var pinner runtime.Pinner
		list, err := buildCVideoProfileList([]VideoProfileInfo{{VideoCodecOperation: op}}, &pinner)
		if err != nil || list == nil {
			t.Errorf("operation 0x%x: %v", op, err)
		}
		if header, err := stdHeaderVersionFor(op); err != nil || header.specVersion == 0 {
			t.Errorf("operation 0x%x has no std header version: %v", op, err)
		}
		pinner.Unpin()
	}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	_, err := buildCVideoProfileList([]VideoProfileInfo{{VideoCodecOperation: 3}}, &pinner)
	if err == nil || !strings.Contains(err.Error(), "codec operation") {
		t.Errorf("a combination of operations must be rejected, got %v", err)
	}
}
