package vulkan

import (
	"testing"
)

// The tests in this file record and submit real video coding work: a picture
// that starts a sequence, followed by a picture predicted from it. They need a
// device with video queues and are skipped elsewhere. They check that the
// commands are accepted, best run with the validation layer enabled, and not
// the coded result, because the bitstream buffers do not hold a real stream.

const (
	videoTestWidth  = 320
	videoTestHeight = 240

	// videoTestFrameRange is the bitstream buffer range of one frame. It is a
	// multiple of every alignment drivers are known to require.
	videoTestFrameRange = 1 << 18
)

// videoTestCase describes how to code the two pictures with one codec.
// Picture 0 starts the sequence; picture 1 refers to it in DPB slot 0.
type videoTestCase struct {
	name       string
	extension  string
	profile    VideoProfileInfo
	parameters VideoSessionParametersCreateInfo

	// slotInfo adds the codec-specific reference info of a picture.
	slotInfo func(slot *VideoReferenceSlot, picture int)

	// Exactly one of these adds the codec-specific picture info.
	decode func(info *VideoDecodeInfo, picture int)
	encode func(info *VideoEncodeInfo, picture int)

	// Encoding only
	rateControl *VideoEncodeRateControlInfo
	getEncoded  *VideoEncodeSessionParametersGetInfo
	maxLevel    *VideoEncodeMaxLevel
}

func videoTestH264Parameters() VideoH264ParameterSets {
	return VideoH264ParameterSets{
		StdSPSs: []StdVideoH264SequenceParameterSet{{
			Flags:                       StdVideoH264SpsFrameMbsOnlyFlag | StdVideoH264SpsDirect8x8InferenceFlag | StdVideoH264SpsVuiParametersPresentFlag,
			ProfileIdc:                  StdVideoH264ProfileIdcHigh,
			LevelIdc:                    StdVideoH264LevelIdc4_0,
			ChromaFormatIdc:             StdVideoH264ChromaFormatIdc420,
			Log2MaxPicOrderCntLsbMinus4: 4,
			MaxNumRefFrames:             1,
			PicWidthInMbsMinus1:         videoTestWidth/16 - 1,
			PicHeightInMapUnitsMinus1:   videoTestHeight/16 - 1,
			ScalingLists:                &StdVideoH264ScalingLists{},
			SequenceParameterSetVui: &StdVideoH264SequenceParameterSetVui{
				NumUnitsInTick: 1, TimeScale: 60,
				HrdParameters: &StdVideoH264HrdParameters{},
			},
		}},
		StdPPSs: []StdVideoH264PictureParameterSet{{
			Flags: StdVideoH264PpsTransform8x8ModeFlag | StdVideoH264PpsEntropyCodingModeFlag | StdVideoH264PpsDeblockingFilterControlPresentFlag,
		}},
	}
}

func videoTestH265Parameters() VideoH265ParameterSets {
	tier := &StdVideoH265ProfileTierLevel{
		Flags:             StdVideoH265ProfileTierLevelGeneralProgressiveSourceFlag | StdVideoH265ProfileTierLevelGeneralFrameOnlyConstraintFlag,
		GeneralProfileIdc: StdVideoH265ProfileIdcMain,
		GeneralLevelIdc:   StdVideoH265LevelIdc4_0,
	}
	dpb := &StdVideoH265DecPicBufMgr{}
	dpb.MaxDecPicBufferingMinus1[0] = 1
	return VideoH265ParameterSets{
		StdVPSs: []StdVideoH265VideoParameterSet{{
			Flags:            StdVideoH265VpsVpsTemporalIdNestingFlag,
			DecPicBufMgr:     dpb,
			ProfileTierLevel: tier,
			HrdParameters: &StdVideoH265HrdParameters{
				SubLayerHrdParametersNal: &StdVideoH265SubLayerHrdParameters{},
				SubLayerHrdParametersVcl: &StdVideoH265SubLayerHrdParameters{},
			},
		}},
		StdSPSs: []StdVideoH265SequenceParameterSet{{
			Flags:                                StdVideoH265SpsSpsTemporalIdNestingFlag,
			ChromaFormatIdc:                      StdVideoH265ChromaFormatIdc420,
			PicWidthInLumaSamples:                videoTestWidth,
			PicHeightInLumaSamples:               videoTestHeight,
			Log2MaxPicOrderCntLsbMinus4:          4,
			Log2DiffMaxMinLumaCodingBlockSize:    2, // 32x32 CTBs with 8x8 coding blocks
			Log2DiffMaxMinLumaTransformBlockSize: 3,
			MaxTransformHierarchyDepthInter:      2,
			MaxTransformHierarchyDepthIntra:      2,
			ProfileTierLevel:                     tier,
			DecPicBufMgr:                         dpb,
		}},
		StdPPSs: []StdVideoH265PictureParameterSet{{}},
	}
}

