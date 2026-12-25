package vulkan

// H264 types of the Vulkan video std headers (vk_video/vulkan_video_codec_h264std*.h).
//
// The structs have the same memory layout as their C counterparts, which
// video_std_layout.go checks at compile time, so they are passed to the driver
// without conversion. Fields keep the names of the C fields, which in turn follow
// the syntax elements of the codec specification.
//
// Pointer fields refer either to a single struct or, where the specification
// has a list, to the first element of an array: use &slice[0]. The pointed-to
// memory only has to stay unchanged until the function it is passed to returns.

// Array sizes and special values of vulkan_video_codec_h264std.h.
const (
	StdVideoH264CpbCntListSize            = 32
	StdVideoH264ScalingList4x4NumLists    = 6
	StdVideoH264ScalingList4x4NumElements = 16
	StdVideoH264ScalingList8x8NumLists    = 6
	StdVideoH264ScalingList8x8NumElements = 64
	StdVideoH264MaxNumListRef             = 32
	StdVideoH264MaxChromaPlanes           = 2
	StdVideoH264NoReferencePicture        = 0xFF
)

// StdVideoH264ChromaFormatIdc mirrors the C enum of the same name.
type StdVideoH264ChromaFormatIdc int32

const (
	StdVideoH264ChromaFormatIdcMonochrome StdVideoH264ChromaFormatIdc = 0
	StdVideoH264ChromaFormatIdc420        StdVideoH264ChromaFormatIdc = 1
	StdVideoH264ChromaFormatIdc422        StdVideoH264ChromaFormatIdc = 2
	StdVideoH264ChromaFormatIdc444        StdVideoH264ChromaFormatIdc = 3
	StdVideoH264ChromaFormatIdcInvalid    StdVideoH264ChromaFormatIdc = 0x7FFFFFFF
)

// StdVideoH264ProfileIdc mirrors the C enum of the same name.
type StdVideoH264ProfileIdc int32

const (
	StdVideoH264ProfileIdcBaseline          StdVideoH264ProfileIdc = 66
	StdVideoH264ProfileIdcMain              StdVideoH264ProfileIdc = 77
	StdVideoH264ProfileIdcHigh              StdVideoH264ProfileIdc = 100
	StdVideoH264ProfileIdcHigh10            StdVideoH264ProfileIdc = 110
	StdVideoH264ProfileIdcHigh422           StdVideoH264ProfileIdc = 122
	StdVideoH264ProfileIdcHigh444Predictive StdVideoH264ProfileIdc = 244
	StdVideoH264ProfileIdcInvalid           StdVideoH264ProfileIdc = 0x7FFFFFFF
)

// StdVideoH264LevelIdc mirrors the C enum of the same name.
type StdVideoH264LevelIdc int32

const (
	StdVideoH264LevelIdc1_0     StdVideoH264LevelIdc = 0
	StdVideoH264LevelIdc1_1     StdVideoH264LevelIdc = 1
	StdVideoH264LevelIdc1_2     StdVideoH264LevelIdc = 2
	StdVideoH264LevelIdc1_3     StdVideoH264LevelIdc = 3
	StdVideoH264LevelIdc2_0     StdVideoH264LevelIdc = 4
	StdVideoH264LevelIdc2_1     StdVideoH264LevelIdc = 5
	StdVideoH264LevelIdc2_2     StdVideoH264LevelIdc = 6
	StdVideoH264LevelIdc3_0     StdVideoH264LevelIdc = 7
	StdVideoH264LevelIdc3_1     StdVideoH264LevelIdc = 8
	StdVideoH264LevelIdc3_2     StdVideoH264LevelIdc = 9
	StdVideoH264LevelIdc4_0     StdVideoH264LevelIdc = 10
	StdVideoH264LevelIdc4_1     StdVideoH264LevelIdc = 11
	StdVideoH264LevelIdc4_2     StdVideoH264LevelIdc = 12
	StdVideoH264LevelIdc5_0     StdVideoH264LevelIdc = 13
	StdVideoH264LevelIdc5_1     StdVideoH264LevelIdc = 14
	StdVideoH264LevelIdc5_2     StdVideoH264LevelIdc = 15
	StdVideoH264LevelIdc6_0     StdVideoH264LevelIdc = 16
	StdVideoH264LevelIdc6_1     StdVideoH264LevelIdc = 17
	StdVideoH264LevelIdc6_2     StdVideoH264LevelIdc = 18
	StdVideoH264LevelIdcInvalid StdVideoH264LevelIdc = 0x7FFFFFFF
)