func videoTestAV1SequenceHeader() *StdVideoAV1SequenceHeader {
	return &StdVideoAV1SequenceHeader{
		Flags:                      StdVideoAV1SequenceHeaderEnableOrderHintFlag,
		SeqProfile:                 StdVideoAV1ProfileMain,
		FrameWidthBitsMinus1:       8,
		FrameHeightBitsMinus1:      7,
		MaxFrameWidthMinus1:        videoTestWidth - 1,
		MaxFrameHeightMinus1:       videoTestHeight - 1,
		OrderHintBitsMinus1:        7,
		SeqForceIntegerMv:          StdVideoAV1SelectIntegerMv,
		SeqForceScreenContentTools: StdVideoAV1SelectScreenContentTools,
		ColorConfig: &StdVideoAV1ColorConfig{
			BitDepth: 8, SubsamplingX: 1, SubsamplingY: 1,
			ColorPrimaries:          StdVideoAV1ColorPrimariesUnspecified,
			TransferCharacteristics: StdVideoAV1TransferCharacteristicsUnspecified,
			MatrixCoefficients:      StdVideoAV1MatrixCoefficientsUnspecified,
		},
		TimingInfo: &StdVideoAV1TimingInfo{NumUnitsInDisplayTick: 1, TimeScale: 30},
	}
}

func videoTestAV1Tiles() *StdVideoAV1TileInfo {
	// One tile of 5x4 superblocks; positions are in units of 4 samples.
	columns := []uint16{0, videoTestWidth / 4}
	rows := []uint16{0, videoTestHeight / 4}
	widths, heights := []uint16{4}, []uint16{3}
	return &StdVideoAV1TileInfo{
		Flags: StdVideoAV1TileInfoUniformTileSpacingFlag, TileCols: 1, TileRows: 1, TileSizeBytesMinus1: 3,
		MiColStarts: &columns[0], MiRowStarts: &rows[0], WidthInSbsMinus1: &widths[0], HeightInSbsMinus1: &heights[0],
	}
}

// videoTestAV1Refs returns the reference name mapping of a picture.
func videoTestAV1Refs(picture int) [VideoAV1ReferencesPerFrame]int32 {
	refs := [VideoAV1ReferencesPerFrame]int32{-1, -1, -1, -1, -1, -1, -1}
	if picture > 0 {
		for i := range refs {
			refs[i] = 0
		}
	}
	return refs
}

func videoTestRateControl() *VideoEncodeRateControlInfo {
	return &VideoEncodeRateControlInfo{
		Mode: VideoEncodeRateControlModeVBR,
		Layers: []VideoEncodeRateControlLayer{{
			AverageBitrate: 1_000_000, MaxBitrate: 2_000_000,
			FrameRateNumerator: 30, FrameRateDenominator: 1,
			MinQp: &VideoEncodeQp{I: 10, P: 12, B: 14}, MaxQp: &VideoEncodeQp{I: 40, P: 42, B: 44},
			MaxFrameSize: &VideoEncodeFrameSize{I: 100_000, P: 50_000, B: 25_000},
		}},
		VirtualBufferSize: 1000, InitialBufferFill: 500,
	}
}

func videoTestCases() []videoTestCase {
	profile := func(op VideoCodecOperationFlags) VideoProfileInfo {
		return VideoProfileInfo{
			VideoCodecOperation: op,
			ChromaSubsampling:   VideoChromaSubsampling420,
			LumaBitDepth:        VideoComponentBitDepth8,
			ChromaBitDepth:      VideoComponentBitDepth8,
		}
	}

	h264RateControl, h265RateControl, av1RateControl := videoTestRateControl(), videoTestRateControl(), videoTestRateControl()
	h264RateControl.H264 = &VideoEncodeH264RateControlInfo{
		Flags:         VideoEncodeH264RateControlRegularGopBit | VideoEncodeH264RateControlReferencePatternFlatBit,
		GopFrameCount: 30, IdrPeriod: 30, TemporalLayerCount: 1,
	}
	h265RateControl.H265 = &VideoEncodeH265RateControlInfo{
		Flags:         VideoEncodeH265RateControlRegularGopBit | VideoEncodeH265RateControlReferencePatternFlatBit,
		GopFrameCount: 30, IdrPeriod: 30, SubLayerCount: 1,
	}
	av1RateControl.AV1 = &VideoEncodeAV1RateControlInfo{
		Flags:         VideoEncodeAV1RateControlRegularGopBit | VideoEncodeAV1RateControlReferencePatternFlatBit,
		GopFrameCount: 30, KeyFramePeriod: 30, TemporalLayerCount: 1,
	}

	return []videoTestCase{
		{
			name: "DecodeH264", extension: "VK_KHR_video_decode_h264",
			profile: profile(VideoCodecOperationDecodeH264Bit),
			parameters: VideoSessionParametersCreateInfo{
				DecodeH264: &VideoDecodeH264SessionParametersCreateInfo{MaxStdSPSCount: 2, MaxStdPPSCount: 2, Parameters: videoTestH264Parameters()},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.DecodeH264 = &StdVideoDecodeH264ReferenceInfo{FrameNum: uint16(picture), PicOrderCnt: [2]int32{int32(2 * picture), int32(2 * picture)}}
			},
			decode: func(info *VideoDecodeInfo, picture int) {
				std := &StdVideoDecodeH264PictureInfo{
					Flags:       StdVideoDecodeH264PictureInfoIsReferenceFlag,
					FrameNum:    uint16(picture),
					PicOrderCnt: [2]int32{int32(2 * picture), int32(2 * picture)},
				}
				if picture == 0 {
					std.Flags |= StdVideoDecodeH264PictureInfoIdrPicFlag | StdVideoDecodeH264PictureInfoIsIntraFlag
				}
				info.H264 = &VideoDecodeH264PictureInfo{StdPictureInfo: std, SliceOffsets: []uint32{0}}
			},
		},
		{
			name: "DecodeH265", extension: "VK_KHR_video_decode_h265",
			profile: profile(VideoCodecOperationDecodeH265Bit),
			parameters: VideoSessionParametersCreateInfo{
				DecodeH265: &VideoDecodeH265SessionParametersCreateInfo{MaxStdVPSCount: 2, MaxStdSPSCount: 2, MaxStdPPSCount: 2, Parameters: videoTestH265Parameters()},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.DecodeH265 = &StdVideoDecodeH265ReferenceInfo{PicOrderCntVal: int32(picture)}
			},
			decode: func(info *VideoDecodeInfo, picture int) {
				std := &StdVideoDecodeH265PictureInfo{Flags: StdVideoDecodeH265PictureInfoIsReferenceFlag, PicOrderCntVal: int32(picture)}
				for i := range std.RefPicSetStCurrBefore {
					std.RefPicSetStCurrBefore[i], std.RefPicSetStCurrAfter[i], std.RefPicSetLtCurr[i] = 0xff, 0xff, 0xff
				}
				if picture == 0 {
					std.Flags |= StdVideoDecodeH265PictureInfoIdrPicFlag | StdVideoDecodeH265PictureInfoIrapPicFlag
				} else {
					std.RefPicSetStCurrBefore[0] = 0
				}
				info.H265 = &VideoDecodeH265PictureInfo{StdPictureInfo: std, SliceSegmentOffsets: []uint32{0}}
			},
		},
		{
			name: "DecodeAV1", extension: "VK_KHR_video_decode_av1",
			profile: profile(VideoCodecOperationDecodeAV1Bit),
			parameters: VideoSessionParametersCreateInfo{
				DecodeAV1: &VideoDecodeAV1SessionParametersCreateInfo{StdSequenceHeader: videoTestAV1SequenceHeader()},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.DecodeAV1 = &StdVideoDecodeAV1ReferenceInfo{FrameType: uint8(min(picture, 1)), OrderHint: uint8(picture)}
			},
			decode: func(info *VideoDecodeInfo, picture int) {
				std := &StdVideoDecodeAV1PictureInfo{
					FrameType: StdVideoAV1FrameTypeKey, OrderHint: uint8(picture),
					PrimaryRefFrame: StdVideoAV1PrimaryRefNone, RefreshFrameFlags: 0xff, CodedDenom: 8,
					TileInfo:        videoTestAV1Tiles(),
					Quantization:    &StdVideoAV1Quantization{BaseQIdx: 100},
					LoopFilter:      &StdVideoAV1LoopFilter{},
					CDEF:            &StdVideoAV1CDEF{},
					Segmentation:    &StdVideoAV1Segmentation{},
					LoopRestoration: &StdVideoAV1LoopRestoration{},
					GlobalMotion:    &StdVideoAV1GlobalMotion{},
				}
				if picture > 0 {
					std.FrameType = StdVideoAV1FrameTypeInter
				}
				info.AV1 = &VideoDecodeAV1PictureInfo{
					StdPictureInfo: std, ReferenceNameSlotIndices: videoTestAV1Refs(picture),
					TileOffsets: []uint32{64}, TileSizes: []uint32{1024},
				}
			},
		},
		{
			name: "EncodeH264", extension: "VK_KHR_video_encode_h264",
			profile: profile(VideoCodecOperationEncodeH264Bit),
			parameters: VideoSessionParametersCreateInfo{
				EncodeH264: &VideoEncodeH264SessionParametersCreateInfo{MaxStdSPSCount: 2, MaxStdPPSCount: 2, Parameters: videoTestH264Parameters()},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.EncodeH264 = &StdVideoEncodeH264ReferenceInfo{PrimaryPicType: videoTestH264Type(picture), FrameNum: uint32(picture), PicOrderCnt: int32(2 * picture)}
			},
			encode: func(info *VideoEncodeInfo, picture int) {
				std := &StdVideoEncodeH264PictureInfo{
					Flags: StdVideoEncodeH264PictureInfoIsReferenceFlag, PrimaryPicType: videoTestH264Type(picture),
					FrameNum: uint32(picture), PicOrderCnt: int32(2 * picture),
				}
				header := &StdVideoEncodeH264SliceHeader{SliceType: StdVideoH264SliceTypeI}
				if picture == 0 {
					std.Flags |= StdVideoEncodeH264PictureInfoIdrPicFlag
				} else {
					header.SliceType = StdVideoH264SliceTypeP
					std.RefLists = &StdVideoEncodeH264ReferenceListsInfo{}
					for i := range std.RefLists.RefPicList0 {
						std.RefLists.RefPicList0[i], std.RefLists.RefPicList1[i] = StdVideoH264NoReferencePicture, StdVideoH264NoReferencePicture
					}
					std.RefLists.RefPicList0[0] = 0
				}
				info.H264 = &VideoEncodeH264PictureInfo{StdPictureInfo: std, NaluSlices: []VideoEncodeH264NaluSlice{{StdSliceHeader: header}}}
			},
			rateControl: h264RateControl,
			getEncoded:  &VideoEncodeSessionParametersGetInfo{H264: &VideoEncodeH264SessionParametersGetInfo{WriteStdSPS: true, WriteStdPPS: true}},
			maxLevel:    &VideoEncodeMaxLevel{H264: H264Level5_1},
		},
		{
			name: "EncodeH265", extension: "VK_KHR_video_encode_h265",
			profile: profile(VideoCodecOperationEncodeH265Bit),
			parameters: VideoSessionParametersCreateInfo{
				EncodeH265: &VideoEncodeH265SessionParametersCreateInfo{MaxStdVPSCount: 2, MaxStdSPSCount: 2, MaxStdPPSCount: 2, Parameters: videoTestH265Parameters()},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.EncodeH265 = &StdVideoEncodeH265ReferenceInfo{PicType: videoTestH265Type(picture), PicOrderCntVal: int32(picture)}
			},
			encode: func(info *VideoEncodeInfo, picture int) {
				std := &StdVideoEncodeH265PictureInfo{
					Flags:   StdVideoEncodeH265PictureInfoIsReferenceFlag | StdVideoEncodeH265PictureInfoPicOutputFlag,
					PicType: videoTestH265Type(picture), PicOrderCntVal: int32(picture),
					ShortTermRefPicSet: &StdVideoH265ShortTermRefPicSet{},
				}
				header := &StdVideoEncodeH265SliceSegmentHeader{
					Flags:     StdVideoEncodeH265SliceSegmentHeaderFirstSliceSegmentInPicFlag,
					SliceType: StdVideoH265SliceTypeI, MaxNumMergeCand: 5,
				}
				if picture == 0 {
					std.Flags |= StdVideoEncodeH265PictureInfoIrapPicFlag
				} else {
					header.SliceType = StdVideoH265SliceTypeP
					std.ShortTermRefPicSet.NumNegativePics = 1
					std.ShortTermRefPicSet.UsedByCurrPicS0Flag = 1
					std.RefLists = &StdVideoEncodeH265ReferenceListsInfo{}
					for i := range std.RefLists.RefPicList0 {
						std.RefLists.RefPicList0[i], std.RefLists.RefPicList1[i] = StdVideoH265NoReferencePicture, StdVideoH265NoReferencePicture
					}
					std.RefLists.RefPicList0[0] = 0
				}
				info.H265 = &VideoEncodeH265PictureInfo{StdPictureInfo: std, NaluSliceSegments: []VideoEncodeH265NaluSliceSegment{{StdSliceSegmentHeader: header}}}
			},
			rateControl: h265RateControl,
			getEncoded:  &VideoEncodeSessionParametersGetInfo{H265: &VideoEncodeH265SessionParametersGetInfo{WriteStdVPS: true, WriteStdSPS: true, WriteStdPPS: true}},
			maxLevel:    &VideoEncodeMaxLevel{H265: H265Level5_1},
		},
		{
			name: "EncodeAV1", extension: "VK_KHR_video_encode_av1",
			profile: profile(VideoCodecOperationEncodeAV1Bit),
			parameters: VideoSessionParametersCreateInfo{
				EncodeAV1: &VideoEncodeAV1SessionParametersCreateInfo{
					StdSequenceHeader:   videoTestAV1SequenceHeader(),
					StdDecoderModelInfo: &StdVideoEncodeAV1DecoderModelInfo{NumUnitsInDecodingTick: 1},
					StdOperatingPoints:  []StdVideoEncodeAV1OperatingPointInfo{{SeqLevelIdx: uint8(StdVideoAV1Level4_0)}},
				},
			},
			slotInfo: func(slot *VideoReferenceSlot, picture int) {
				slot.EncodeAV1 = &StdVideoEncodeAV1ReferenceInfo{
					FrameType: StdVideoAV1FrameType(min(picture, 1)), OrderHint: uint8(picture),
					ExtensionHeader: &StdVideoEncodeAV1ExtensionHeader{},
				}
			},
			encode: func(info *VideoEncodeInfo, picture int) {
				std := &StdVideoEncodeAV1PictureInfo{
					Flags:     StdVideoEncodeAV1PictureInfoShowFrameFlag | StdVideoEncodeAV1PictureInfoErrorResilientModeFlag,
					FrameType: StdVideoAV1FrameTypeKey, OrderHint: uint8(picture),
					PrimaryRefFrame: StdVideoAV1PrimaryRefNone, RefreshFrameFlags: 0xff, CodedDenom: 8,
					RenderWidthMinus1: videoTestWidth - 1, RenderHeightMinus1: videoTestHeight - 1,
					TileInfo:     videoTestAV1Tiles(),
					Quantization: &StdVideoAV1Quantization{},
					LoopFilter:   &StdVideoAV1LoopFilter{},
					CDEF:         &StdVideoAV1CDEF{},

					ExtensionHeader: &StdVideoEncodeAV1ExtensionHeader{},
				}
				info.AV1 = &VideoEncodeAV1PictureInfo{
					PredictionMode: VideoEncodeAV1PredictionModeIntraOnly, RateControlGroup: VideoEncodeAV1RateControlGroupIntra,
					StdPictureInfo: std, ReferenceNameSlotIndices: videoTestAV1Refs(picture),
				}
				if picture > 0 {
					std.FrameType = StdVideoAV1FrameTypeInter
					info.AV1.PredictionMode = VideoEncodeAV1PredictionModeSingleReference
					info.AV1.RateControlGroup = VideoEncodeAV1RateControlGroupPredictive
				}
			},
			rateControl: av1RateControl,
			getEncoded:  &VideoEncodeSessionParametersGetInfo{},
			maxLevel:    &VideoEncodeMaxLevel{AV1: AV1Level5_1},
		},
	}
}