// StdVideoH264PocType mirrors the C enum of the same name.
type StdVideoH264PocType int32

const (
	StdVideoH264PocType0       StdVideoH264PocType = 0
	StdVideoH264PocType1       StdVideoH264PocType = 1
	StdVideoH264PocType2       StdVideoH264PocType = 2
	StdVideoH264PocTypeInvalid StdVideoH264PocType = 0x7FFFFFFF
)

// StdVideoH264AspectRatioIdc mirrors the C enum of the same name.
type StdVideoH264AspectRatioIdc int32

const (
	StdVideoH264AspectRatioIdcUnspecified StdVideoH264AspectRatioIdc = 0
	StdVideoH264AspectRatioIdcSquare      StdVideoH264AspectRatioIdc = 1
	StdVideoH264AspectRatioIdc12_11       StdVideoH264AspectRatioIdc = 2
	StdVideoH264AspectRatioIdc10_11       StdVideoH264AspectRatioIdc = 3
	StdVideoH264AspectRatioIdc16_11       StdVideoH264AspectRatioIdc = 4
	StdVideoH264AspectRatioIdc40_33       StdVideoH264AspectRatioIdc = 5
	StdVideoH264AspectRatioIdc24_11       StdVideoH264AspectRatioIdc = 6
	StdVideoH264AspectRatioIdc20_11       StdVideoH264AspectRatioIdc = 7
	StdVideoH264AspectRatioIdc32_11       StdVideoH264AspectRatioIdc = 8
	StdVideoH264AspectRatioIdc80_33       StdVideoH264AspectRatioIdc = 9
	StdVideoH264AspectRatioIdc18_11       StdVideoH264AspectRatioIdc = 10
	StdVideoH264AspectRatioIdc15_11       StdVideoH264AspectRatioIdc = 11
	StdVideoH264AspectRatioIdc64_33       StdVideoH264AspectRatioIdc = 12
	StdVideoH264AspectRatioIdc160_99      StdVideoH264AspectRatioIdc = 13
	StdVideoH264AspectRatioIdc4_3         StdVideoH264AspectRatioIdc = 14
	StdVideoH264AspectRatioIdc3_2         StdVideoH264AspectRatioIdc = 15
	StdVideoH264AspectRatioIdc2_1         StdVideoH264AspectRatioIdc = 16
	StdVideoH264AspectRatioIdcExtendedSar StdVideoH264AspectRatioIdc = 255
	StdVideoH264AspectRatioIdcInvalid     StdVideoH264AspectRatioIdc = 0x7FFFFFFF
)

// StdVideoH264WeightedBipredIdc mirrors the C enum of the same name.
type StdVideoH264WeightedBipredIdc int32

const (
	StdVideoH264WeightedBipredIdcDefault  StdVideoH264WeightedBipredIdc = 0
	StdVideoH264WeightedBipredIdcExplicit StdVideoH264WeightedBipredIdc = 1
	StdVideoH264WeightedBipredIdcImplicit StdVideoH264WeightedBipredIdc = 2
	StdVideoH264WeightedBipredIdcInvalid  StdVideoH264WeightedBipredIdc = 0x7FFFFFFF
)

// StdVideoH264ModificationOfPicNumsIdc mirrors the C enum of the same name.
type StdVideoH264ModificationOfPicNumsIdc int32

const (
	StdVideoH264ModificationOfPicNumsIdcShortTermSubtract StdVideoH264ModificationOfPicNumsIdc = 0
	StdVideoH264ModificationOfPicNumsIdcShortTermAdd      StdVideoH264ModificationOfPicNumsIdc = 1
	StdVideoH264ModificationOfPicNumsIdcLongTerm          StdVideoH264ModificationOfPicNumsIdc = 2
	StdVideoH264ModificationOfPicNumsIdcEnd               StdVideoH264ModificationOfPicNumsIdc = 3
	StdVideoH264ModificationOfPicNumsIdcInvalid           StdVideoH264ModificationOfPicNumsIdc = 0x7FFFFFFF
)

// StdVideoH264MemMgmtControlOp mirrors the C enum of the same name.
type StdVideoH264MemMgmtControlOp int32

const (
	StdVideoH264MemMgmtControlOpEnd                   StdVideoH264MemMgmtControlOp = 0
	StdVideoH264MemMgmtControlOpUnmarkShortTerm       StdVideoH264MemMgmtControlOp = 1
	StdVideoH264MemMgmtControlOpUnmarkLongTerm        StdVideoH264MemMgmtControlOp = 2
	StdVideoH264MemMgmtControlOpMarkLongTerm          StdVideoH264MemMgmtControlOp = 3
	StdVideoH264MemMgmtControlOpSetMaxLongTermIndex   StdVideoH264MemMgmtControlOp = 4
	StdVideoH264MemMgmtControlOpUnmarkAll             StdVideoH264MemMgmtControlOp = 5
	StdVideoH264MemMgmtControlOpMarkCurrentAsLongTerm StdVideoH264MemMgmtControlOp = 6
	StdVideoH264MemMgmtControlOpInvalid               StdVideoH264MemMgmtControlOp = 0x7FFFFFFF
)

// StdVideoH264CabacInitIdc mirrors the C enum of the same name.
type StdVideoH264CabacInitIdc int32

const (
	StdVideoH264CabacInitIdc0       StdVideoH264CabacInitIdc = 0
	StdVideoH264CabacInitIdc1       StdVideoH264CabacInitIdc = 1
	StdVideoH264CabacInitIdc2       StdVideoH264CabacInitIdc = 2
	StdVideoH264CabacInitIdcInvalid StdVideoH264CabacInitIdc = 0x7FFFFFFF
)

// StdVideoH264DisableDeblockingFilterIdc mirrors the C enum of the same name.
type StdVideoH264DisableDeblockingFilterIdc int32

const (
	StdVideoH264DisableDeblockingFilterIdcDisabled StdVideoH264DisableDeblockingFilterIdc = 0
	StdVideoH264DisableDeblockingFilterIdcEnabled  StdVideoH264DisableDeblockingFilterIdc = 1
	StdVideoH264DisableDeblockingFilterIdcPartial  StdVideoH264DisableDeblockingFilterIdc = 2
	StdVideoH264DisableDeblockingFilterIdcInvalid  StdVideoH264DisableDeblockingFilterIdc = 0x7FFFFFFF
)

// StdVideoH264SliceType mirrors the C enum of the same name.
type StdVideoH264SliceType int32

const (
	StdVideoH264SliceTypeP       StdVideoH264SliceType = 0
	StdVideoH264SliceTypeB       StdVideoH264SliceType = 1
	StdVideoH264SliceTypeI       StdVideoH264SliceType = 2
	StdVideoH264SliceTypeInvalid StdVideoH264SliceType = 0x7FFFFFFF
)

// StdVideoH264PictureType mirrors the C enum of the same name.
type StdVideoH264PictureType int32

const (
	StdVideoH264PictureTypeP       StdVideoH264PictureType = 0
	StdVideoH264PictureTypeB       StdVideoH264PictureType = 1
	StdVideoH264PictureTypeI       StdVideoH264PictureType = 2
	StdVideoH264PictureTypeIdr     StdVideoH264PictureType = 5
	StdVideoH264PictureTypeInvalid StdVideoH264PictureType = 0x7FFFFFFF
)