func videoTestH264Type(picture int) StdVideoH264PictureType {
	if picture == 0 {
		return StdVideoH264PictureTypeIdr
	}
	return StdVideoH264PictureTypeP
}

func videoTestH265Type(picture int) StdVideoH265PictureType {
	if picture == 0 {
		return StdVideoH265PictureTypeIdr
	}
	return StdVideoH265PictureTypeP
}

// setupVideoDevice creates a device with a queue for the test case, or skips
// the test.
func setupVideoDevice(t *testing.T, test *videoTestCase) *integrationDevice {
	t.Helper()
	env := setupIntegrationDevice(t)
	findFamily, queueExtension := FindVideoDecodeQueueFamily, "VK_KHR_video_decode_queue"
	if test.encode != nil {
		findFamily, queueExtension = FindVideoEncodeQueueFamily, "VK_KHR_video_encode_queue"
	}
	family, ok := findFamily(env.physicalDevice)
	if !ok {
		t.Skip("no video queue family")
	}
	extensions := []string{"VK_KHR_video_queue", queueExtension, test.extension}
	available, err := EnumerateDeviceExtensionProperties(env.physicalDevice, "")
	if err != nil {
		t.Fatalf("EnumerateDeviceExtensionProperties failed: %v", err)
	}
	for _, name := range extensions {
		if !IsExtensionSupported(name, available) {
			t.Skipf("%s is not supported", name)
		}
	}
	device, err := CreateDevice(env.physicalDevice, &DeviceCreateInfo{
		QueueCreateInfos:        []DeviceQueueCreateInfo{{QueueFamilyIndex: family, QueuePriorities: []float32{1.0}}},
		EnabledExtensionNames:   extensions,
		EnabledVulkan13Features: &PhysicalDeviceVulkan13Features{Synchronization2: true},
		EnableVideoEncodeAV1:    test.extension == "VK_KHR_video_encode_av1",
	})
	if err != nil {
		t.Fatalf("CreateDevice failed: %v", err)
	}
	t.Cleanup(func() { DestroyDevice(device) })
	if !LoadVideoInstanceFunctions(env.instance) || !LoadVideoFormatFunctions(env.instance) || !LoadVideoDeviceFunctions(device) {
		t.Fatal("loading the video functions failed")
	}
	env.device, env.queueFamily, env.queue = device, family, GetDeviceQueue(device, family, 0)
	return env
}