// StdVideoH264NonVclNaluType mirrors the C enum of the same name.
type StdVideoH264NonVclNaluType int32

const (
	StdVideoH264NonVclNaluTypeSps           StdVideoH264NonVclNaluType = 0
	StdVideoH264NonVclNaluTypePps           StdVideoH264NonVclNaluType = 1
	StdVideoH264NonVclNaluTypeAud           StdVideoH264NonVclNaluType = 2
	StdVideoH264NonVclNaluTypePrefix        StdVideoH264NonVclNaluType = 3
	StdVideoH264NonVclNaluTypeEndOfSequence StdVideoH264NonVclNaluType = 4
	StdVideoH264NonVclNaluTypeEndOfStream   StdVideoH264NonVclNaluType = 5
	StdVideoH264NonVclNaluTypePrecoded      StdVideoH264NonVclNaluType = 6
	StdVideoH264NonVclNaluTypeInvalid       StdVideoH264NonVclNaluType = 0x7FFFFFFF
)

// StdVideoH264SpsVuiFlags holds the bit field of the C struct of the same name.
type StdVideoH264SpsVuiFlags uint32

const (
	StdVideoH264SpsVuiAspectRatioInfoPresentFlag  StdVideoH264SpsVuiFlags = 1 << 0
	StdVideoH264SpsVuiOverscanInfoPresentFlag     StdVideoH264SpsVuiFlags = 1 << 1
	StdVideoH264SpsVuiOverscanAppropriateFlag     StdVideoH264SpsVuiFlags = 1 << 2
	StdVideoH264SpsVuiVideoSignalTypePresentFlag  StdVideoH264SpsVuiFlags = 1 << 3
	StdVideoH264SpsVuiVideoFullRangeFlag          StdVideoH264SpsVuiFlags = 1 << 4
	StdVideoH264SpsVuiColorDescriptionPresentFlag StdVideoH264SpsVuiFlags = 1 << 5
	StdVideoH264SpsVuiChromaLocInfoPresentFlag    StdVideoH264SpsVuiFlags = 1 << 6
	StdVideoH264SpsVuiTimingInfoPresentFlag       StdVideoH264SpsVuiFlags = 1 << 7
	StdVideoH264SpsVuiFixedFrameRateFlag          StdVideoH264SpsVuiFlags = 1 << 8
	StdVideoH264SpsVuiBitstreamRestrictionFlag    StdVideoH264SpsVuiFlags = 1 << 9
	StdVideoH264SpsVuiNalHrdParametersPresentFlag StdVideoH264SpsVuiFlags = 1 << 10
	StdVideoH264SpsVuiVclHrdParametersPresentFlag StdVideoH264SpsVuiFlags = 1 << 11
)

// StdVideoH264HrdParameters mirrors the C struct of the same name.
type StdVideoH264HrdParameters struct {
	CpbCntMinus1                       uint8
	BitRateScale                       uint8
	CpbSizeScale                       uint8
	Reserved1                          uint8
	BitRateValueMinus1                 [StdVideoH264CpbCntListSize]uint32
	CpbSizeValueMinus1                 [StdVideoH264CpbCntListSize]uint32
	CbrFlag                            [StdVideoH264CpbCntListSize]uint8
	InitialCpbRemovalDelayLengthMinus1 uint32
	CpbRemovalDelayLengthMinus1        uint32
	DpbOutputDelayLengthMinus1         uint32
	TimeOffsetLength                   uint32
}

// StdVideoH264SequenceParameterSetVui mirrors the C struct of the same name.
type StdVideoH264SequenceParameterSetVui struct {
	Flags                          StdVideoH264SpsVuiFlags
	AspectRatioIdc                 StdVideoH264AspectRatioIdc
	SarWidth                       uint16
	SarHeight                      uint16
	VideoFormat                    uint8
	ColourPrimaries                uint8
	TransferCharacteristics        uint8
	MatrixCoefficients             uint8
	NumUnitsInTick                 uint32
	TimeScale                      uint32
	MaxNumReorderFrames            uint8
	MaxDecFrameBuffering           uint8
	ChromaSampleLocTypeTopField    uint8
	ChromaSampleLocTypeBottomField uint8
	Reserved1                      uint32
	HrdParameters                  *StdVideoH264HrdParameters
}

// StdVideoH264SpsFlags holds the bit field of the C struct of the same name.
type StdVideoH264SpsFlags uint32

const (
	StdVideoH264SpsConstraintSet0Flag              StdVideoH264SpsFlags = 1 << 0
	StdVideoH264SpsConstraintSet1Flag              StdVideoH264SpsFlags = 1 << 1
	StdVideoH264SpsConstraintSet2Flag              StdVideoH264SpsFlags = 1 << 2
	StdVideoH264SpsConstraintSet3Flag              StdVideoH264SpsFlags = 1 << 3
	StdVideoH264SpsConstraintSet4Flag              StdVideoH264SpsFlags = 1 << 4
	StdVideoH264SpsConstraintSet5Flag              StdVideoH264SpsFlags = 1 << 5
	StdVideoH264SpsDirect8x8InferenceFlag          StdVideoH264SpsFlags = 1 << 6
	StdVideoH264SpsMbAdaptiveFrameFieldFlag        StdVideoH264SpsFlags = 1 << 7
	StdVideoH264SpsFrameMbsOnlyFlag                StdVideoH264SpsFlags = 1 << 8
	StdVideoH264SpsDeltaPicOrderAlwaysZeroFlag     StdVideoH264SpsFlags = 1 << 9
	StdVideoH264SpsSeparateColourPlaneFlag         StdVideoH264SpsFlags = 1 << 10
	StdVideoH264SpsGapsInFrameNumValueAllowedFlag  StdVideoH264SpsFlags = 1 << 11
	StdVideoH264SpsQpprimeYZeroTransformBypassFlag StdVideoH264SpsFlags = 1 << 12
	StdVideoH264SpsFrameCroppingFlag               StdVideoH264SpsFlags = 1 << 13
	StdVideoH264SpsSeqScalingMatrixPresentFlag     StdVideoH264SpsFlags = 1 << 14
	StdVideoH264SpsVuiParametersPresentFlag        StdVideoH264SpsFlags = 1 << 15
)

// StdVideoH264ScalingLists mirrors the C struct of the same name.
type StdVideoH264ScalingLists struct {
	ScalingListPresentMask      uint16
	UseDefaultScalingMatrixMask uint16
	ScalingList4x4              [StdVideoH264ScalingList4x4NumLists][StdVideoH264ScalingList4x4NumElements]uint8
	ScalingList8x8              [StdVideoH264ScalingList8x8NumLists][StdVideoH264ScalingList8x8NumElements]uint8
}

// StdVideoH264SequenceParameterSet mirrors the C struct of the same name.
type StdVideoH264SequenceParameterSet struct {
	Flags                          StdVideoH264SpsFlags
	ProfileIdc                     StdVideoH264ProfileIdc
	LevelIdc                       StdVideoH264LevelIdc
	ChromaFormatIdc                StdVideoH264ChromaFormatIdc
	SeqParameterSetId              uint8
	BitDepthLumaMinus8             uint8
	BitDepthChromaMinus8           uint8
	Log2MaxFrameNumMinus4          uint8
	PicOrderCntType                StdVideoH264PocType
	OffsetForNonRefPic             int32
	OffsetForTopToBottomField      int32
	Log2MaxPicOrderCntLsbMinus4    uint8
	NumRefFramesInPicOrderCntCycle uint8
	MaxNumRefFrames                uint8
	Reserved1                      uint8
	PicWidthInMbsMinus1            uint32
	PicHeightInMapUnitsMinus1      uint32
	FrameCropLeftOffset            uint32
	FrameCropRightOffset           uint32
	FrameCropTopOffset             uint32
	FrameCropBottomOffset          uint32
	Reserved2                      uint32
	OffsetForRefFrame              *int32
	ScalingLists                   *StdVideoH264ScalingLists
	SequenceParameterSetVui        *StdVideoH264SequenceParameterSetVui
}