// bindVideoSession allocates and binds the memory of a session.
func (env *integrationDevice) bindVideoSession(t *testing.T, session VideoSession) {
	t.Helper()
	requirements, err := GetVideoSessionMemoryBindRequirements(env.device, session)
	if err != nil {
		t.Fatalf("GetVideoSessionMemoryBindRequirements failed: %v", err)
	}
	var binds []VideoBindMemoryInfo
	for _, r := range requirements {
		memory := env.allocate(t, r.MemoryRequirements)
		binds = append(binds, VideoBindMemoryInfo{MemoryBindIndex: r.MemoryBindIndex, Memory: memory, MemorySize: r.MemoryRequirements.Size})
	}
	if len(binds) == 0 {
		return
	}
	if err := BindVideoSessionMemory(env.device, session, binds); err != nil {
		t.Fatalf("BindVideoSessionMemory failed: %v", err)
	}
}

// allocate allocates memory of any type that meets the requirements.
func (env *integrationDevice) allocate(t *testing.T, requirements MemoryRequirements) DeviceMemory {
	t.Helper()
	memoryType, ok := FindMemoryType(env.memProps, requirements.MemoryTypeBits, 0)
	if !ok {
		t.Fatal("no memory type found")
	}
	memory, err := AllocateMemory(env.device, &MemoryAllocateInfo{AllocationSize: requirements.Size, MemoryTypeIndex: memoryType})
	if err != nil {
		t.Fatalf("AllocateMemory failed: %v", err)
	}
	t.Cleanup(func() { FreeMemory(env.device, memory) })
	return memory
}

// createVideoImage creates an image for use with sessions of profile.
func (env *integrationDevice) createVideoImage(t *testing.T, profile VideoProfileInfo, usage ImageUsageFlags) (Image, ImageView, Format) {
	t.Helper()
	formats, err := GetVideoFormatProperties(env.physicalDevice, &profile, usage)
	if err != nil || len(formats) == 0 {
		t.Fatalf("GetVideoFormatProperties(usage 0x%x) returned %v, %v", usage, formats, err)
	}
	image, err := CreateImage(env.device, &ImageCreateInfo{
		ImageType: ImageType2D, Format: formats[0].Format,
		Extent:    Extent3D{Width: videoTestWidth, Height: videoTestHeight, Depth: 1},
		MipLevels: 1, ArrayLayers: 1, Samples: SampleCount1Bit, Tiling: formats[0].ImageTiling,
		Usage: usage, VideoProfiles: []VideoProfileInfo{profile},
	})
	if err != nil {
		t.Fatalf("CreateImage failed: %v", err)
	}
	t.Cleanup(func() { DestroyImage(env.device, image) })
	if err := BindImageMemory(env.device, image, env.allocate(t, GetImageMemoryRequirements(env.device, image)), 0); err != nil {
		t.Fatalf("BindImageMemory failed: %v", err)
	}
	view, err := CreateImageView(env.device, &ImageViewCreateInfo{
		Image: image, ViewType: ImageViewType2D, Format: formats[0].Format,
		SubresourceRange: ImageSubresourceRange{AspectMask: ImageAspectColorBit, LevelCount: 1, LayerCount: 1},
	})
	if err != nil {
		t.Fatalf("CreateImageView failed: %v", err)
	}
	t.Cleanup(func() { DestroyImageView(env.device, view) })
	return image, view, formats[0].Format
}

// TestIntegrationVideoCoding codes a picture and a second one that refers to it,
// with every codec the device supports.
func TestIntegrationVideoCoding(t *testing.T) {
	for _, test := range videoTestCases() {
		t.Run(test.name, func(t *testing.T) {
			env := setupVideoDevice(t, &test)
			testVideoCoding(t, env, &test)
		})
	}
}