// StdVideoH264PpsFlags holds the bit field of the C struct of the same name.
type StdVideoH264PpsFlags uint32

const (
	StdVideoH264PpsTransform8x8ModeFlag                  StdVideoH264PpsFlags = 1 << 0
	StdVideoH264PpsRedundantPicCntPresentFlag            StdVideoH264PpsFlags = 1 << 1
	StdVideoH264PpsConstrainedIntraPredFlag              StdVideoH264PpsFlags = 1 << 2
	StdVideoH264PpsDeblockingFilterControlPresentFlag    StdVideoH264PpsFlags = 1 << 3
	StdVideoH264PpsWeightedPredFlag                      StdVideoH264PpsFlags = 1 << 4
	StdVideoH264PpsBottomFieldPicOrderInFramePresentFlag StdVideoH264PpsFlags = 1 << 5
	StdVideoH264PpsEntropyCodingModeFlag                 StdVideoH264PpsFlags = 1 << 6
	StdVideoH264PpsPicScalingMatrixPresentFlag           StdVideoH264PpsFlags = 1 << 7
)

// StdVideoH264PictureParameterSet mirrors the C struct of the same name.
type StdVideoH264PictureParameterSet struct {
	Flags                          StdVideoH264PpsFlags
	SeqParameterSetId              uint8
	PicParameterSetId              uint8
	NumRefIdxL0DefaultActiveMinus1 uint8
	NumRefIdxL1DefaultActiveMinus1 uint8
	WeightedBipredIdc              StdVideoH264WeightedBipredIdc
	PicInitQpMinus26               int8
	PicInitQsMinus26               int8
	ChromaQpIndexOffset            int8
	SecondChromaQpIndexOffset      int8
	ScalingLists                   *StdVideoH264ScalingLists
}

// Array sizes and special values of vulkan_video_codec_h264std_decode.h.
const (
	StdVideoDecodeH264FieldOrderCountListSize = 2
)

// StdVideoDecodeH264FieldOrderCount mirrors the C enum of the same name.
type StdVideoDecodeH264FieldOrderCount int32

const (
	StdVideoDecodeH264FieldOrderCountTop     StdVideoDecodeH264FieldOrderCount = 0
	StdVideoDecodeH264FieldOrderCountBottom  StdVideoDecodeH264FieldOrderCount = 1
	StdVideoDecodeH264FieldOrderCountInvalid StdVideoDecodeH264FieldOrderCount = 0x7FFFFFFF
)

// StdVideoDecodeH264PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeH264PictureInfoFlags uint32

const (
	StdVideoDecodeH264PictureInfoFieldPicFlag               StdVideoDecodeH264PictureInfoFlags = 1 << 0
	StdVideoDecodeH264PictureInfoIsIntraFlag                StdVideoDecodeH264PictureInfoFlags = 1 << 1
	StdVideoDecodeH264PictureInfoIdrPicFlag                 StdVideoDecodeH264PictureInfoFlags = 1 << 2
	StdVideoDecodeH264PictureInfoBottomFieldFlag            StdVideoDecodeH264PictureInfoFlags = 1 << 3
	StdVideoDecodeH264PictureInfoIsReferenceFlag            StdVideoDecodeH264PictureInfoFlags = 1 << 4
	StdVideoDecodeH264PictureInfoComplementaryFieldPairFlag StdVideoDecodeH264PictureInfoFlags = 1 << 5
)

// StdVideoDecodeH264PictureInfo mirrors the C struct of the same name.
type StdVideoDecodeH264PictureInfo struct {
	Flags             StdVideoDecodeH264PictureInfoFlags
	SeqParameterSetId uint8
	PicParameterSetId uint8
	Reserved1         uint8
	Reserved2         uint8
	FrameNum          uint16
	IdrPicId          uint16
	PicOrderCnt       [StdVideoDecodeH264FieldOrderCountListSize]int32
}