func testVideoCoding(t *testing.T, env *integrationDevice, test *videoTestCase) {
	check := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s failed: %v", what, err)
		}
	}
	encoding := test.encode != nil
	extent := Extent2D{Width: videoTestWidth, Height: videoTestHeight}

	caps, err := GetVideoCapabilities(env.physicalDevice, &test.profile)
	if err != nil {
		t.Skipf("profile not supported: %v", err)
	}
	if caps.MinCodedExtent.Width > extent.Width || caps.MinCodedExtent.Height > extent.Height || caps.MaxDpbSlots < 2 || caps.MaxActiveReferencePictures < 1 {
		t.Skipf("capabilities do not allow the test: %+v", caps)
	}

	// Images: decoding outputs to the DPB pictures, encoding reads a separate
	// source picture.
	dpbUsage, dpbLayout := ImageUsageVideoEncodeDpbBitKHR, ImageLayoutVideoEncodeDpbKHR
	bufferUsage, queryType := BufferUsageVideoEncodeDstBitKHR, QueryTypeVideoEncodeFeedbackKHR
	if !encoding {
		if caps.Decode.Flags&VideoDecodeCapabilityDpbAndOutputCoincideBit == 0 {
			t.Skip("the decoder cannot output to the DPB")
		}
		dpbUsage, dpbLayout = ImageUsageVideoDecodeDpbBitKHR|ImageUsageVideoDecodeDstBitKHR, ImageLayoutVideoDecodeDpbKHR
		bufferUsage, queryType = BufferUsageVideoDecodeSrcBitKHR, QueryTypeResultStatusOnlyKHR
	}
	var images []Image
	var layouts []ImageLayout
	var dpb [2]VideoPictureResource
	var format Format
	for i := range dpb {
		image, view, dpbFormat := env.createVideoImage(t, test.profile, dpbUsage)
		dpb[i] = CreateVideoPictureResource(view, dpbLayout, extent)
		images, layouts, format = append(images, image), append(layouts, dpbLayout), dpbFormat
	}
	pictureFormat := format
	var source VideoPictureResource
	if encoding {
		image, view, sourceFormat := env.createVideoImage(t, test.profile, ImageUsageVideoEncodeSrcBitKHR)
		source = CreateVideoPictureResource(view, ImageLayoutVideoEncodeSrcKHR, extent)
		images, layouts, pictureFormat = append(images, image), append(layouts, ImageLayoutVideoEncodeSrcKHR), sourceFormat
	}

	session, err := CreateVideoSession(env.device, &VideoSessionCreateInfo{
		QueueFamilyIndex: env.queueFamily, VideoProfile: &test.profile,
		PictureFormat: pictureFormat, ReferencePictureFormat: format, MaxCodedExtent: extent,
		MaxDpbSlots: 2, MaxActiveReferences: 1, EncodeMaxLevel: test.maxLevel,
	})
	check("CreateVideoSession", err)
	t.Cleanup(func() { DestroyVideoSession(env.device, session) })
	env.bindVideoSession(t, session)

	test.parameters.VideoSession = session
	parameters, err := CreateVideoSessionParameters(env.device, &test.parameters)
	check("CreateVideoSessionParameters", err)
	t.Cleanup(func() { DestroyVideoSessionParameters(env.device, parameters) })
	if update := videoTestUpdate(test); update != nil {
		check("UpdateVideoSessionParameters", UpdateVideoSessionParameters(env.device, parameters, update))
	}
	if test.getEncoded != nil {
		test.getEncoded.VideoSessionParameters = parameters
		encoded, err := GetEncodedVideoSessionParameters(env.device, test.getEncoded)
		check("GetEncodedVideoSessionParameters", err)
		t.Logf("encoded parameters: %+v", encoded)
	}

	buffer, err := CreateBuffer(env.device, &BufferCreateInfo{Size: 2 * videoTestFrameRange, Usage: bufferUsage, VideoProfiles: []VideoProfileInfo{test.profile}})
	check("CreateBuffer", err)
	t.Cleanup(func() { DestroyBuffer(env.device, buffer) })
	check("BindBufferMemory", BindBufferMemory(env.device, buffer, env.allocate(t, GetBufferMemoryRequirements(env.device, buffer)), 0))

	queryInfo := &QueryPoolCreateInfo{QueryType: queryType, QueryCount: 2, VideoProfile: &test.profile}
	if encoding {
		queryInfo.VideoEncodeFeedback = VideoEncodeFeedbackBitstreamBufferOffsetBit | VideoEncodeFeedbackBitstreamBytesWrittenBit
	}
	queries, err := CreateQueryPool(env.device, queryInfo)
	check("CreateQueryPool", err)
	t.Cleanup(func() { DestroyQueryPool(env.device, queries) })

	slot := func(picture int) VideoReferenceSlot {
		s := VideoReferenceSlot{SlotIndex: int32(picture), PictureResource: &dpb[picture]}
		test.slotInfo(&s, picture)
		return s
	}

	env.recordAndSubmit(t, func(cb CommandBuffer) {
		CmdResetQueryPool(cb, queries, 0, 2)
		barriers := make([]ImageMemoryBarrier, len(images))
		for i := range images {
			barriers[i] = ImageMemoryBarrier{
				DstAccessMask: AccessMemoryReadBit | AccessMemoryWriteBit, NewLayout: layouts[i],
				SrcQueueFamilyIndex: QueueFamilyIgnored, DstQueueFamilyIndex: QueueFamilyIgnored, Image: images[i],
				SubresourceRange: ImageSubresourceRange{AspectMask: ImageAspectColorBit, LevelCount: 1, LayerCount: 1},
			}
		}
		CmdPipelineBarrierFull(cb, PipelineStageAllCommandsBit, PipelineStageAllCommandsBit, 0, nil, nil, barriers)

		for picture := range dpb {
			begin := &VideoBeginCodingInfo{VideoSession: session, VideoSessionParameters: parameters}
			setup := slot(picture)
			var references []VideoReferenceSlot
			if picture == 0 {
				begin.ReferenceSlots = []VideoReferenceSlot{{SlotIndex: -1, PictureResource: &dpb[0]}}
			} else {
				// The rate control set in the first scope is still in effect.
				begin.RateControl = test.rateControl
				if encoding {
					begin.GopRemainingFrames = &VideoEncodeGopRemainingFrames{P: 29}
				}
				references = []VideoReferenceSlot{slot(0)}
				begin.ReferenceSlots = []VideoReferenceSlot{
					{SlotIndex: 0, PictureResource: &dpb[0]},
					{SlotIndex: -1, PictureResource: &dpb[1]},
				}
				CmdPipelineBarrierFull(cb, PipelineStageAllCommandsBit, PipelineStageAllCommandsBit, 0,
					[]MemoryBarrier{{SrcAccessMask: AccessMemoryWriteBit, DstAccessMask: AccessMemoryReadBit | AccessMemoryWriteBit}}, nil, nil)
			}
			check("CmdBeginVideoCoding", CmdBeginVideoCoding(cb, begin))
			if picture == 0 {
				check("CmdControlVideoCoding", CmdControlVideoCoding(cb, &VideoCodingControlInfo{Flags: uint32(VideoCodingControlResetBit), RateControl: test.rateControl}))
			}
			CmdBeginQuery(cb, queries, uint32(picture), 0)
			offset := DeviceSize(picture * videoTestFrameRange)
			if encoding {
				info := &VideoEncodeInfo{
					SrcPictureResource: source, DstBuffer: buffer, DstBufferOffset: offset, DstBufferRange: videoTestFrameRange,
					SetupReferenceSlot: &setup, ReferenceSlots: references,
				}
				test.encode(info, picture)
				check("CmdEncodeVideo", CmdEncodeVideo(cb, info))
			} else {
				info := &VideoDecodeInfo{
					SrcBuffer: buffer, SrcBufferOffset: offset, SrcBufferRange: videoTestFrameRange,
					DstPictureResource: dpb[picture], SetupReferenceSlot: &setup, ReferenceSlots: references,
				}
				test.decode(info, picture)
				check("CmdDecodeVideo", CmdDecodeVideo(cb, info))
			}
			CmdEndQuery(cb, queries, uint32(picture))
			check("CmdEndVideoCoding", CmdEndVideoCoding(cb))
		}
	})

	stride := DeviceSize(4)
	if encoding {
		stride = 12
	}
	_, result, err := GetQueryPoolResults(env.device, queries, 0, 2, uint64(2*stride), stride, QueryResultWithStatusKHR)
	check("GetQueryPoolResults", err)
	if result != Success && result != NotReady {
		t.Errorf("GetQueryPoolResults returned %v", result)
	}
}

// videoTestUpdate returns an update that adds a second PPS, or nil for AV1.
func videoTestUpdate(test *videoTestCase) *VideoSessionParametersUpdateInfo {
	update := &VideoSessionParametersUpdateInfo{UpdateSequenceCount: 1}
	h264 := &VideoH264ParameterSets{StdPPSs: videoTestH264Parameters().StdPPSs}
	h264.StdPPSs[0].PicParameterSetId = 1
	h265 := &VideoH265ParameterSets{StdPPSs: videoTestH265Parameters().StdPPSs}
	h265.StdPPSs[0].PpsPicParameterSetId = 1
	switch test.profile.VideoCodecOperation {
	case VideoCodecOperationDecodeH264Bit:
		update.DecodeH264 = h264
	case VideoCodecOperationDecodeH265Bit:
		update.DecodeH265 = h265
	case VideoCodecOperationEncodeH264Bit:
		update.EncodeH264 = h264
	case VideoCodecOperationEncodeH265Bit:
		update.EncodeH265 = h265
	default:
		return nil
	}
	return update
}

// TestIntegrationVideoSessionHelpers creates a session with the default
// configuration of every Create*Session helper the device supports.
func TestIntegrationVideoSessionHelpers(t *testing.T) {
	rateControl := &VideoEncodeRateControlInfo{Mode: VideoEncodeRateControlModeDisabled}
	create := map[string]func(device Device, family uint32) (VideoSession, error){
		"DecodeH264": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultH264DecodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex, info.Profile = family, H264ProfileMain
			return CreateH264DecodeSession(device, info)
		},
		"DecodeH265": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultH265DecodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex = family
			return CreateH265DecodeSession(device, info)
		},
		"DecodeAV1": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultAV1DecodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex = family
			return CreateAV1DecodeSession(device, info)
		},
		"EncodeH264": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultH264EncodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex, info.RateControl = family, rateControl
			return CreateH264EncodeSession(device, info)
		},
		"EncodeH265": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultH265EncodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex, info.RateControl = family, rateControl
			return CreateH265EncodeSession(device, info)
		},
		"EncodeAV1": func(device Device, family uint32) (VideoSession, error) {
			info := DefaultAV1EncodeSessionCreateInfo(videoTestWidth, videoTestHeight)
			info.QueueFamilyIndex, info.RateControl = family, rateControl
			return CreateAV1EncodeSession(device, info)
		},
	}
	for _, test := range videoTestCases() {
		t.Run(test.name, func(t *testing.T) {
			env := setupVideoDevice(t, &test)
			session, err := create[test.name](env.device, env.queueFamily)
			if err != nil {
				t.Fatal(err)
			}
			DestroyVideoSession(env.device, session)
		})
	}
}