// StdVideoDecodeH264ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoDecodeH264ReferenceInfoFlags uint32

const (
	StdVideoDecodeH264ReferenceInfoTopFieldFlag                 StdVideoDecodeH264ReferenceInfoFlags = 1 << 0
	StdVideoDecodeH264ReferenceInfoBottomFieldFlag              StdVideoDecodeH264ReferenceInfoFlags = 1 << 1
	StdVideoDecodeH264ReferenceInfoUsedForLongTermReferenceFlag StdVideoDecodeH264ReferenceInfoFlags = 1 << 2
	StdVideoDecodeH264ReferenceInfoIsNonExistingFlag            StdVideoDecodeH264ReferenceInfoFlags = 1 << 3
)

// StdVideoDecodeH264ReferenceInfo mirrors the C struct of the same name.
type StdVideoDecodeH264ReferenceInfo struct {
	Flags       StdVideoDecodeH264ReferenceInfoFlags
	FrameNum    uint16
	Reserved    uint16
	PicOrderCnt [StdVideoDecodeH264FieldOrderCountListSize]int32
}

// StdVideoEncodeH264WeightTableFlags mirrors the C struct of the same name.
type StdVideoEncodeH264WeightTableFlags struct {
	LumaWeightL0Flag   uint32
	ChromaWeightL0Flag uint32
	LumaWeightL1Flag   uint32
	ChromaWeightL1Flag uint32
}

// StdVideoEncodeH264WeightTable mirrors the C struct of the same name.
type StdVideoEncodeH264WeightTable struct {
	Flags                 StdVideoEncodeH264WeightTableFlags
	LumaLog2WeightDenom   uint8
	ChromaLog2WeightDenom uint8
	LumaWeightL0          [StdVideoH264MaxNumListRef]int8
	LumaOffsetL0          [StdVideoH264MaxNumListRef]int8
	ChromaWeightL0        [StdVideoH264MaxNumListRef][StdVideoH264MaxChromaPlanes]int8
	ChromaOffsetL0        [StdVideoH264MaxNumListRef][StdVideoH264MaxChromaPlanes]int8
	LumaWeightL1          [StdVideoH264MaxNumListRef]int8
	LumaOffsetL1          [StdVideoH264MaxNumListRef]int8
	ChromaWeightL1        [StdVideoH264MaxNumListRef][StdVideoH264MaxChromaPlanes]int8
	ChromaOffsetL1        [StdVideoH264MaxNumListRef][StdVideoH264MaxChromaPlanes]int8
}

// StdVideoEncodeH264SliceHeaderFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH264SliceHeaderFlags uint32

const (
	StdVideoEncodeH264SliceHeaderDirectSpatialMvPredFlag     StdVideoEncodeH264SliceHeaderFlags = 1 << 0
	StdVideoEncodeH264SliceHeaderNumRefIdxActiveOverrideFlag StdVideoEncodeH264SliceHeaderFlags = 1 << 1
)

// StdVideoEncodeH264PictureInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH264PictureInfoFlags uint32

const (
	StdVideoEncodeH264PictureInfoIdrPicFlag                    StdVideoEncodeH264PictureInfoFlags = 1 << 0
	StdVideoEncodeH264PictureInfoIsReferenceFlag               StdVideoEncodeH264PictureInfoFlags = 1 << 1
	StdVideoEncodeH264PictureInfoNoOutputOfPriorPicsFlag       StdVideoEncodeH264PictureInfoFlags = 1 << 2
	StdVideoEncodeH264PictureInfoLongTermReferenceFlag         StdVideoEncodeH264PictureInfoFlags = 1 << 3
	StdVideoEncodeH264PictureInfoAdaptiveRefPicMarkingModeFlag StdVideoEncodeH264PictureInfoFlags = 1 << 4
)

// StdVideoEncodeH264ReferenceInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH264ReferenceInfoFlags uint32

const (
	StdVideoEncodeH264ReferenceInfoUsedForLongTermReferenceFlag StdVideoEncodeH264ReferenceInfoFlags = 1 << 0
)

// StdVideoEncodeH264ReferenceListsInfoFlags holds the bit field of the C struct of the same name.
type StdVideoEncodeH264ReferenceListsInfoFlags uint32

const (
	StdVideoEncodeH264ReferenceListsInfoRefPicListModificationFlagL0Flag StdVideoEncodeH264ReferenceListsInfoFlags = 1 << 0
	StdVideoEncodeH264ReferenceListsInfoRefPicListModificationFlagL1Flag StdVideoEncodeH264ReferenceListsInfoFlags = 1 << 1
)

// StdVideoEncodeH264RefListModEntry mirrors the C struct of the same name.
type StdVideoEncodeH264RefListModEntry struct {
	ModificationOfPicNumsIdc StdVideoH264ModificationOfPicNumsIdc
	AbsDiffPicNumMinus1      uint16
	LongTermPicNum           uint16
}

// StdVideoEncodeH264RefPicMarkingEntry mirrors the C struct of the same name.
type StdVideoEncodeH264RefPicMarkingEntry struct {
	MemoryManagementControlOperation StdVideoH264MemMgmtControlOp
	DifferenceOfPicNumsMinus1        uint16
	LongTermPicNum                   uint16
	LongTermFrameIdx                 uint16
	MaxLongTermFrameIdxPlus1         uint16
}

// StdVideoEncodeH264ReferenceListsInfo mirrors the C struct of the same name.
type StdVideoEncodeH264ReferenceListsInfo struct {
	Flags                   StdVideoEncodeH264ReferenceListsInfoFlags
	NumRefIdxL0ActiveMinus1 uint8
	NumRefIdxL1ActiveMinus1 uint8
	RefPicList0             [StdVideoH264MaxNumListRef]uint8
	RefPicList1             [StdVideoH264MaxNumListRef]uint8
	RefList0ModOpCount      uint8
	RefList1ModOpCount      uint8
	RefPicMarkingOpCount    uint8
	Reserved1               [7]uint8
	RefList0ModOperations   *StdVideoEncodeH264RefListModEntry
	RefList1ModOperations   *StdVideoEncodeH264RefListModEntry
	RefPicMarkingOperations *StdVideoEncodeH264RefPicMarkingEntry
}

// StdVideoEncodeH264PictureInfo mirrors the C struct of the same name.
type StdVideoEncodeH264PictureInfo struct {
	Flags             StdVideoEncodeH264PictureInfoFlags
	SeqParameterSetId uint8
	PicParameterSetId uint8
	IdrPicId          uint16
	PrimaryPicType    StdVideoH264PictureType
	FrameNum          uint32
	PicOrderCnt       int32
	TemporalId        uint8
	Reserved1         [3]uint8
	RefLists          *StdVideoEncodeH264ReferenceListsInfo
}

// StdVideoEncodeH264ReferenceInfo mirrors the C struct of the same name.
type StdVideoEncodeH264ReferenceInfo struct {
	Flags            StdVideoEncodeH264ReferenceInfoFlags
	PrimaryPicType   StdVideoH264PictureType
	FrameNum         uint32
	PicOrderCnt      int32
	LongTermPicNum   uint16
	LongTermFrameIdx uint16
	TemporalId       uint8
}

// StdVideoEncodeH264SliceHeader mirrors the C struct of the same name.
type StdVideoEncodeH264SliceHeader struct {
	Flags                      StdVideoEncodeH264SliceHeaderFlags
	FirstMbInSlice             uint32
	SliceType                  StdVideoH264SliceType
	SliceAlphaC0OffsetDiv2     int8
	SliceBetaOffsetDiv2        int8
	SliceQpDelta               int8
	Reserved1                  uint8
	CabacInitIdc               StdVideoH264CabacInitIdc
	DisableDeblockingFilterIdc StdVideoH264DisableDeblockingFilterIdc
	WeightTable                *StdVideoEncodeH264WeightTable
}
